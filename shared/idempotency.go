package shared

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/imroc/req/v3"
)

const IdempotencyKeyHeader = "idempotency-key"

const keyHeaderTheTransportDoesNotReplay = "idempotency-key"

var keyHeadersTheTransportReplays = []string{IdempotencyKeyHeader, "X-Idempotency-Key"}

const idempotencyKeyStatusHeader = "Idempotency-Key-Status"

func isWrite(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return false
	default:
		return true
	}
}

func newIdempotencyKey() string {
	return uuid.NewString()
}

func sendOnlyTheCallsKey(r *req.Request, key string) {
	for name := range r.Headers {
		if isKeyHeader(name) {
			delete(r.Headers, name)
		}
	}
	if key != "" {
		r.Headers[keyHeaderTheTransportDoesNotReplay] = []string{key}
	}
}

func isKeyHeader(name string) bool {
	for _, keyHeader := range keyHeadersTheTransportReplays {
		if strings.EqualFold(name, keyHeader) {
			return true
		}
	}
	return false
}

func keyStatusOf(resp *req.Response) string {
	return strings.ToLower(strings.TrimSpace(resp.Header.Get(idempotencyKeyStatusHeader)))
}

func keyWasHonoured(resp *req.Response) bool {
	return keyStatusOf(resp) == "executed"
}

func keyWasIgnored(resp *req.Response) bool {
	return keyStatusOf(resp) == "ignored"
}

func keyWasHandled(resp *req.Response) bool {
	status := keyStatusOf(resp)
	return status != "" && !keyWasIgnored(resp)
}
