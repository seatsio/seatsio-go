package shared

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/imroc/req/v3"
	"github.com/stretchr/testify/require"
)

var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

type fakeClock struct {
	mu          sync.Mutex
	now         time.Time
	sleeps      []time.Duration
	overrun     time.Duration
	beforeSleep func()
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Sleep(ctx context.Context, d time.Duration) error {
	if c.beforeSleep != nil {
		c.beforeSleep()
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sleeps = append(c.sleeps, d)
	c.now = c.now.Add(d + c.overrun)
	return nil
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func (c *fakeClock) waits() []time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]time.Duration{}, c.sleeps...)
}

func shortestJitter(int64) int64 {
	return 0
}

type receivedRequest struct {
	method string
	path   string
	header http.Header
	body   string
}

type reply func(w http.ResponseWriter, r *http.Request)

type fakeServer struct {
	*httptest.Server
	mu       sync.Mutex
	replies  []reply
	received []receivedRequest
}

func serve(t *testing.T, replies ...reply) *fakeServer {
	t.Helper()
	server := &fakeServer{replies: replies}
	server.Server = httptest.NewServer(http.HandlerFunc(server.handle))
	t.Cleanup(server.Close)
	return server
}

func (s *fakeServer) handle(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.received = append(s.received, receivedRequest{method: r.Method, path: r.URL.Path, header: r.Header.Clone(), body: string(body)})
	number := len(s.received)
	s.mu.Unlock()
	if number > len(s.replies) {
		w.WriteHeader(http.StatusTeapot)
		return
	}
	s.replies[number-1](w, r)
}

func (s *fakeServer) requests() []receivedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]receivedRequest{}, s.received...)
}

func (s *fakeServer) keys() []string {
	var keys []string
	for _, r := range s.requests() {
		keys = append(keys, r.header.Get(IdempotencyKeyHeader))
	}
	return keys
}

func status(code int, headers ...string) reply {
	return func(w http.ResponseWriter, _ *http.Request) {
		for i := 0; i+1 < len(headers); i += 2 {
			w.Header().Add(headers[i], headers[i+1])
		}
		w.WriteHeader(code)
	}
}

func jsonReply(code int, body string, headers ...string) reply {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		status(code, headers...)(w, r)
		_, _ = w.Write([]byte(body))
	}
}

func ok() reply {
	return jsonReply(200, `{"key": "anEvent"}`)
}

func rateLimited(headers ...string) reply {
	return jsonReply(429, `{"errors": [{"code": "RATE_LIMIT_EXCEEDED", "message": "Rate limit exceeded"}]}`, headers...)
}

func serverError(headers ...string) reply {
	return jsonReply(500, `{"errors": [], "requestId": "aRequestId"}`, headers...)
}

func executedServerError(headers ...string) reply {
	return serverError(append([]string{idempotencyKeyStatusHeader, "executed"}, headers...)...)
}

func keyInUse(headers ...string) reply {
	return jsonReply(409, `{"errors": [{"code": "IDEMPOTENCY_KEY_IN_USE", "message": "A request with this Idempotency-Key is still being processed"}]}`, headers...)
}

func clientError(headers ...string) reply {
	return jsonReply(400, `{"errors": [{"code": "EVENT_NOT_FOUND", "message": "Event not found"}]}`, headers...)
}

func raw(response string) reply {
	return func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			return
		}
		_, _ = conn.Write([]byte(response))
		_ = conn.Close()
	}
}

func lostResponse() reply {
	return raw("")
}

func cutOffBody() reply {
	return raw("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: 100\r\n\r\n{\"key\"")
}

func conflictingContentLengths() reply {
	return raw("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: 2\r\nContent-Length: 3\r\n\r\n{}")
}

func slow() reply {
	return func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(5 * time.Second):
		case <-r.Context().Done():
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

type event struct {
	Key string `json:"key"`
}

type testClient struct {
	client  *req.Client
	retries *Retries
	clock   *fakeClock
}

func clientFor(baseUrl string, additionalHeaders ...AdditionalHeader) *testClient {
	clock := newFakeClock()
	retries := newRetries(clock, shortestJitter)
	return &testClient{client: ApiClientWithRetries("aSecretKey", baseUrl, retries, additionalHeaders...), retries: retries, clock: clock}
}

func (c *testClient) send(ctx context.Context, method string) (*event, error) {
	var result event
	response, err := c.client.R().SetContext(ctx).SetBody(map[string]string{"chartKey": "aChart"}).SetSuccessResult(&result).Send(method, "/events")
	return AssertOk(response, err, &result)
}

func (c *testClient) post() (*event, error) {
	return c.send(context.Background(), http.MethodPost)
}

func (c *testClient) get() (*event, error) {
	var result event
	response, err := c.client.R().SetSuccessResult(&result).Get("/events/anEvent")
	return AssertOk(response, err, &result)
}

func writeFailureOf(t *testing.T, err error) *WriteFailure {
	t.Helper()
	failure, ok := WriteFailureOf(err)
	require.True(t, ok, "expected a write failure, got %v", err)
	return failure
}

func closedPort(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	require.NoError(t, listener.Close())
	return address
}

func sameKeyOnEveryAttempt(t *testing.T, keys []string) {
	t.Helper()
	require.NotEmpty(t, keys)
	require.Regexp(t, uuidV4, keys[0])
	for _, key := range keys {
		require.Equal(t, keys[0], key)
	}
}

func TestWritesGetAnIdempotencyKey(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodDelete, http.MethodPut, http.MethodPatch} {
		t.Run(method, func(t *testing.T) {
			server := serve(t, ok())

			_, err := clientFor(server.URL).send(context.Background(), method)

			require.NoError(t, err)
			require.Regexp(t, uuidV4, server.keys()[0])
		})
	}
}

