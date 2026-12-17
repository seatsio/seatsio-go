package shared

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptrace"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/imroc/req/v3"
)

const defaultMaxRetries = 5
const maxRetriesAfterAFailure = 2
const maxRetryAfter = 30 * time.Second
const maxTotalRetryWait = 60 * time.Second
const serverKeyRetention = 10 * time.Minute
const retryDeadline = serverKeyRetention / 2
const longerThanAnyWait = time.Duration(math.MaxInt64)

type Clock interface {
	Now() time.Time
	Sleep(ctx context.Context, d time.Duration) error
}

type systemClock struct{}

func (systemClock) Now() time.Time {
	return time.Now()
}

func (systemClock) Sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type Retries struct {
	clock      Clock
	random     func(n int64) int64
	maxRetries atomic.Int64
}

func NewRetries() *Retries {
	return newRetries(systemClock{}, rand.Int64N)
}

func newRetries(clock Clock, random func(n int64) int64) *Retries {
	retries := &Retries{clock: clock, random: random}
	retries.maxRetries.Store(defaultMaxRetries)
	return retries
}

func (r *Retries) SetMaxRetries(count int) {
	r.maxRetries.Store(int64(count))
}

type callContextKey struct{}

type attemptContextKey struct{}

type call struct {
	idempotencyKey    string
	startedAt         time.Time
	outcomeIsUnknown  bool
	retryCount        int
	failureRetryCount int
	waited            time.Duration
}

func callOf(resp *req.Response) *call {
	if resp == nil || resp.Request == nil {
		return nil
	}
	c, _ := resp.Request.Context().Value(callContextKey{}).(*call)
	return c
}

type attempt struct {
	triedToConnect atomic.Bool
	gotConnection  atomic.Bool
	readWholeBody  atomic.Bool
}

func (a *attempt) trace() *httptrace.ClientTrace {
	return &httptrace.ClientTrace{
		GetConn: func(string) { a.triedToConnect.Store(true) },
		GotConn: func(httptrace.GotConnInfo) { a.gotConnection.Store(true) },
	}
}

func markWholeBodyRead(body []byte, r *req.Request, _ *req.Response) ([]byte, error) {
	if a, ok := r.Context().Value(attemptContextKey{}).(*attempt); ok {
		a.readWholeBody.Store(true)
	}
	return body, nil
}

func (r *Retries) roundTrip(next req.RoundTripper) req.RoundTripper {
	return req.RoundTripFunc(func(request *req.Request) (*req.Response, error) {
		callerContext := request.Context()
		c := &call{startedAt: r.clock.Now()}
		if isWrite(request.Method) {
			c.idempotencyKey = newIdempotencyKey()
		}
		sendOnlyTheCallsKey(request, c.idempotencyKey)
		callContext := context.WithValue(callerContext, callContextKey{}, c)
		defer request.SetContext(callContext)
		for {
			a := &attempt{}
			request.SetContext(httptrace.WithClientTrace(context.WithValue(callContext, attemptContextKey{}, a), a.trace()))
			resp, err := next.RoundTrip(request)
			result := attemptResult{write: c.idempotencyKey != "", resp: resp, err: err, attempt: a, callerContext: callerContext}
			if result.succeeded() {
				return resp, err
			}
			c.outcomeIsUnknown = result.outcomeIsUnknownAfter(c.outcomeIsUnknown)
			if !result.isRetryable() || result.couldRunAWriteThatMayHaveRunAgain(c.outcomeIsUnknown) || !r.waitBeforeRetry(callerContext, c, result) {
				return resp, err
			}
		}
	})
}

type attemptResult struct {
	write         bool
	resp          *req.Response
	err           error
	attempt       *attempt
	callerContext context.Context
}

func (a attemptResult) gotResponse() bool {
	return a.resp != nil && a.resp.Response != nil && a.err == nil
}

func (a attemptResult) succeeded() bool {
	return a.gotResponse() && a.resp.StatusCode >= 200 && a.resp.StatusCode < 300
}

func (a attemptResult) status() int {
	return a.resp.StatusCode
}

func (a attemptResult) neverSent() bool {
	return !a.attempt.gotConnection.Load()
}

func (a attemptResult) responseFailedToDecode() bool {
	return a.resp != nil && a.resp.Response != nil && a.attempt.readWholeBody.Load()
}

