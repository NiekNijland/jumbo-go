# Jumbo Go

[![CI](https://github.com/NiekNijland/jumbo-go/actions/workflows/ci.yml/badge.svg)](https://github.com/NiekNijland/jumbo-go/actions/workflows/ci.yml)

> **For personal use only.** Jumbo's terms of use restrict automated access to its website and apps. This package is an unofficial hobby client for personal, low-volume use. It reads anonymously, never logs in, never touches the mobile app API and never works around bot protection: a block is reported and stops you. It is not for commercial use, bulk collection or republishing data. You are responsible for how you use it and for following Jumbo's terms. It is not affiliated with, endorsed by or sponsored by Jumbo Supermarkten.

Unofficial, anonymous, read-only Go client for the GraphQL endpoint behind `jumbo.com`: product search and details, the category tree, the curated promotion tab, stores with opening hours and recipes. Standard library only, with an injectable transport and clock.

The endpoint is public but undocumented and can change or disappear without notice. It is the Go member of a family of packages (PHP, Go and Rust) that share one behaviour: field names, error reasons, validation bounds and the `golden/` files are identical, idioms differ.

## Installation

```bash
go get github.com/NiekNijland/jumbo-go
```

The module needs Go 1.24 or newer and has no dependencies outside the standard library.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	jumbo "github.com/NiekNijland/jumbo-go"
)

func main() {
	client, err := jumbo.New()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	options, err := jumbo.NewSearchOptions("melk", jumbo.Limit(5))
	if err != nil {
		log.Fatal(err)
	}

	page, err := client.Products().Search(ctx, options)
	if err != nil {
		log.Fatal(err)
	}

	for _, product := range page.Products {
		price := product.PriceCents
		if product.PromoPriceCents != nil {
			price = product.PromoPriceCents
		}

		if price != nil {
			fmt.Printf("%s: %.2f EUR\n", product.Title, float64(*price)/100)
		}
	}

	product, err := client.Products().Get(ctx, "771364CAN") // ingredients, allergens, nutrition
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(product.Title)

	stores, err := client.Stores().Near(ctx, 52.0919, 5.1229, 0) // nearest stores, hours in Europe/Amsterdam time
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(stores.Stores[0].Name)

	recipe, err := client.Recipes().Get(ctx, "1001408", jumbo.Portions(4)) // rescaled to four persons
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(recipe.Title)
}
```

## What it can do

| Accessor | Methods |
|---|---|
| `Products()` | `Search(ctx, SearchOptions)`, `Iterate(ctx, SearchOptions, maxPages)`, `Get(ctx, sku)`, `Many(ctx, skus)` (1 to 50), `Suggest(ctx, terms)` |
| `Categories()` | `Tree(ctx, depth)`, `Products(ctx, categoryID, offset, limit)` |
| `Promotions()` | `Current(ctx)` (the curated "actieprijs" tab), `Get(ctx, id)` |
| `Stores()` | `Near(ctx, latitude, longitude, page)` (ten per page), `Get(ctx, storeID)` |
| `Recipes()` | `Search(ctx, query, offset, limit)`, `Get(ctx, id, ...RecipeOption)` |

Results are typed values that encode to JSON with camelCase keys in declaration order. Prices are integer cents, ids are strings. Numbers that Jumbo writes as decimals keep their upstream form in a `Number`.

## Limits you should know

- Anonymous only: there is no basket, no shopping list, no checkout, no order history, no personal prices and no login. The mobile app API is never used.
- The promotion tab is a curated selection, not the complete promo catalogue. Use `Search` with `OnlyPromotions()` to find promoted products.
- `limit` is soft upstream (a page can hold a few more products) and capped at 100 by this client. Pages are small on purpose.
- Opening hours come as real UTC from Jumbo. The client adds Europe/Amsterdam local times next to them.
- Jumbo's edge may reject non-Dutch networks and generic user agents; the client sends an honest, descriptive one without a URL (the edge resets user agents that contain a URL).

See [Data sources](docs/data-sources.md).

## Safety notes

- Everything is anonymous and read-only: one POST endpoint, `/api/graphql`, with fixed query documents. No cookie, no login, no write, no arbitrary URL fetch.
- A 403 or a challenge fails with `access_denied` and is never retried. Requests are spaced (default 300 ms) and use an honest `User-Agent` and Apollo client name that identify this package. Browser-like user agents and the client names of Jumbo's own apps are refused by `New`.
- Upstream error messages and stack traces are never surfaced; only a well-formed GraphQL error code is.
- Run the live tests only deliberately: they make about 15 real requests, spaced out.

## Errors

Every failure is an `*jumbo.Error` with a `Reason`, a safe `Message`, an optional HTTP `Status` and an optional `RetryAfter`:

```go
product, err := client.Products().Get(ctx, "0000000XX")

switch {
case errors.Is(err, jumbo.ErrNotFound):
	fmt.Println("No such product")
case errors.Is(err, jumbo.ErrRateLimited):
	var apiErr *jumbo.Error
	if errors.As(err, &apiErr) && apiErr.HasRetryAfter {
		fmt.Println("Retry in", apiErr.RetryAfter)
	}
case err != nil:
	reason, _ := jumbo.ReasonOf(err)
	fmt.Println(reason, err)
default:
	fmt.Println(product.Title)
}
```

## Testing your code

The `jumbotest` package wires a real client to a scripted transport and a clock that records sleeps:

```go
h := jumbotest.NewHarness(t)
h.SeedSearch([]map[string]any{jumbotest.ProductCard(jumbotest.CardOptions{SKU: "771364CAN", Title: "Jumbo Halfvolle Melk 2 L", PriceCents: 199})}, -1, 0)

options, _ := jumbo.NewSearchOptions("melk")
page, err := h.Client.Products().Search(ctx, options)
```

See [Testing](docs/testing.md).

## Documentation

- **[Introduction](docs/introduction.md)**: scope, the user agent and the deviations from the shared specification
- **[Installation and setup](docs/installation-and-setup.md)**: options, the HTTP transport, the clock
- **[Usage](docs/usage.md)**: every accessor, data types, serialising
- **[Data sources](docs/data-sources.md)**: the one endpoint, the eleven documents, data notes
- **[Resilience](docs/resilience.md)**: spacing, retries, `Retry-After`, blocks, errors
- **[Testing](docs/testing.md)**: the `jumbotest` fakes, golden files, live tests
- **[Changelog](docs/changelog.md)**

## Quality

`scripts/check.sh` runs the formatting, vet, lint, build, race tests, vulnerability and typo gates; `FULL=1` adds the 85% coverage floor. Fuzz targets cover the JSON decoder, number and time parsing and the `Retry-After` parser. Live tests are opt-in behind the `live` build tag.

## License

MIT, see [LICENSE.md](LICENSE.md).
