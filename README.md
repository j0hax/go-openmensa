# go-openmensa

[![Go](https://github.com/j0hax/go-openmensa/actions/workflows/go.yml/badge.svg)](https://github.com/j0hax/go-openmensa/actions/workflows/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/j0hax/go-openmensa/v2.svg)](https://pkg.go.dev/github.com/j0hax/go-openmensa/v2)
[![Go Report Card](https://goreportcard.com/badge/github.com/j0hax/go-openmensa)](https://goreportcard.com/report/github.com/j0hax/go-openmensa)

A Go client for the [OpenMensa](https://openmensa.org) API — the menus of
canteens, cafeterias, and mensas, mostly in Germany.

**This is v2.** It is a ground-up rewrite with a service-based API,
`context.Context` support, typed errors, and lazy pagination. If you are
upgrading from v1, see [Migrating from v1](#migrating-from-v1).

## Install

```console
$ go get github.com/j0hax/go-openmensa/v2
```

Requires Go 1.27 or newer.

## Usage

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	openmensa "github.com/j0hax/go-openmensa/v2"
)

func main() {
	client := openmensa.NewClient()
	ctx := context.Background()

	// Contine in Hannover has ID 7.
	canteen, err := client.Canteens.Get(ctx, 7)
	if err != nil {
		log.Fatal(err)
	}

	menu, err := client.Meals.List(ctx, canteen.ID, time.Now())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s (%s)\n", canteen.Name, canteen.City)
	for _, meal := range menu {
		fmt.Printf("- %s", meal.Name)
		if price, ok := meal.Prices["students"]; ok {
			fmt.Printf(" (%.2f €)", price)
		}
		fmt.Println()
	}
}
```

### Services

A [`Client`](https://pkg.go.dev/github.com/j0hax/go-openmensa/v2#Client)
exposes three services, each taking a `context.Context`:

| Service | Methods |
|---|---|
| `client.Canteens` | `Get`, `List`, `All`, `Iterate`, `Search` |
| `client.Days` | `List`, `Get` |
| `client.Meals` | `List`, `Get`, `Upcoming` |

Pagination is handled for you: `All` fetches every page and returns a
slice, while `Iterate` (and `Meals.Upcoming`) return lazy
[`iter.Seq2`](https://pkg.go.dev/iter#Seq2) iterators that fetch pages on
demand and stop early when you break out of the loop.

```go
// Stream canteens near Hannover without loading them all into memory.
for canteen, err := range client.Canteens.Iterate(ctx, openmensa.Near(52.383, 9.7197, 10)) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(canteen)
}
```

### Errors

Failed requests return a typed `*openmensa.Error` carrying the status code
and any message the API reported. Use `errors.As` to inspect it, or the
`IsNotFound` shorthand for 404s:

```go
if openmensa.IsNotFound(err) {
	// the canteen does not exist
}

var apiErr *openmensa.Error
if errors.As(err, &apiErr) && apiErr.StatusCode == 429 {
	// rate limited — back off and retry
}
```

### Configuration

`NewClient` accepts functional options; the defaults target the public
OpenMensa API:

```go
client := openmensa.NewClient(
	openmensa.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
	openmensa.WithUserAgent("my-app/1.0"),
	// openmensa.WithEndpoint("https://openmensa.org/api/v2"),
)
```

## Command-line interface

The module ships a small CLI for quick lookups and as a smoke test:

```console
$ openmensa canteens hannover     # search canteens by name
$ openmensa days 7                # upcoming opening days
$ openmensa menu 7 2027-01-04     # menu for a specific date (default: today)
$ openmensa version
```

Prebuilt binaries for Linux, macOS, and Windows are attached to every
[release](https://github.com/j0hax/go-openmensa/releases).

## Migrating from v1

v2 breaks compatibility in exchange for a cleaner, context-aware API. The
module path changed to `github.com/j0hax/go-openmensa/v2`, and every call
now takes a `context.Context`.

| v1 | v2 |
|---|---|
| `openmensa.GetCanteen(7)` | `client.Canteens.Get(ctx, 7)` |
| `openmensa.AllCanteens()` | `client.Canteens.All(ctx)` |
| `openmensa.CanteensNear(lat, lng, dist)` | `client.Canteens.All(ctx, openmensa.Near(lat, lng, dist))` |
| `openmensa.GetCanteens(6, 7, 8)` | `client.Canteens.All(ctx, openmensa.WithIDs(6, 7, 8))` |
| `openmensa.SearchCanteens("x")` | `client.Canteens.Search(ctx, "x")` |
| `canteen.Days()` | `client.Days.List(ctx, id)` |
| `canteen.Day(date)` | `client.Days.Get(ctx, id, date)` |
| `canteen.MenuOn(date)` | `client.Meals.List(ctx, id, date)` |
| `canteen.CurrentMenu()` | `client.Meals.List(ctx, id, time.Now())` |
| `canteen.AllMenus()` | `client.Meals.Upcoming(ctx, id)` *(iterator)* |
| `canteen.Meal(date, id)` | `client.Meals.Get(ctx, id, date, mealID)` |
| `openmensa.Endpoint = "…"` | `openmensa.WithEndpoint("…")` option |
| `Canteen.Id` | `Canteen.ID` |
| `Canteen.Coordinates []float64` | `Canteen.Coordinates` → `.Lat` / `.Lng` |
| `Opening` date wrapper | `Date` (embeds `time.Time`) |
| stringly-typed errors | `*openmensa.Error` + `IsNotFound` |

Notable behavioral changes:

- `Canteen.Coordinates` is now a `Coordinates` struct. Canteens without
  coordinates yield the zero value instead of a `nil` slice that panicked
  on indexing.
- `AllMenus` relied on an undocumented endpoint; `Upcoming` is built from
  the documented days/meals endpoints and skips closed days.
- Search matches case-insensitively on the canteen **name** (it was a
  client-side regular expression before; the API has no text search).

## See also

- OpenMensa's official [API documentation](https://docs.openmensa.org/)
- [kiliankoe/openmensa](https://github.com/kiliankoe/openmensa), which I
  only discovered long after starting this project. It appears to be
  unmaintained.
