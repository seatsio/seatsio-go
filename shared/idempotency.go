package shared

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/imroc/req/v3"
)

const IdempotencyKeyHeader = "idempotency-key"

const keyHeaderTheTransportDoesNotReplay = "idempotency-key"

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
		if strings.EqualFold(name, IdempotencyKeyHeader) {
			delete(r.Headers, name)
		}
	}
	if key != "" {
		r.Headers[keyHeaderTheTransportDoesNotReplay] = []string{key}
	}
}

func keyStatusOf(resp *req.Response) string {
	return strings.ToLower(strings.TrimSpace(resp.Header.Get(idempotencyKeyStatusHeader)))
}

func keyWasHonoured(resp *req.Response) bool {
	return keyStatusOf(resp) == "executed"
}

func keyWasHandled(resp *req.Response) bool {
	status := keyStatusOf(resp)
	return status != "" && status != "ignored"
}