func TestReadsDoNotGetAnIdempotencyKey(t *testing.T) {
	server := serve(t, ok())

	_, err := clientFor(server.URL).get()

	require.NoError(t, err)
	require.Empty(t, server.requests()[0].header.Values(IdempotencyKeyHeader))
}

func TestEachCallGetsItsOwnKey(t *testing.T) {
	server := serve(t, ok(), ok())
	client := clientFor(server.URL)

	_, _ = client.post()
	_, _ = client.post()

	keys := server.keys()
	require.NotEqual(t, keys[0], keys[1])
}

func TestAKeySetOnARequestIsReplacedByTheCallsOwnKey(t *testing.T) {
	server := serve(t, ok())

	response, err := clientFor(server.URL).client.R().SetHeader(IdempotencyKeyHeader, "aFixedKey").Post("/events")

	require.NoError(t, AssertOkNoBody(response, err))
	require.Len(t, server.requests()[0].header.Values(IdempotencyKeyHeader), 1)
	require.Regexp(t, uuidV4, server.keys()[0])
}

func TestAKeyInTheAdditionalHeadersIsReplacedByTheCallsOwnKey(t *testing.T) {
	for _, name := range []string{"Idempotency-Key", "idempotency-key"} {
		t.Run(name, func(t *testing.T) {
			server := serve(t, ok(), ok())
			client := clientFor(server.URL, WithAdditionalHeader(name, "aFixedKey"))

			_, _ = client.post()
			_, _ = client.get()

			require.Len(t, server.requests()[0].header.Values(IdempotencyKeyHeader), 1)
			require.Regexp(t, uuidV4, server.keys()[0])
			require.Empty(t, server.requests()[1].header.Values(IdempotencyKeyHeader))
		})
	}
}

func TestTheTransportDoesNotResendAWriteWhenAReusedConnectionBreaks(t *testing.T) {
	for name, additionalHeaders := range map[string][]AdditionalHeader{
		"with the client's own key": nil,
		"with an X-Idempotency-Key": {WithAdditionalHeader("X-Idempotency-Key", "aFixedKey")},
	} {
		t.Run(name, func(t *testing.T) {
			server := serve(t, ok(), lostResponse(), ok())
			client := clientFor(server.URL, additionalHeaders...)
			_, err := client.get()
			require.NoError(t, err)

			_, err = client.post()

			require.Error(t, err)
			require.Len(t, server.requests(), 2)
		})
	}
}

func TestAnXIdempotencyKeyIsNotSent(t *testing.T) {
	server := serve(t, ok(), ok())
	client := clientFor(server.URL, WithAdditionalHeader("X-Idempotency-Key", "aFixedKey"))

	_, _ = client.post()
	_, _ = client.get()

	for _, r := range server.requests() {
		require.Empty(t, r.header.Values("X-Idempotency-Key"))
	}
}

func TestRetriesAfter429SendTheSameKeyAndBody(t *testing.T) {
	server := serve(t, rateLimited(), rateLimited(), ok())

	result, err := clientFor(server.URL).post()

	require.NoError(t, err)
	require.Equal(t, "anEvent", result.Key)
	sameKeyOnEveryAttempt(t, server.keys())
	for _, r := range server.requests() {
		require.JSONEq(t, `{"chartKey": "aChart"}`, r.body)
		require.Contains(t, r.header.Get("Content-Type"), "application/json")
	}
}

func TestAServerErrorThatExecutedAWriteUnderItsKeyIsRetriedWithTheSameKey(t *testing.T) {
	for _, keyStatus := range []string{"executed", " Executed "} {
		t.Run(keyStatus, func(t *testing.T) {
			server := serve(t, serverError(idempotencyKeyStatusHeader, keyStatus), ok())

			_, err := clientFor(server.URL).post()

			require.NoError(t, err)
			require.Len(t, server.requests(), 2)
			sameKeyOnEveryAttempt(t, server.keys())
		})
	}
}

