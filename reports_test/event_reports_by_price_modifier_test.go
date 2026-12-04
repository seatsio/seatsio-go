package reports

import (
	"testing"

	"github.com/seatsio/seatsio-go/v13"
	"github.com/seatsio/seatsio-go/v13/events"
	"github.com/seatsio/seatsio-go/v13/reports"
	"github.com/seatsio/seatsio-go/v13/test_util"
	"github.com/stretchr/testify/require"
)

func createEventWithPriceModifiers(t *testing.T, client *seatsio.SeatsioClient, chartKey string) *events.Event {
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey, EventParams: &events.EventParams{
		PriceModifiers:       &[]events.PriceModifier{{Key: "aisle", Name: "Aisle"}, {Key: "gold", Name: "Gold"}},
		ObjectPriceModifiers: &map[string]string{"A-1": "aisle", "A-2": "aisle", "B-1": "gold"},
	}})
	require.NoError(t, err)
	return event
}

func TestDetailedReportItemHasPriceModifier(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	event := createEventWithPriceModifiers(t, client, chartKey)

	report, err := client.EventReports.ByLabel(test_util.RequestContext(), event.Key)
	require.NoError(t, err)

	require.Equal(t, "aisle", report.Items["A-1"][0].PriceModifierKey)
	require.Equal(t, "Aisle", report.Items["A-1"][0].PriceModifierName)
	require.Empty(t, report.Items["A-3"][0].PriceModifierKey)
}

func TestDetailedReportByPriceModifier(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	event := createEventWithPriceModifiers(t, client, chartKey)

	report, err := client.EventReports.ByPriceModifier(test_util.RequestContext(), event.Key)
	require.NoError(t, err)

	require.Equal(t, 2, len(report.Items["aisle"]))
	require.Equal(t, 1, len(report.Items["gold"]))
	require.NotEmpty(t, report.Items[reports.NoPriceModifier])
}

func TestDetailedReportBySpecificPriceModifier(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	event := createEventWithPriceModifiers(t, client, chartKey)

	items, err := client.EventReports.BySpecificPriceModifier(test_util.RequestContext(), event.Key, "aisle")
	require.NoError(t, err)

	var labels []string
	for _, item := range items {
		labels = append(labels, item.Label)
	}
	require.ElementsMatch(t, []string{"A-1", "A-2"}, labels)
}

func TestDetailedReportBySpecificPriceModifierWithoutPriceModifier(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	event := createEventWithPriceModifiers(t, client, chartKey)

	items, err := client.EventReports.BySpecificPriceModifier(test_util.RequestContext(), event.Key, reports.NoPriceModifier)
	require.NoError(t, err)

	require.NotEmpty(t, items)
	for _, item := range items {
		require.NotContains(t, []string{"A-1", "A-2", "B-1"}, item.Label)
		require.Empty(t, item.PriceModifierKey)
	}
}

func TestSummaryByPriceModifier(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	event := createEventWithPriceModifiers(t, client, chartKey)
	_, err := client.Events.ChangeObjectStatus(test_util.RequestContext(), []string{event.Key}, []string{"A-1"}, events.BOOKED)
	require.NoError(t, err)

	report, err := client.EventReports.SummaryByPriceModifier(test_util.RequestContext(), event.Key)
	require.NoError(t, err)

	require.Equal(t, 2, report.Items["aisle"].Count)
	require.Equal(t, map[string]int{"booked": 1, "free": 1}, report.Items["aisle"].ByStatus)
	require.Equal(t, 1, report.Items["gold"].Count)
	require.Greater(t, report.Items[reports.NoPriceModifier].Count, 0)
}

func TestDeepSummaryByPriceModifier(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	event := createEventWithPriceModifiers(t, client, chartKey)
	_, err := client.Events.ChangeObjectStatus(test_util.RequestContext(), []string{event.Key}, []string{"A-1"}, events.BOOKED)
	require.NoError(t, err)

	report, err := client.EventReports.DeepSummaryByPriceModifier(test_util.RequestContext(), event.Key)
	require.NoError(t, err)

	require.Equal(t, 2, report.Items["aisle"].Count)
	require.Equal(t, 2, report.Items["aisle"].BySection["NO_SECTION"].Count)
	require.Equal(t, 1, report.Items["aisle"].BySection["NO_SECTION"].ByAvailability["not_available"])
	require.Greater(t, report.Items[reports.NoPriceModifier].Count, 0)
}
