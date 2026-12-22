package seatsio

import (
	"testing"
	"time"

	"github.com/seatsio/seatsio-go/v13/shared"
	"github.com/seatsio/seatsio-go/v13/test_util"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	_, _ = shared.ApiClient("aSecretKey", test_util.HttpbinURL()).R().Get("/status/200")
	m.Run()
}

const shortestTotalJitteredBackoff = (400 + 800 + 1600 + 3200 + 6400) / 2 * time.Millisecond

func TestAbortsEventuallyIfServerKeepsReturning429(t *testing.T) {
	t.Parallel()
	start := time.Now()

	response, _ := shared.ApiClient("aSecretKey", test_util.HttpbinURL()).
		R().
		Get("/status/429")

	elapsed := time.Since(start)
	require.GreaterOrEqual(t, elapsed, shortestTotalJitteredBackoff)
	require.Less(t, elapsed, 25*time.Second)
	require.Equal(t, 429, response.StatusCode)
}

func TestAbortsDirectlyIfServerReturnsOtherErrorThan429(t *testing.T) {
	t.Parallel()
	start := time.Now()

	response, _ := shared.ApiClient("aSecretKey", test_util.HttpbinURL()).
		R().
		Get("/status/400")

	elapsed := time.Now().Sub(start)
	require.Less(t, int(elapsed.Seconds()), 5)
	require.Equal(t, 400, response.StatusCode)
}

func TestReturnsSuccessfullyWhenServerSends429FirstAndThenSuccess(t *testing.T) {
	t.Parallel()
	for i := 0; i < 20; i++ {
		response, _ := shared.ApiClient("aSecretKey", test_util.HttpbinURL()).
			R().
			Get("/status/429:0.25,204:0.75")

		require.Equal(t, 204, response.StatusCode)
	}
}

func TestMaxRecountMustNotBeNegative(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	client := NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	err := client.SetMaxRetries(-1)
	require.Equal(t, "retry count must not be negative", err.Error())
}