func TestAWriteThatKeepsGettingServerErrorsThatExecutedItHasAnUnknownOutcome(t *testing.T) {
	server := serve(t, executedServerError(), executedServerError(), executedServerError())

	_, err := clientFor(server.URL).post()

	failure := writeFailureOf(t, err)
	require.True(t, failure.OutcomeIsUnknown)
	require.Equal(t, 500, failure.Status)
	require.Len(t, server.requests(), 3)
}

func TestAServerErrorOnAWriteThatDoesNotSayItExecutedUnderTheKeyIsNotRetried(t *testing.T) {
	cases := map[string]reply{
		"no Idempotency-Key-Status": serverError(),
		"a bad gateway": func(w http.ResponseWriter, r *http.Request) {
			status(502, "Content-Type", "text/html")(w, r)
			_, _ = w.Write([]byte("<html>Bad Gateway</html>"))
		},
		"a service unavailable":       status(503),
		"a gateway timeout":           status(504),
		"marked ignored":              serverError(idempotencyKeyStatusHeader, "ignored"),
		"marked ignored, with spaces": serverError(idempotencyKeyStatusHeader, " Ignored "),
		"marked replayed":             serverError(idempotencyKeyStatusHeader, "replayed"),
	}
	for name, firstReply := range cases {
		t.Run(name, func(t *testing.T) {
			server := serve(t, firstReply, ok())

			_, err := clientFor(server.URL).post()

			failure := writeFailureOf(t, err)
			require.True(t, failure.OutcomeIsUnknown)
			require.GreaterOrEqual(t, failure.Status, 500)
			require.Len(t, server.requests(), 1)
		})
	}
}

func TestAServerErrorOnAReadIsRetried(t *testing.T) {
	server := serve(t, status(502), serverError(), ok())

	result, err := clientFor(server.URL).get()

	require.NoError(t, err)
	require.Equal(t, "anEvent", result.Key)
	require.Len(t, server.requests(), 3)
}

func TestAReadNeverHasAnUnknownOutcome(t *testing.T) {
	server := serve(t, serverError(), serverError(), serverError())

	_, err := clientFor(server.URL).get()

	require.Error(t, err)
	_, isWriteFailure := WriteFailureOf(err)
	require.False(t, isWriteFailure)
}

func TestAKeyInUseIsRetriedWithTheSameKey(t *testing.T) {
	server := serve(t, keyInUse(), ok())

	_, err := clientFor(server.URL).post()

	require.NoError(t, err)
	sameKeyOnEveryAttempt(t, server.keys())
}

func TestAWriteWhoseKeyStaysInUseHasAnUnknownOutcome(t *testing.T) {
	server := serve(t, keyInUse(), keyInUse(), keyInUse(), keyInUse(), keyInUse(), keyInUse())

	_, err := clientFor(server.URL).post()

	failure := writeFailureOf(t, err)
	require.True(t, failure.OutcomeIsUnknown)
	require.Equal(t, 409, failure.Status)
	require.Len(t, server.requests(), 6)
}

func TestAnotherConflictIsNotRetriedAndItsOutcomeIsKnown(t *testing.T) {
	server := serve(t, jsonReply(409, `{"errors": [{"code": "IDEMPOTENCY_KEY_REUSED", "message": "reused"}]}`), ok())

	_, err := clientFor(server.URL).post()

	require.False(t, writeFailureOf(t, err).OutcomeIsUnknown)
	require.Len(t, server.requests(), 1)
}

func TestAClientErrorIsNotRetriedAndItsOutcomeIsKnown(t *testing.T) {
	server := serve(t, clientError(), ok())

	_, err := clientFor(server.URL).post()

	var seatsioError *SeatsioError
	require.ErrorAs(t, err, &seatsioError)
	require.Equal(t, "EVENT_NOT_FOUND", seatsioError.Code)
	require.False(t, seatsioError.OutcomeIsUnknown)
	require.Equal(t, 400, seatsioError.Status)
	require.Regexp(t, uuidV4, seatsioError.IdempotencyKey)
	require.Equal(t, server.keys()[0], seatsioError.IdempotencyKey)
	require.Len(t, server.requests(), 1)
}

func TestARateLimitedWriteHasAKnownOutcome(t *testing.T) {
	server := serve(t, rateLimited(), rateLimited(), rateLimited(), rateLimited(), rateLimited(), rateLimited())

	_, err := clientFor(server.URL).post()

	failure := writeFailureOf(t, err)
	require.False(t, failure.OutcomeIsUnknown)
	require.Equal(t, 429, failure.Status)
	require.Len(t, server.requests(), 6)
	sameKeyOnEveryAttempt(t, server.keys())
}

