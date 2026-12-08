package events_test

import (
	"testing"
	"time"

	"github.com/seatsio/seatsio-go/v13"
	"github.com/seatsio/seatsio-go/v13/events"
	"github.com/seatsio/seatsio-go/v13/seasons"
	"github.com/seatsio/seatsio-go/v13/shared"
	"github.com/seatsio/seatsio-go/v13/test_util"
	"github.com/stretchr/testify/require"
)

func TestUpdateEventEventKey(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey})
	require.NoError(t, err)

	err = client.Events.Update(test_util.RequestContext(), event.Key, &events.UpdateEventParams{EventParams: &events.EventParams{EventKey: "newKey"}})
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), "newKey")
	require.NoError(t, err)
	require.Equal(t, "newKey", updatedEvent.Key)
}

func TestUpdateEventName(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey, EventParams: &events.EventParams{
		Name: "foo",
	}})
	require.NoError(t, err)

	err = client.Events.Update(test_util.RequestContext(), event.Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		Name: "bar",
	}})
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), event.Key)
	require.NoError(t, err)
	require.Equal(t, "bar", updatedEvent.Name)
}

func TestUpdateEventDate(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	now, _ := time.Parse(time.DateOnly, "2023-07-18")
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey, EventParams: &events.EventParams{
		Date: events.DateFormat(&now),
	}})
	require.NoError(t, err)

	updatedDate := "2023-08-03"
	err = client.Events.Update(test_util.RequestContext(), event.Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		Date: updatedDate,
	}})
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), event.Key)
	require.NoError(t, err)
	require.Equal(t, updatedDate, updatedEvent.Date)
}

func TestUpdateEventTableBookingConfig(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChartWithTables(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey})
	require.NoError(t, err)

	tableBookingConfig := events.TableBookingConfig{Mode: events.CUSTOM, Tables: map[string]events.TableBookingMode{
		"T1": events.BY_TABLE, "T2": events.BY_SEAT,
	}}
	err = client.Events.Update(test_util.RequestContext(), event.Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		TableBookingConfig: &tableBookingConfig,
	}})
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), event.Key)
	require.NoError(t, err)
	require.Equal(t, tableBookingConfig, updatedEvent.TableBookingConfig)
}

func TestUpdateEventObjectCategories(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey})
	require.NoError(t, err)

	objectCategories := map[string]events.CategoryKey{
		"A-1": {10},
	}
	err = client.Events.Update(test_util.RequestContext(), event.Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		ObjectCategories: &objectCategories,
	}})
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), event.Key)
	require.NoError(t, err)
	require.Equal(t, objectCategories, updatedEvent.ObjectCategories)
}

func TestUpdateEventRemoveObjectCategories(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey, EventParams: &events.EventParams{
		ObjectCategories: &map[string]events.CategoryKey{
			"A-1": {10},
		},
	}})
	require.NoError(t, err)

	objectCategories := map[string]events.CategoryKey{}
	err = client.Events.Update(test_util.RequestContext(), event.Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		ObjectCategories: &objectCategories,
	}})
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), event.Key)
	require.NoError(t, err)
	require.Empty(t, updatedEvent.ObjectCategories)
}

func TestUpdateEventCategories(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey})
	require.NoError(t, err)

	category := events.Category{Key: events.CategoryKey{Key: "eventCategory"}, Label: "event-level category", Color: "#AAABBB"}
	categories := []events.Category{
		category,
	}
	err = client.Events.Update(test_util.RequestContext(), event.Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		Categories: &categories,
	}})
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), event.Key)
	require.NoError(t, err)
	require.Contains(t, updatedEvent.Categories, category)
}

func TestUpdateEventRemoveCategories(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	category := events.Category{Key: events.CategoryKey{Key: "eventCategory"}, Label: "event-level category", Color: "#AAABBB"}
	categories := []events.Category{
		category,
	}
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey, EventParams: &events.EventParams{
		Categories: &categories,
	}})
	require.NoError(t, err)

	err = client.Events.Update(test_util.RequestContext(), event.Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		Categories: &[]events.Category{},
	}})
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), event.Key)
	require.NoError(t, err)
	require.NotContains(t, updatedEvent.Categories, category)
}

func TestUpdateEventIsInThePast(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	_, err := client.Seasons.CreateWithOptions(test_util.RequestContext(), chartKey, &seasons.CreateSeasonParams{EventKeys: []string{"event1"}})
	require.NoError(t, err)

	err = client.Events.Update(test_util.RequestContext(), "event1", &events.UpdateEventParams{IsInThePast: shared.OptionalBool(true)})
	require.NoError(t, err)
	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), "event1")
	require.NoError(t, err)
	require.True(t, updatedEvent.IsInThePast)
}

