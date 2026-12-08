package events

import (
	"testing"

	"github.com/seatsio/seatsio-go/v13"
	"github.com/seatsio/seatsio-go/v13/events"
	"github.com/seatsio/seatsio-go/v13/seasons"
	"github.com/seatsio/seatsio-go/v13/test_util"
	"github.com/stretchr/testify/require"
)

func TestRemoveObjectPriceModifiers(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	priceModifiers := []events.PriceModifier{{Key: "aisle", Name: "Aisle", Color: "#00AAFF"}}
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey, EventParams: &events.EventParams{
		PriceModifiers:       &priceModifiers,
		ObjectPriceModifiers: &map[string]string{"A-1": "aisle"},
	}})
	require.NoError(t, err)

	err = client.Events.RemoveObjectPriceModifiers(test_util.RequestContext(), event.Key)
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), event.Key)
	require.NoError(t, err)
	require.Empty(t, updatedEvent.ObjectPriceModifiers)
	require.Equal(t, priceModifiers, updatedEvent.PriceModifiers)
}

func TestRemoveObjectPriceModifiersOfEventInSeasonKeepsTheSeasonsPriceModifiers(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	season, err := client.Seasons.CreateWithOptions(test_util.RequestContext(), chartKey, &seasons.CreateSeasonParams{
		PriceModifiers:       &[]events.PriceModifier{{Key: "aisle", Name: "Aisle", Color: "#00AAFF"}},
		ObjectPriceModifiers: &map[string]string{"A-1": "aisle"},
	})
	require.NoError(t, err)
	eventsInSeason, err := client.Seasons.CreateEventsWithEventKeys(test_util.RequestContext(), season.Key, "event1")
	require.NoError(t, err)
	err = client.Events.Update(test_util.RequestContext(), eventsInSeason[0].Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		ObjectPriceModifiers: &map[string]string{"A-1": events.NoPriceModifier},
	}})
	require.NoError(t, err)

	err = client.Events.RemoveObjectPriceModifiers(test_util.RequestContext(), eventsInSeason[0].Key)
	require.NoError(t, err)

	event, err := client.Events.Retrieve(test_util.RequestContext(), eventsInSeason[0].Key)
	require.NoError(t, err)
	require.Equal(t, map[string]string{"A-1": "aisle"}, event.ObjectPriceModifiers)
	require.Empty(t, event.OwnObjectPriceModifiers)
}

func TestEventInSeasonHasTheSeasonsObjectPriceModifiers(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	season, err := client.Seasons.CreateWithOptions(test_util.RequestContext(), chartKey, &seasons.CreateSeasonParams{
		PriceModifiers:       &[]events.PriceModifier{{Key: "aisle", Name: "Aisle", Color: "#00AAFF"}},
		ObjectPriceModifiers: &map[string]string{"A-1": "aisle"},
	})
	require.NoError(t, err)
	eventsInSeason, err := client.Seasons.CreateEventsWithEventKeys(test_util.RequestContext(), season.Key, "event1")
	require.NoError(t, err)
	err = client.Events.Update(test_util.RequestContext(), eventsInSeason[0].Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		ObjectPriceModifiers: &map[string]string{"A-1": events.NoPriceModifier},
	}})
	require.NoError(t, err)

	event, err := client.Events.Retrieve(test_util.RequestContext(), eventsInSeason[0].Key)
	require.NoError(t, err)
	require.Equal(t, map[string]string{"A-1": "aisle"}, event.Season.ObjectPriceModifiers)
}