func TestARateLimitedWriteThatIgnoredTheKeyIsRetried(t *testing.T) {
	server := serve(t, rateLimited(idempotencyKeyStatusHeader, "ignored"), ok())

	_, err := clientFor(server.URL).post()

	require.NoError(t, err)
	require.Len(t, server.requests(), 2)
}

func redirectTo(path string) reply {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, path, http.StatusTemporaryRedirect)
	}
}

func TestARedirectOnAWriteIsNotFollowedNorRetriedAndHasAnUnknownOutcome(t *testing.T) {
	server := serve(t, redirectTo("/elsewhere"), ok())

	_, err := clientFor(server.URL).post()

	failure := writeFailureOf(t, err)
	require.True(t, failure.OutcomeIsUnknown)
	require.Equal(t, 307, failure.Status)
	require.Len(t, server.requests(), 1)
}

func TestARedirectOnAReadIsFollowed(t *testing.T) {
	server := serve(t, redirectTo("/elsewhere"), ok())

	result, err := clientFor(server.URL).get()

	require.NoError(t, err)
	require.Equal(t, "anEvent", result.Key)
	require.Equal(t, "/elsewhere", server.requests()[1].path)
}

func TestAWriteToAClosedPortIsRetriedAndHasAKnownOutcome(t *testing.T) {
	client := clientFor("http://" + closedPort(t))

	_, err := client.post()

	failure := writeFailureOf(t, err)
	require.False(t, failure.OutcomeIsUnknown)
	require.Equal(t, 0, failure.Status)
	require.Regexp(t, uuidV4, failure.IdempotencyKey)
	require.Len(t, client.clock.waits(), 2)
}

func TestAWriteThatWasNeverSentIsRetriedWithTheSameKey(t *testing.T) {
	address := closedPort(t)
	server := &fakeServer{replies: []reply{ok()}}
	server.Server = httptest.NewUnstartedServer(http.HandlerFunc(server.handle))
	t.Cleanup(server.Close)
	client := clientFor("http://" + address)
	client.clock.beforeSleep = func() {
		listener, err := net.Listen("tcp", address)
		require.NoError(t, err)
		server.Listener = listener
		server.Start()
		client.clock.beforeSleep = nil
	}

	result, err := client.post()

	require.NoError(t, err)
	require.Equal(t, "anEvent", result.Key)
	require.Len(t, server.requests(), 1)
}

func TestAWriteWithAnUntrustedCertificateIsRetriedAndHasAKnownOutcome(t *testing.T) {
	var attempts int
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { attempts++ }))
	t.Cleanup(server.Close)
	client := clientFor(server.URL)

	_, err := client.post()

	require.False(t, writeFailureOf(t, err).OutcomeIsUnknown)
	require.Len(t, client.clock.waits(), 2)
	require.Equal(t, 0, attempts)
}

