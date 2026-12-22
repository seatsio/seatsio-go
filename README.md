# seatsio-go, the official Seats.io Go SDK

[![Build](https://github.com/seatsio/seatsio-go/workflows/Build/badge.svg)](https://github.com/seatsio/seatsio-go/actions/workflows/build.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/seatsio/seatsio-go)](https://goreportcard.com/report/github.com/seatsio/seatsio-go)
![License](https://img.shields.io/github/license/seatsio/seatsio-go)
![GitHub release (with filter)](https://img.shields.io/github/v/release/seatsio/seatsio-go?sort=semver&display_name=tag)
[![Go Reference](https://pkg.go.dev/badge/github.com/seatsio/seatsio-go.svg)](https://pkg.go.dev/github.com/seatsio/seatsio-go/v13)

This is the official Go client library for the [Seats.io V2 REST API](https://docs.seats.io/docs/api-overview).

## Installing

```
require (
    github.com/seatsio/seatsio-go/v13 v13.12.0
)
```

## Usage

### General instructions

To use this library, you'll need to create a `SeatsioClient`:

```go
import (
    "github.com/seatsio/seatsio-go/v13"
)

client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
```

You can find your _workspace secret key_ in the [settings section of the workspace](https://app.seats.io/workspace-settings). It is important that you keep your _secret key_ private and not expose it in-browser calls unless it is password protected.

The region should correspond to the region of your account:

- `seatsio.EU`: Europe
- `seatsio.NA`: North-America
- `seatsio.SA`: South-America
- `seatsio.OC`: Oceania

If you're unsure about your region, have a look at your [company settings page](https://app.seats.io/company-settings).

### Creating a chart and an event

```go
import (
	"context",
    "fmt"
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/charts"
    "github.com/seatsio/seatsio-go/v13/events"
)

func CreateChartAndEvent() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    chart, _ := client.Charts.Create(<context.Context>, &charts.CreateChartParams{Name: "aChart"})
    event, _ := client.Events.Create(<context.Context>, &events.CreateEventParams{ChartKey: chart.Key})
    fmt.Printf(`Created a chart with key %s and an event with key: %s`, chart.Key, event.Key)
}
```

### Creating multiple events

```go
import (
	"context",
    "fmt"
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/charts"
    "github.com/seatsio/seatsio-go/v13/events"
)

func CreateMultipleEvents() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    chart, _ := client.Charts.Create(<context.Context>, &charts.CreateChartParams{Name: "aChart"})
	result, err := client.Events.CreateMultiple(<context.Context>, 
		chartKey,
		events.CreateMultipleEventParams{EventParams: &events.EventParams{EventKey: "event1", Date: "2023-10-18"}},
		events.CreateMultipleEventParams{EventParams: &events.EventParams{EventKey: "event2", Date: "2023-10-20"}},
	)
    for _, event := range result.Events {
        fmt.Printf(`Created an event with key: %s`, event.Key)
    }
}
```

### Booking objects

Booking an object changes its status to `booked`. Booked seats are not selectable on a rendered chart.

[https://docs.seats.io/docs/api-book-objects](https://docs.seats.io/docs/api-book-objects).

```go
import (
	"context",
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/events"
)

func BookObject() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    result, _ := client.Events.Book(<context.Context>, <AN EVENT KEY>, "A-1", "A-2")
}
```

### Booking objects that are on `HOLD`

```go
import (
	"context",
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/events"
)

func BookHeldObject() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    result, _ := client.Events.BookWithHoldToken(<context.Context>, <AN EVENT KEY>, []string{"A-1", "A-2"}, <A HOLD TOKEN>)
}
```

### Booking general admission (GA) areas

Either

```go
import (
	"context",
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/events"
)

func BookGA() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    result, _ := client.Events.Book(<context.Context>, <AN EVENT KEY>, "GA1", "GA1", "GA1")
}
```

Or:

```go
import (
	"context",
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/events"
)

func BookGA() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    result, _ := client.Events.BookWithObjectProperties(<context.Context>, event.Key, events.ObjectProperties{ObjectId: "GA1", Quantity: 3})
}
```

### Releasing objects

Releasing objects changes its status to `free`. Free seats are selectable on a rendered chart.

[https://docs.seats.io/docs/api-release-objects](https://docs.seats.io/docs/api-release-objects).

```go
import (
	"context",
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/events"
)

func ReleaseObjects() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    result, _ := client.Events.Release(<context.Context>, event.Key, "A-1", "A-2")
}
```

### Changing object status

Changes the object status to a custom status of your choice. If you need more statuses than just booked and free, you can use this to change the status of a seat, table or booth to your own custom status.

[https://docs.seats.io/docs/api-custom-object-status](https://docs.seats.io/docs/api-custom-object-status)

```go
import (
	"context",
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/events"
)

func ChangeObjectStatus() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    objects, err := client.Events.ChangeObjectStatus(<context.Context>, &events.StatusChangeParams{
        Events: []string{event.Key},
        StatusChanges: events.StatusChanges{
            Status:  "unavailable",
            Objects: []events.ObjectProperties{{ObjectId: "A-1"}, {ObjectId: "A-2"}},
        },
    })
}
```

### Listing status changes

`StatusChanges()` function returns an `events.Lister`. You can use `StatusChanges().All()` to iterate over all status changes.

```go
import (
	"context",
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/events"
)

func ListStatusChanges() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    statusChanges, err := client.Events.StatusChanges(<context.Context>, event.Key, "", "objectLabel", "desc").All(shared.Pagination.PageSize(2))
    for index, change := range statusChanges {
        //Do something with the status change
    }
}
```

You can alternatively use the paginated functions to retrieve status changes. To list status changes that comes after or before a given status change, you can use `StatusChanges().ListPageAfter()` and `StatusChanges().ListPageBefore()` functions.

```go
import (
	"context",
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/events"
)

func ListStatusChanges() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    client.Events.StatusChanges(<context.Context>, <AN EVENT KEY>).ListFirstPage(<OPTIONAL parameters>)
    client.Events.statusChanges(<context.Context>, <AN EVENT KEY>).ListPageAfter(<A STATUS CHANGE ID>)
    client.Events.statusChanges(<context.Context>, <AN EVENT KEY>).ListPageBefore(<A STATUS CHANGE ID>)
}
```  

You can also pass an optional parameter to _filter_, _sort_ or _order_ status changes. For this parameter, you can you use the helper functions of events.EventSupport.

```go
import (
	"context",
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/events"
)

func ListStatusChanges() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    support := events.EventSupport
    client.Events.StatusChanges(<context.Context>, <AN EVENT KEY>, support.WithFilter("A"), support.WithSortAsc("objectLabel", "asc")).ListFirstPage(<OPTIONAL parameters>)
    client.Events.statusChanges(<context.Context>, <AN EVENT KEY>, support.WithFilter("A"), support.WithSortDesc("objectLabel", "asc")).ListPageAfter(<A STATUS CHANGE ID>)
    client.Events.statusChanges(<context.Context>, <AN EVENT KEY>, support.WithFilter("A"), support.WithSortAsc("objectLabel", "asc")).ListPageBefore(<A STATUS CHANGE ID>)
}
```  

A combination of filter, sorting order and sorting option is also possible.

### Retrieving object category and status (and other information)

```go
import (
	"context",
    "fmt"
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/events"
)

func RetrieveObjectInformation() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    info, _ := client.Events.RetrieveObjectInfo(<<context.Context>, AN EVENT KEY>, "A-1", "A-2")

    fmt.Println(info["A-1"].CategoryKey)
    fmt.Println(info["A-1"].Label)
    fmt.Println(info["A-1"].Status)

    fmt.Println(info["A-2"].CategoryKey)
    fmt.Println(info["A-2"].Label)
    fmt.Println(info["A-2"].Status)
}
```

### Event reports

Want to know which seats of an event are booked, and which ones are free? That’s where reporting comes in handy.

The report types you can choose from are:
- status
- category label
- category key
- label
- order ID

[https://docs.seats.io/docs/api-event-reports](https://docs.seats.io/docs/api-event-reports)

```go
import (
	"context",
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/reports"
)

func GetSummary() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    report, _ := client.EventReports.SummaryByStatus(<context.Context>, <AN EVENT KEY>)
}

func GetDeepReport() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    report, _ := client.EventReports.DeepSummaryByStatus(<context.Context>, <AN EVENT KEY>)
}
```

### Listing all charts

You can list all charts using `ListAll()` function which returns an array of charts.

```go
import (
	"context",
	"fmt"
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/charts"
)

func GetAllCharts() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    retrievedCharts, _ := client.Charts.ListAll(<context.Context>)
	
	fmt.Println(retrievedCharts[0].Key)
	fmt.Println(retrievedCharts[1].Key)
	fmt.Println(retrievedCharts[2].Key)
}
```

### Listing charts page by page

E.g. to show charts in a paginated list on a dashboard.

Each page contains an `Items` array of `Chart` instances, and `NextPageStartsAfter` and `PreviousPageEndsBefore` properties. Those properties are the chart IDs after which the next page starts or the previous page ends.

```go
// ... user initially opens the screen ...

import (
	"context",
	"fmt"
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/charts"
)

func GetFirstPage() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    chartsPage, _ := client.Charts.ListFirstPage(<context.Context>)

    for _, chart := range chartsPage.Items {
        fmt.Println(chart.Key)
    }
}
```

```go
// ... user clicks on 'next page' button ...

import (
	"context",
	"fmt"
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/charts"
)

func GetNextPage() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    chartsPage, err := client.Charts.List(<context.Context>).ListPageAfter(<NextPageStartsAfter>)

    for _, chart := range chartsPage.Items {
        fmt.Println(chart.Key)
    }
}
```

```go
// ... user clicks on 'previous page' button ...

import (
	"context",
	"fmt"
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/charts"
)

func GetPreviousPage() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    chartsPage, err := client.Charts.List(<context.Context>).ListPageAfter(<PreviousPageEndsBefore>)

    for _, chart := range chartsPage.Items {
        fmt.Println(chart.Key)
    }
}
```

### Creating a workspace

```go
import (
	"context"
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/workspaces"
)

func CreateWorkspace() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <WORKSPACE SECRET KEY>)
    workspace, _ := client.Workspaces.CreateProductionWorkspace(<context.Context>, "a workspace")
}
```

### Creating a chart and an event with the company admin key

```go
import (
	"context",
	"fmt"
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/charts"
    "github.com/seatsio/seatsio-go/v13/events"
)

func UsingTheCompanyAdminKey() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <COMPANY ADMIN KEY>, seatsio.ClientSupport.WorkspaceKey(<WORKSPACE PUBLIC KEY>))
    chart, _ := client.Charts.Create(<context.Context>, &charts.CreateChartParams{Name: "aChart"})
    event, _ := client.Events.Create(<context.Context>, &events.CreateEventParams{ChartKey: chart.Key})
    fmt.Printf(`Created a chart with key %s and an event with key: %s`, chart.Key, event.Key)
}
```

### Listing categories

```go
import (
	"context",
    "fmt"
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/charts"
    "github.com/seatsio/seatsio-go/v13/events"
)

func RetrieveAndListCategories() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <COMPANY ADMIN KEY>, seatsio.ClientSupport.WorkspaceKey(<WORKSPACE PUBLIC KEY>))
    categories, err := client.Charts.ListCategories(<context.Context>, <CHART KEY>)
    for _, category := range categories {
        fmt.Println(category.Label)
    }
}
```

### Updating a category

```go
import (
	"context",
    "fmt"
    "github.com/seatsio/seatsio-go/v13"
    "github.com/seatsio/seatsio-go/v13/charts"
    "github.com/seatsio/seatsio-go/v13/events"
)

func UpdateCategory() {
    client := seatsio.NewSeatsioClient(seatsio.EU, <COMPANY ADMIN KEY>, seatsio.ClientSupport.WorkspaceKey(<WORKSPACE PUBLIC KEY>))
    err = client.Charts.UpdateCategory(<context.Context>, <CHART KEY>, <CATEGORY KEY>, charts.UpdateCategoryParams{
        Label:      "New label",
        Color:      "#bbbbbb",
        Accessible: false,
    })
}
```

## Error Handling
When an API call results in an error, the `error` returned by the function is not nil and contains the following format of information:

```json
{
  "errors": [{ "code": "RATE_LIMIT_EXCEEDED", "message": "Rate limit exceeded" }],
  "messages": ["Rate limit exceeded"],
  "requestId": "123456",
  "status": 429
}
```

For a `POST` or `DELETE` request, the error also carries a `shared.WriteFailure`, which you get with `shared.WriteFailureOf(err)`. It has:

- `IdempotencyKey`, the key the request was sent with (see [Idempotency](#idempotency));
- `OutcomeIsUnknown` (see [Unknown outcome](#unknown-outcome));
- `Status`, the HTTP status of an error response, or 0 when the call failed without one: no response arrived, or a successful response couldn't be read or decoded.

An API error is a `*shared.SeatsioError`, which embeds the `WriteFailure`. Any other error of a `POST` or `DELETE` (for example, a connection failure, or a proxy that answered with an HTML error page) is a `*shared.RequestError`, which embeds the `WriteFailure` and wraps the original error, so `errors.Is` and `errors.As` still find it.

```go
event, err := client.Events.Create(ctx, &events.CreateEventParams{ChartKey: chartKey})
if failure, ok := shared.WriteFailureOf(err); ok && failure.OutcomeIsUnknown {
    // check whether the event was created before you create it again
}
```

## Idempotency

Every `POST` and `DELETE` request is sent with an `Idempotency-Key` header, a v4 UUID generated by the client. When idempotency is turned on for your company, the server executes a request with a given key at most once, and replays the original response when it receives the same request with the same key again. The server keeps a key for 10 minutes. When idempotency is off, the server ignores the key and says so in the `Idempotency-Key-Status: ignored` response header. Idempotency can be turned on or off at any time, so the client never assumes that the server honours the key.

The client always sends its own key: an `Idempotency-Key` header passed to `NewSeatsioClient` or set on a request is replaced, and an `X-Idempotency-Key` header is not sent.

## Automatic retries

The client retries a request automatically, with the same idempotency key, when:

- the request didn't reach the server (for example, the connection was refused, the host name didn't resolve, or the TLS handshake failed);
- the server was rate limiting (`429 - Too Many Requests`);
- an earlier request with the same key was still being executed (`409` with error code `IDEMPOTENCY_KEY_IN_USE`);
- the server had an internal error (`5xx`): a `GET` always, a `POST` or `DELETE` only when the response has `Idempotency-Key-Status: executed`, which means the server ran the write under its key and will replay or run it once on a retry;
- the response to a `GET` was lost (for example, a connection reset, or a response body that was cut off). A `GET` that hits the client's timeout (10 seconds) after it was sent is not retried: a query that took too long once will most likely take too long again.

A `POST` or `DELETE` is not retried after a lost response, after it hit the client's timeout, or after a `5xx` without `Idempotency-Key-Status: executed` (for example, a `502` or `504` from a load balancer, or a `5xx` marked `ignored`). The write may have run, and if the server didn't honour the key, a retry would run it again. The error is returned at once, with `OutcomeIsUnknown` set to `true`. For the same reason, once a `POST` or `DELETE` may have run, the client stops retrying it as soon as a response says `Idempotency-Key-Status: ignored`, even a `429`.

Other errors are not retried, and neither is a response that can't be decoded. A redirect on a `POST` or `DELETE` is not followed: the error has the `3xx` status. When the `context.Context` of a call is cancelled or its deadline passes, the client stops retrying and returns the error or response of the last attempt.

The wait between retries grows exponentially and is randomized (jitter), so that concurrent clients don't retry in lockstep. When the response has a `Retry-After` header in seconds, the client waits at least that long. When `Retry-After` asks for more than 30 seconds (a daily limit can ask for hours), the client doesn't retry and returns the error at once.

By default the client retries 5 times before giving up (after 6 to 12 seconds of waiting, unless `Retry-After` asks for longer). Only a `429` or an `IDEMPOTENCY_KEY_IN_USE` can use all 5 retries. Any other failure (a request that didn't reach the server, a `5xx` or a lost response) is retried at most 2 times, so that a call makes at most 3 attempts while the server is having problems. Both kinds of retry count towards the 5. The waits of one call add up to at most 60 seconds: when that limit is reached, the client gives up even if retries are left. When it gives up, it returns the error of the last attempt.

To change the maximum number of retries, call `SetMaxRetries` on the `SeatsioClient`. The maximum can't be more than 5: a higher value counts as 5, so every retry of a write is sent well within the 10 minutes the server keeps its key. A maximum below 2 also lowers the retries after other failures; a higher maximum doesn't raise them.

```go
import (
    "github.com/seatsio/seatsio-go/v13"
)

client := seatsio.NewSeatsioClient(seatsio.EU, <COMPANY ADMIN KEY>, seatsio.ClientSupport.WorkspaceKey(<WORKSPACE PUBLIC KEY>))
err := client.SetMaxRetries(3)
```

Passing in 0 disables automatic retries completely. In that case, the client will never retry a failed request.

### Unknown outcome

If `OutcomeIsUnknown` is `true`, the `POST` or `DELETE` may or may not have been executed. Check whether it was (for example, look the event up) before you call it again: a new call gets a new key, so the server executes it again.

`OutcomeIsUnknown` is `true` when an attempt's response was lost or couldn't be decoded, or was a `5xx`, a redirect or `IDEMPOTENCY_KEY_IN_USE`, and no later attempt got a definite answer from a server that honoured the key. It is `false` when the server decided on the request (for example, a validation error), or when no attempt can have reached the server. A `401`, `403` or `407` on a retry leaves it `true`: an authentication check or a proxy answered before the request reached the write. So does any other `4xx` on a retry that has no `Idempotency-Key-Status` header, or has it set to `ignored`: such an answer doesn't come from a server that checked the key, so it says nothing about the earlier attempt. `GET` requests don't have a `WriteFailure`.
