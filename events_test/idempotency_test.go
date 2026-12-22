package events_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/imroc/req/v3"
	"github.com/seatsio/seatsio-go/v13"
	"github.com/seatsio/seatsio-go/v13/events"
	"github.com/seatsio/seatsio-go/v13/shared"
	"github.com/seatsio/seatsio-go/v13/test_util"
	"github.com/stretchr/testify/require"
)

var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func companyAndChart(t *testing.T, idempotencyEnabled bool) (*test_util.TestCompany, string) {
	var company *test_util.TestCompany
	if idempotencyEnabled {
		company = test_util.CreateTestCompanyWithIdempotencyEnabled(t)
	} else {
		company = test_util.CreateTestCompany(t)
	}
	return company, test_util.CreateTestChart(t, company.Admin.SecretKey)
}

func createEventWithKey(t *testing.T, secretKey string, body map[string]string, key string) *req.Response {
	response, err := req.C().
		SetBaseURL(test_util.BaseUrl).
		SetCommonBasicAuth(secretKey, "").
		R().
		SetHeader(shared.IdempotencyKeyHeader, key).
		SetBody(body).
		Post("/events")
	require.NoError(t, err)
	return response
}

func TestTheSameKeyReplaysTheResponse(t *testing.T) {
	t.Parallel()
	company, chartKey := companyAndChart(t, true)
	key := uuid.NewString()

	first := createEventWithKey(t, company.Admin.SecretKey, map[string]string{"chartKey": chartKey}, key)
	second := createEventWithKey(t, company.Admin.SecretKey, map[string]string{"chartKey": chartKey}, key)

	require.True(t, first.IsSuccessState())
	require.Equal(t, first.String(), second.String())
	require.Equal(t, "executed", first.GetHeader("Idempotency-Key-Status"))
	require.Equal(t, "replayed", second.GetHeader("Idempotency-Key-Status"))
}

func TestTheSameKeyWithADifferentRequestIsRejected(t *testing.T) {
	t.Parallel()
	company, chartKey := companyAndChart(t, true)
	key := uuid.NewString()
	createEventWithKey(t, company.Admin.SecretKey, map[string]string{"chartKey": chartKey}, key)

	second := createEventWithKey(t, company.Admin.SecretKey, map[string]string{"chartKey": chartKey, "eventKey": "anotherEvent"}, key)

	require.Contains(t, second.String(), "IDEMPOTENCY_KEY_REUSED")
}

func TestTheKeyIsIgnoredWhenIdempotencyIsNotEnabledForTheCompany(t *testing.T) {
	t.Parallel()
	company, chartKey := companyAndChart(t, false)
	key := uuid.NewString()

	first := createEventWithKey(t, company.Admin.SecretKey, map[string]string{"chartKey": chartKey}, key)
	second := createEventWithKey(t, company.Admin.SecretKey, map[string]string{"chartKey": chartKey}, key)

	require.NotEqual(t, first.String(), second.String())
	require.Equal(t, "ignored", first.GetHeader("Idempotency-Key-Status"))
}

func TestTheKeyIsAvailableOnAFailedWrite(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompanyWithIdempotencyEnabled(t)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)

	_, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: "unknownChart"})

	var seatsioError *shared.SeatsioError
	require.ErrorAs(t, err, &seatsioError)
	require.Equal(t, "CHART_NOT_FOUND", seatsioError.Code)
	require.Regexp(t, uuidV4, seatsioError.IdempotencyKey)
	require.False(t, seatsioError.OutcomeIsUnknown)
	require.Equal(t, 404, seatsioError.Status)
}

func TestALostResponseIsNotRetriedAndHasAnUnknownOutcome(t *testing.T) {
	for _, idempotencyEnabled := range []bool{true, false} {
		t.Run(map[bool]string{true: "idempotency enabled", false: "idempotency disabled"}[idempotencyEnabled], func(t *testing.T) {
			t.Parallel()
			company, chartKey := companyAndChart(t, idempotencyEnabled)
			var requests atomic.Int32
			proxy := proxyDroppingTheResponseOf(t, 1, &requests)
			clientViaProxy := seatsio.NewSeatsioClient(proxy.URL, company.Admin.SecretKey)

			_, err := clientViaProxy.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey})

			failure, isWriteFailure := shared.WriteFailureOf(err)
			require.True(t, isWriteFailure)
			require.True(t, failure.OutcomeIsUnknown)
			require.Equal(t, int32(1), requests.Load())
			allEvents, err := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey).Events.ListAll(test_util.RequestContext())
			require.NoError(t, err)
			require.Len(t, allEvents, 1)
		})
	}
}

func proxyDroppingTheResponseOf(t *testing.T, requestToDrop int32, requests *atomic.Int32) *httptest.Server {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestNumber := requests.Add(1)
		forwarded, err := http.NewRequestWithContext(r.Context(), r.Method, test_util.BaseUrl+r.URL.RequestURI(), r.Body)
		if err != nil {
			panic(err)
		}
		forwarded.Header = r.Header.Clone()
		response, err := http.DefaultClient.Do(forwarded)
		if err != nil {
			panic(http.ErrAbortHandler)
		}
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		if requestNumber == requestToDrop {
			panic(http.ErrAbortHandler)
		}
		for name, values := range response.Header {
			w.Header()[name] = values
		}
		w.WriteHeader(response.StatusCode)
		_, _ = w.Write(body)
	}))
	t.Cleanup(proxy.Close)
	return proxy
}