func hangingConnect(ctx context.Context, _, _ string) (net.Conn, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestAWriteWhoseConnectTimesOutIsRetriedAndHasAKnownOutcome(t *testing.T) {
	client := clientFor("http://example.test")
	client.client.SetTimeout(50 * time.Millisecond).SetDial(hangingConnect)

	_, err := client.post()

	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.False(t, writeFailureOf(t, err).OutcomeIsUnknown)
	require.Len(t, client.clock.waits(), 2)
}

func TestAReadWhoseConnectTimesOutIsRetried(t *testing.T) {
	client := clientFor("http://example.test")
	client.client.SetTimeout(50 * time.Millisecond).SetDial(hangingConnect)

	_, err := client.get()

	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Len(t, client.clock.waits(), 2)
}

func TestAReadThatIsNeverSentIsRetriedTwice(t *testing.T) {
	client := clientFor("http://" + closedPort(t))

	_, err := client.get()

	require.Error(t, err)
	require.Len(t, client.clock.waits(), 2)
}

func TestAWriteWhoseResponseIsLostIsNotRetriedAndHasAnUnknownOutcome(t *testing.T) {
	cases := map[string]reply{
		"a lost response":             lostResponse(),
		"a body that is cut off":      cutOffBody(),
		"conflicting Content-Lengths": conflictingContentLengths(),
	}
	for name, firstReply := range cases {
		t.Run(name, func(t *testing.T) {
			server := serve(t, firstReply, ok())

			_, err := clientFor(server.URL).post()

			failure := writeFailureOf(t, err)
			require.True(t, failure.OutcomeIsUnknown)
			require.Equal(t, 0, failure.Status)
			require.Len(t, server.requests(), 1)
		})
	}
}

func TestAReadWhoseResponseIsLostIsRetried(t *testing.T) {
	cases := map[string]reply{
		"a lost response":             lostResponse(),
		"a body that is cut off":      cutOffBody(),
		"conflicting Content-Lengths": conflictingContentLengths(),
	}
	for name, failedReply := range cases {
		t.Run(name, func(t *testing.T) {
			server := serve(t, failedReply, ok())

			result, err := clientFor(server.URL).get()

			require.NoError(t, err)
			require.Equal(t, "anEvent", result.Key)
			require.Len(t, server.requests(), 2)
		})
	}
}

func TestAReadThatKeepsLosingItsResponseIsRetriedTwice(t *testing.T) {
	server := serve(t, lostResponse(), lostResponse(), lostResponse(), ok())

	_, err := clientFor(server.URL).get()

	require.Error(t, err)
	require.Len(t, server.requests(), 3)
}

func TestAWriteThatTimesOutIsNotRetriedAndHasAnUnknownOutcome(t *testing.T) {
	server := serve(t, slow(), ok())
	client := clientFor(server.URL)
	client.client.SetTimeout(100 * time.Millisecond)

	_, err := client.post()

	require.True(t, writeFailureOf(t, err).OutcomeIsUnknown)
	require.Len(t, server.requests(), 1)
}

func TestAReadThatTimesOutIsNotRetried(t *testing.T) {
	server := serve(t, slow(), ok())
	client := clientFor(server.URL)
	client.client.SetTimeout(100 * time.Millisecond)

	_, err := client.get()

	require.Error(t, err)
	require.Len(t, server.requests(), 1)
}

func TestAWriteWhoseSuccessfulResponseFailsToDecodeIsNotRetriedAndHasAnUnknownOutcome(t *testing.T) {
	server := serve(t, jsonReply(200, `{"key": 1}`), ok())

	_, err := clientFor(server.URL).post()

	failure := writeFailureOf(t, err)
	require.True(t, failure.OutcomeIsUnknown)
	require.Equal(t, 0, failure.Status)
	require.Len(t, server.requests(), 1)
}

func TestAReadWhoseResponseFailsToDecodeIsNotRetried(t *testing.T) {
	server := serve(t, jsonReply(200, `{"truncated`), ok())

	_, err := clientFor(server.URL).get()

	require.Error(t, err)
	require.Len(t, server.requests(), 1)
}

func TestRateLimitingBetweenServerErrorsDoesNotUseUpTheRetriesForServerErrors(t *testing.T) {
	server := serve(t, serverError(), rateLimited(), rateLimited(), serverError(), ok())

	_, err := clientFor(server.URL).get()

	require.NoError(t, err)
	require.Len(t, server.requests(), 5)
}

func TestServerErrorsBetweenRateLimitingCountTowardsMaxRetries(t *testing.T) {
	server := serve(t, rateLimited(), serverError(), rateLimited(), serverError(), rateLimited(), rateLimited(), ok())

	_, err := clientFor(server.URL).get()

	require.Error(t, err)
	require.Len(t, server.requests(), 6)
}

func TestAMaxRetriesBelowTwoAlsoLimitsTheRetriesAfterAFailure(t *testing.T) {
	server := serve(t, serverError(), serverError(), ok())
	client := clientFor(server.URL)
	client.retries.SetMaxRetries(1)

	_, err := client.get()

	require.Error(t, err)
	require.Len(t, server.requests(), 2)
}

func TestAMaxRetriesAboveFiveDoesNotRaiseTheRetriesAfterAFailure(t *testing.T) {
	server := serve(t, serverError(), serverError(), serverError(), ok())
	client := clientFor(server.URL)
	client.retries.SetMaxRetries(10)

	_, err := client.get()

	require.Error(t, err)
	require.Len(t, server.requests(), 3)
}

func TestMaxRetriesZeroTurnsOffRetrying(t *testing.T) {
	cases := map[string]func(*testClient) (*event, error){
		"a lost response on a read": func(c *testClient) (*event, error) { return c.get() },
		"a 429 on a write":          func(c *testClient) (*event, error) { return c.post() },
	}
	replies := map[string]reply{"a lost response on a read": lostResponse(), "a 429 on a write": rateLimited()}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			server := serve(t, replies[name], ok())
			client := clientFor(server.URL)
			client.retries.SetMaxRetries(0)

			_, err := call(client)

			require.Error(t, err)
			require.Len(t, server.requests(), 1)
		})
	}
}

func TestAServerErrorFollowedByARefusedConnectionKeepsTheOutcomeUnknown(t *testing.T) {
	server := serve(t, executedServerError("Connection", "close"))
	client := clientFor(server.URL)
	client.clock.beforeSleep = func() {
		server.Close()
	}

	_, err := client.post()

	require.True(t, writeFailureOf(t, err).OutcomeIsUnknown)
	require.ErrorContains(t, err, "connection refused")
	require.Len(t, client.clock.waits(), 2)
}