func TestUpdateEventPriceModifiers(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey})
	require.NoError(t, err)

	priceModifiers := []events.PriceModifier{{Key: "aisle", Name: "Aisle", Color: "#00AAFF"}}
	objectPriceModifiers := map[string]string{"A-1": "aisle"}
	err = client.Events.Update(test_util.RequestContext(), event.Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		PriceModifiers:       &priceModifiers,
		ObjectPriceModifiers: &objectPriceModifiers,
	}})
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), event.Key)
	require.NoError(t, err)
	require.Equal(t, priceModifiers, updatedEvent.PriceModifiers)
	require.Equal(t, objectPriceModifiers, updatedEvent.ObjectPriceModifiers)
	require.Equal(t, objectPriceModifiers, updatedEvent.OwnObjectPriceModifiers)
}

func TestUpdateEventRemoveObjectPriceModifiers(t *testing.T) {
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

	err = client.Events.Update(test_util.RequestContext(), event.Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		ObjectPriceModifiers: &map[string]string{},
	}})
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), event.Key)
	require.NoError(t, err)
	require.Empty(t, updatedEvent.ObjectPriceModifiers)
	require.Equal(t, priceModifiers, updatedEvent.PriceModifiers)
}

func TestUpdateEventKeepsPriceModifiersWhenOmitted(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	priceModifiers := []events.PriceModifier{{Key: "aisle", Name: "Aisle", Color: "#00AAFF"}}
	objectPriceModifiers := map[string]string{"A-1": "aisle"}
	event, err := client.Events.Create(test_util.RequestContext(), &events.CreateEventParams{ChartKey: chartKey, EventParams: &events.EventParams{
		PriceModifiers:       &priceModifiers,
		ObjectPriceModifiers: &objectPriceModifiers,
	}})
	require.NoError(t, err)

	err = client.Events.Update(test_util.RequestContext(), event.Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		Name: "a new name",
	}})
	require.NoError(t, err)

	updatedEvent, err := client.Events.Retrieve(test_util.RequestContext(), event.Key)
	require.NoError(t, err)
	require.Equal(t, priceModifiers, updatedEvent.PriceModifiers)
	require.Equal(t, objectPriceModifiers, updatedEvent.ObjectPriceModifiers)
}

func TestNoPriceModifierTakesAwayTheSeasonsPriceModifierForOneEventInTheSeason(t *testing.T) {
	t.Parallel()
	company := test_util.CreateTestCompany(t)
	chartKey := test_util.CreateTestChart(t, company.Admin.SecretKey)
	client := seatsio.NewSeatsioClient(test_util.BaseUrl, company.Admin.SecretKey)
	season, err := client.Seasons.CreateWithOptions(test_util.RequestContext(), chartKey, &seasons.CreateSeasonParams{
		PriceModifiers:       &[]events.PriceModifier{{Key: "aisle", Name: "Aisle", Color: "#00AAFF"}},
		ObjectPriceModifiers: &map[string]string{"A-1": "aisle", "A-2": "aisle"},
	})
	require.NoError(t, err)
	eventsInSeason, err := client.Seasons.CreateEventsWithEventKeys(test_util.RequestContext(), season.Key, "event1")
	require.NoError(t, err)

	err = client.Events.Update(test_util.RequestContext(), eventsInSeason[0].Key, &events.UpdateEventParams{EventParams: &events.EventParams{
		ObjectPriceModifiers: &map[string]string{"A-2": events.NoPriceModifier},
	}})
	require.NoError(t, err)

	event, err := client.Events.Retrieve(test_util.RequestContext(), eventsInSeason[0].Key)
	require.NoError(t, err)
	require.Equal(t, map[string]string{"A-1": "aisle", "A-2": events.NoPriceModifier}, event.ObjectPriceModifiers)
	require.Equal(t, map[string]string{"A-2": events.NoPriceModifier}, event.OwnObjectPriceModifiers)

	objectInfos, err := client.Events.RetrieveObjectInfo(test_util.RequestContext(), event.Key, "A-1", "A-2")
	require.NoError(t, err)
	require.Equal(t, "aisle", objectInfos["A-1"].PriceModifierKey)
	require.Empty(t, objectInfos["A-2"].PriceModifierKey)
}