func (a attemptResult) isRetryableFailure() bool {
	return a.attempt.triedToConnect.Load() &&
		a.callerContext.Err() == nil &&
		!errors.Is(a.err, context.Canceled) &&
		!a.responseFailedToDecode()
}

func (a attemptResult) clientTimerFired() bool {
	return errors.Is(a.err, context.DeadlineExceeded)
}

func (a attemptResult) serverAskedToRetryLater() bool {
	return a.gotResponse() && (a.status() == http.StatusTooManyRequests || isIdempotencyKeyInUse(a.resp))
}

func (a attemptResult) isRetryable() bool {
	if !a.gotResponse() {
		if !a.isRetryableFailure() {
			return false
		}
		if a.write {
			return a.neverSent()
		}
		return a.neverSent() || !a.clientTimerFired()
	}
	if a.serverAskedToRetryLater() {
		return true
	}
	if a.status() < 500 {
		return false
	}
	return !a.write || keyWasHonoured(a.resp)
}

func (a attemptResult) couldRunAWriteThatMayHaveRunAgain(outcomeIsUnknown bool) bool {
	return a.write && outcomeIsUnknown && a.gotResponse() && keyWasIgnored(a.resp)
}

var statusesAnsweredBeforeTheKeyCheck = map[int]bool{
	http.StatusUnauthorized:      true,
	http.StatusForbidden:         true,
	http.StatusProxyAuthRequired: true,
}

func (a attemptResult) outcomeIsUnknownAfter(outcomeWasUnknown bool) bool {
	if !a.gotResponse() {
		return outcomeWasUnknown || !a.neverSent()
	}
	status := a.status()
	if status == http.StatusTooManyRequests || statusesAnsweredBeforeTheKeyCheck[status] {
		return outcomeWasUnknown
	}
	unknown := status >= 500 || status < 400 || isIdempotencyKeyInUse(a.resp)
	return unknown || (outcomeWasUnknown && !keyWasHandled(a.resp))
}

func (r *Retries) waitBeforeRetry(ctx context.Context, c *call, result attemptResult) bool {
	afterAFailure := !result.serverAskedToRetryLater()
	remaining := maxTotalRetryWait - c.waited
	if int64(c.retryCount) >= r.maxRetries.Load() || remaining <= 0 {
		return false
	}
	if afterAFailure && c.failureRetryCount >= maxRetriesAfterAFailure {
		return false
	}
	retryAfter := time.Duration(0)
	if result.gotResponse() {
		retryAfter = retryAfterOf(result.resp)
	}
	if retryAfter > maxRetryAfter || retryAfter > remaining {
		return false
	}
	wait := min(max(r.jitteredBackoff(c.retryCount), retryAfter), remaining)
	deadline := c.startedAt.Add(retryDeadline)
	if r.clock.Now().Add(wait).After(deadline) {
		return false
	}
	if r.clock.Sleep(ctx, wait) != nil {
		return false
	}
	if r.clock.Now().After(deadline) {
		return false
	}
	c.retryCount++
	if afterAFailure {
		c.failureRetryCount++
	}
	c.waited += wait
	return true
}

func (r *Retries) jitteredBackoff(retryCount int) time.Duration {
	backoffMillis := int64(100) << (retryCount + 2)
	return time.Duration(backoffMillis/2+r.random(backoffMillis/2+1)) * time.Millisecond
}

var wholeSeconds = regexp.MustCompile(`^\d+$`)

func retryAfterOf(resp *req.Response) time.Duration {
	value := strings.TrimSpace(resp.Header.Get("Retry-After"))
	if !wholeSeconds.MatchString(value) {
		return 0
	}
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil || seconds > int64(maxRetryAfter/time.Second) {
		return longerThanAnyWait
	}
	return time.Duration(seconds) * time.Second
}

func isIdempotencyKeyInUse(resp *req.Response) bool {
	if resp.StatusCode != http.StatusConflict {
		return false
	}
	errorResponse := &SeatsioErrorResponse{}
	if json.Unmarshal(resp.Bytes(), errorResponse) != nil {
		return false
	}
	for _, e := range errorResponse.Errors {
		if e.Code == "IDEMPOTENCY_KEY_IN_USE" {
			return true
		}
	}
	return false
}