func TestAServerErrorFollowedByRateLimitingKeepsTheOutcomeUnknown(t *testing.T) {
	server := serve(t, executedServerError(), rateLimited(), rateLimited(), rateLimited(), rateLimited(), rateLimited())

	_, err := clientFor(server.URL).post()

	failure := writeFailureOf(t, err)
	require.True(t, failure.OutcomeIsUnknown)
	require.Equal(t, 429, failure.Status)
}

func TestAServerErrorFollowedByARetryAfterOverThirtySecondsKeepsTheOutcomeUnknown(t *testing.T) {
	server := serve(t, executedServerError(), rateLimited("Retry-After", "31"))

	_, err := clientFor(server.URL).post()

	require.True(t, writeFailureOf(t, err).OutcomeIsUnknown)
	require.Len(t, server.requests(), 2)
}

func TestAWriteWithAnUnknownOutcomeIsNotRetriedOnceTheServerIgnoresItsKey(t *testing.T) {
	cases := map[string]reply{
		"a 429":        rateLimited(idempotencyKeyStatusHeader, "ignored"),
		"a key in use": keyInUse(idempotencyKeyStatusHeader, " Ignored "),
	}
	for name, secondReply := range cases {
		t.Run(name, func(t *testing.T) {
			server := serve(t, executedServerError(), secondReply, ok())

			_, err := clientFor(server.URL).post()

			require.True(t, writeFailureOf(t, err).OutcomeIsUnknown)
			require.Len(t, server.requests(), 2)
		})
	}
}

func TestAServerErrorFollowedByAClientErrorFromAServerThatHandledTheKeyHasAKnownOutcome(t *testing.T) {
	for _, keyStatus := range []string{"executed", "reused"} {
		t.Run(keyStatus, func(t *testing.T) {
			server := serve(t, executedServerError(), clientError(idempotencyKeyStatusHeader, keyStatus))

			_, err := clientFor(server.URL).post()

			require.False(t, writeFailureOf(t, err).OutcomeIsUnknown)
		})
	}
}

func TestAServerErrorFollowedByAClientErrorThatDidNotHandleTheKeyKeepsTheOutcomeUnknown(t *testing.T) {
	cases := map[string]reply{
		"a 400 without Idempotency-Key-Status": clientError(),
		"a 404 without Idempotency-Key-Status": status(404),
		"a 400 that ignored the key":           clientError(idempotencyKeyStatusHeader, "ignored"),
		"a 401":                                status(401, idempotencyKeyStatusHeader, "executed"),
		"a 403":                                status(403),
		"a 407":                                status(407),
	}
	for name, secondReply := range cases {
		t.Run(name, func(t *testing.T) {
			server := serve(t, executedServerError(), secondReply)

			_, err := clientFor(server.URL).post()

			require.True(t, writeFailureOf(t, err).OutcomeIsUnknown)
		})
	}
}

func TestAClientErrorOnTheFirstAttemptHasAKnownOutcome(t *testing.T) {
	cases := map[string]reply{
		"that ignored the key": clientError(idempotencyKeyStatusHeader, "ignored"),
		"a 401":                status(401),
		"a 403":                status(403),
		"a 407":                status(407),
	}
	for name, firstReply := range cases {
		t.Run(name, func(t *testing.T) {
			server := serve(t, firstReply)

			_, err := clientFor(server.URL).post()

			require.False(t, writeFailureOf(t, err).OutcomeIsUnknown)
		})
	}
}

func TestAServerErrorFollowedByASuccessSucceeds(t *testing.T) {
	server := serve(t, executedServerError(), ok())

	result, err := clientFor(server.URL).post()

	require.NoError(t, err)
	require.Equal(t, "anEvent", result.Key)
}

func TestNoRetryStartsMoreThanFiveMinutesAfterTheCallStarted(t *testing.T) {
	var client *testClient
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		client.clock.advance(4*time.Minute + 45*time.Second)
		rateLimited("Retry-After", "16")(w, r)
	}, ok())
	client = clientFor(server.URL)

	_, err := client.post()

	require.Error(t, err)
	require.Empty(t, client.clock.waits())
	require.Len(t, server.requests(), 1)
}

func TestARetryWhoseWaitOverranTheFiveMinuteDeadlineIsNotSent(t *testing.T) {
	server := serve(t, rateLimited(), ok())
	client := clientFor(server.URL)
	client.clock.overrun = 5 * time.Minute

	_, err := client.post()

	require.Error(t, err)
	require.Len(t, server.requests(), 1)
}

func TestACallThatTookMoreThanFiveMinutesIsNotRetried(t *testing.T) {
	var client *testClient
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		client.clock.advance(5 * time.Minute)
		rateLimited()(w, r)
	}, ok())
	client = clientFor(server.URL)

	_, err := client.post()

	require.Error(t, err)
	require.Len(t, server.requests(), 1)
}

func TestACallThatTheCallerCancelsIsNotRetried(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		t.Run(method, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			server := serve(t, func(w http.ResponseWriter, r *http.Request) {
				cancel()
				slow()(w, r)
			}, ok())

			_, err := clientFor(server.URL).send(ctx, method)

			require.ErrorIs(t, err, context.Canceled)
			require.Len(t, server.requests(), 1)
			if method == http.MethodPost {
				require.True(t, writeFailureOf(t, err).OutcomeIsUnknown)
			}
		})
	}
}

func TestCancellingTheCallDuringTheWaitReturnsTheLastResponse(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := serve(t, rateLimited(), ok())
	client := clientFor(server.URL)
	client.clock.beforeSleep = cancel

	_, err := client.send(ctx, http.MethodPost)

	var seatsioError *SeatsioError
	require.ErrorAs(t, err, &seatsioError)
	require.Equal(t, 429, seatsioError.Status)
	require.Len(t, server.requests(), 1)
}

func TestARealWaitEndsWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	start := time.Now()

	err := systemClock{}.Sleep(ctx, 10*time.Second)

	require.ErrorIs(t, err, context.Canceled)
	require.Less(t, time.Since(start), 5*time.Second)
}

func TestARequestThatFailsBeforeItIsSentIsNotRetriedAndHasAKnownOutcome(t *testing.T) {
	client := clientFor("unsupported://localhost")

	_, err := client.post()

	require.False(t, writeFailureOf(t, err).OutcomeIsUnknown)
	require.Empty(t, client.clock.waits())
}

func TestEachWaitIsBetweenHalfAndAllOfTheExponentialBackoff(t *testing.T) {
	for _, jitter := range []struct {
		name   string
		random func(n int64) int64
		waits  []time.Duration
	}{
		{"shortest", shortestJitter, []time.Duration{200, 400, 800, 1600, 3200}},
		{"longest", func(n int64) int64 { return n - 1 }, []time.Duration{400, 800, 1600, 3200, 6400}},
	} {
		t.Run(jitter.name, func(t *testing.T) {
			server := serve(t, rateLimited(), rateLimited(), rateLimited(), rateLimited(), rateLimited(), rateLimited())
			clock := newFakeClock()
			client := ApiClientWithRetries("aSecretKey", server.URL, newRetries(clock, jitter.random))

			_, _ = client.R().Post("/events")

			var expected []time.Duration
			for _, w := range jitter.waits {
				expected = append(expected, w*time.Millisecond)
			}
			require.Equal(t, expected, clock.waits())
		})
	}
}

func TestARetryAfterHeaderLengthensTheWait(t *testing.T) {
	server := serve(t, rateLimited("Retry-After", "3"), ok())
	client := clientFor(server.URL)

	_, err := client.post()

	require.NoError(t, err)
	require.Equal(t, []time.Duration{3 * time.Second}, client.clock.waits())
}

func TestARetryAfterHeaderShorterThanTheBackoffDoesNotShortenTheWait(t *testing.T) {
	server := serve(t, rateLimited(), rateLimited(), rateLimited("Retry-After", "0"), ok())
	client := clientFor(server.URL)

	_, err := client.post()

	require.NoError(t, err)
	require.Equal(t, []time.Duration{200 * time.Millisecond, 400 * time.Millisecond, 800 * time.Millisecond}, client.clock.waits())
}

func TestARetryAfterOfThirtySecondsIsWaitedFor(t *testing.T) {
	server := serve(t, rateLimited("Retry-After", "30"), ok())
	client := clientFor(server.URL)

	_, err := client.post()

	require.NoError(t, err)
	require.Equal(t, []time.Duration{30 * time.Second}, client.clock.waits())
}

func TestGivesUpAtOnceWhenRetryAfterAsksForMoreThanThirtySeconds(t *testing.T) {
	for _, retryAfter := range []string{"31", "3600", "99999999999999999999"} {
		t.Run(retryAfter, func(t *testing.T) {
			cases := map[string]reply{
				"a 429":           rateLimited("Retry-After", retryAfter),
				"an executed 5xx": executedServerError("Retry-After", retryAfter),
				"a key in use":    keyInUse("Retry-After", retryAfter),
			}
			for name, firstReply := range cases {
				t.Run(name, func(t *testing.T) {
					server := serve(t, firstReply, ok())
					client := clientFor(server.URL)

					_, err := client.post()

					require.Error(t, err)
					require.Empty(t, client.clock.waits())
				})
			}
		})
	}
}

func TestARetryAfterOnAServerErrorOrAKeyInUseIsWaitedFor(t *testing.T) {
	cases := map[string]reply{
		"an executed 5xx": executedServerError("Retry-After", "3"),
		"a key in use":    keyInUse("Retry-After", "3"),
	}
	for name, firstReply := range cases {
		t.Run(name, func(t *testing.T) {
			server := serve(t, firstReply, ok())
			client := clientFor(server.URL)

			_, err := client.post()

			require.NoError(t, err)
			require.Equal(t, []time.Duration{3 * time.Second}, client.clock.waits())
		})
	}
}

func TestTheWaitsOfOneCallAddUpToAtMostSixtySeconds(t *testing.T) {
	server := serve(t, rateLimited("Retry-After", "25"), rateLimited("Retry-After", "25"), rateLimited("Retry-After", "9"), rateLimited(), ok())
	client := clientFor(server.URL)

	_, err := client.post()

	require.NoError(t, err)
	require.Equal(t, []time.Duration{25 * time.Second, 25 * time.Second, 9 * time.Second, time.Second}, client.clock.waits())
}

func TestGivesUpWhenTheSixtySecondsAreUsedUp(t *testing.T) {
	server := serve(t, rateLimited("Retry-After", "30"), rateLimited("Retry-After", "30"), rateLimited(), ok())
	client := clientFor(server.URL)

	_, err := client.post()

	require.Error(t, err)
	require.Len(t, server.requests(), 3)
}

func TestGivesUpInsteadOfRetryingBeforeRetryAfterWhenTheSixtySecondsAreNearlyUsedUp(t *testing.T) {
	server := serve(t, rateLimited("Retry-After", "30"), rateLimited("Retry-After", "20"), rateLimited("Retry-After", "20"), ok())
	client := clientFor(server.URL)

	_, err := client.post()

	require.Error(t, err)
	require.Len(t, server.requests(), 3)
	require.Equal(t, []time.Duration{30 * time.Second, 20 * time.Second}, client.clock.waits())
}

func TestAnUnparsableRetryAfterIsIgnored(t *testing.T) {
	for _, retryAfter := range []string{"soon", "-1", "1.5", "Wed, 21 Oct 2026 07:28:00 GMT"} {
		t.Run(retryAfter, func(t *testing.T) {
			server := serve(t, rateLimited("Retry-After", retryAfter), ok())
			client := clientFor(server.URL)

			_, err := client.post()

			require.NoError(t, err)
			require.Equal(t, []time.Duration{200 * time.Millisecond}, client.clock.waits())
		})
	}
}

func TestErrorResponsesToAWriteHaveTheKeyAndTheStatus(t *testing.T) {
	cases := map[string]reply{
		"an error code":         clientError(),
		"an empty JSON object":  jsonReply(422, `{}`),
		"no errors":             jsonReply(422, `{"errors": []}`),
		"a malformed JSON body": jsonReply(422, `malformed`),
		"an empty text body":    status(422, "Content-Type", "text/plain"),
		"no content type":       func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(422); _, _ = w.Write([]byte("{}")) },
	}
	for name, firstReply := range cases {
		t.Run(name, func(t *testing.T) {
			server := serve(t, firstReply)

			_, err := clientFor(server.URL).post()

			failure := writeFailureOf(t, err)
			require.Equal(t, server.keys()[0], failure.IdempotencyKey)
			require.Contains(t, []int{400, 422}, failure.Status)
		})
	}
}

func TestErrorResponsesToAReadKeepTheirShape(t *testing.T) {
	server := serve(t, clientError(), jsonReply(422, `{"errors": []}`))
	client := clientFor(server.URL)

	_, apiErr := client.get()
	_, otherErr := client.get()

	require.Equal(t, &SeatsioError{Code: "EVENT_NOT_FOUND", Message: "Event not found"}, apiErr)
	require.EqualError(t, otherErr, `server returned error 422. Body: {"errors": []}`)
	_, apiErrIsWriteFailure := WriteFailureOf(apiErr)
	require.False(t, apiErrIsWriteFailure)
	_, otherErrIsWriteFailure := WriteFailureOf(otherErr)
	require.False(t, otherErrIsWriteFailure)
}

func TestAnErrorResponseWithoutAnApiErrorToAWriteKeepsItsMessage(t *testing.T) {
	server := serve(t, status(404))

	_, err := clientFor(server.URL).post()

	require.EqualError(t, err, "server returned error 404. Body: ")
	var requestError *RequestError
	require.ErrorAs(t, err, &requestError)
	require.Equal(t, 404, requestError.Status)
}

func TestAConnectionFailureOfAWriteWrapsTheCause(t *testing.T) {
	client := clientFor("http://" + closedPort(t))

	_, err := client.post()

	var opError *net.OpError
	require.ErrorAs(t, err, &opError)
	require.Contains(t, err.Error(), "connection refused")
}

func TestAConnectionFailureOfAReadHasNoKey(t *testing.T) {
	client := clientFor("http://" + closedPort(t))

	_, err := client.get()

	require.Error(t, err)
	_, isWriteFailure := WriteFailureOf(err)
	require.False(t, isWriteFailure)
	var requestError *RequestError
	require.False(t, errors.As(err, &requestError))
}
