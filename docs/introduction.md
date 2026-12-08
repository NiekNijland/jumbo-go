---
title: Introduction
weight: 1
---

> **For personal use only.** Jumbo's terms of use restrict automated access to its website and apps. This is an unofficial hobby client for personal, low-volume use. It is anonymous, never logs in, never touches the mobile app API and never works around bot protection. It is not affiliated with Jumbo Supermarkten. You are responsible for following Jumbo's terms.

Unofficial, anonymous, read-only Go client for the GraphQL endpoint behind `jumbo.com`.

- Searches products (keyword, optional sort and promotion filter), reads product detail (ingredients, allergens, nutrition table, images, manufacturer, quantity limits), batches up to 50 products by sku and suggests search keywords.
- Reads the category tree and the products of a category, the curated promotion tab and promotion detail, stores with opening hours (nearby search and one store) and recipes (search and detail, with ingredients mapped to purchasable products).
- Stays anonymous and read-only: no login, no basket, no list, no checkout, no personal prices, no writes. One POST endpoint with fixed query documents.
- Retries reads in a bounded way, spaces requests, and reports a block or bot challenge instead of working around it ([Resilience](resilience.md)).
- Pluggable HTTP transport and clock, so tests never need the network ([Testing](testing.md)).

```go
client, err := jumbo.New()
if err != nil {
	return err
}

product, err := client.Products().Get(ctx, "771364CAN")
if err != nil {
	return err
}

fmt.Println(product.Title)
```

This is the Go member of a family of packages that share one behaviour (the Jumbo spec): `jumbo-php`, `jumbo-go` and `jumbo-rust`. Field names, error reasons, validation bounds and the `golden/` files are identical; idioms differ.

## User-Agent

Jumbo's edge resets connections whose `User-Agent` is a default or generic one (such as `curl/` or `Go-http-client/`), and also ones that contain a URL (for example `my-app/1.0 (+https://example.com)`). The default is `jumbo-go/0.1.0 (read-only)`, which is honest and descriptive and is answered normally. If you set your own `UserAgent`, keep it short, say what your application is and avoid a URL.

## Idioms and deviations from the shared specification

| Specification | Go |
|---|---|
| `Transport` and clock | `Transport` (`Do(ctx, Request) (Response, error)`) and `Clock` (`Sleep`, `Now`). `Request` and `Response` are plain values with value receivers, so printing a copy never shows more than a pointer would |
| Per request timeouts | Not part of the request. `WithTimeout` and `WithConnectTimeout` configure the default `HTTPTransport`; a custom transport applies its own |
| Error `reason` string | `*Error` with `Reason` (a string type with 11 constants) and sentinels such as `ErrNotFound` for `errors.Is`; `ReasonOf` reads the reason of any error |
| `retryAfter` seconds | `Error.RetryAfter` is a `time.Duration` and `Error.HasRetryAfter` says whether the header was usable |
| Error cause | `Error.Cause` only ever holds a context error (cancellation or deadline), so `errors.Is(err, context.Canceled)` works. Transport errors are never chained: they can carry URLs |
| `reason` `transport` | The constant and `ErrTransport` exist for parity; this package never raises it |
| Fake transport without a reply | `jumbotest.ErrNoReply` is returned by the transport, which the client reports as a `connection` error (PHP throws a `LogicException`) |
| `iterate(options, maxPages = 5)` | `Iterate(ctx, options, maxPages)` returns `(iter.Seq2[ProductSummary, error], error)`. `maxPages` 0 means `DefaultIteratePages` (5); negative values and values above `MaxIteratePages` (20) are `invalid_argument` with "The maxPages must be between 1 and 20." A failure is yielded as the last element. Options and `maxPages` are validated when `Iterate` is called |
| `new SearchOptions(...)` | `NewSearchOptions(query, ...SearchOption)` with `Offset`, `Limit`, `SortBy` and `OnlyPromotions`. A `Sort` value that is not one of the five is `invalid_argument` with "The sort must be one of price_asc, price_desc, price_per_unit_asc, rank_a, rank_b." (an enum cannot be invalid in PHP) |
| Optional positional parameters | Explicit in Go: `Tree(ctx, depth)`, `Categories.Products(ctx, id, offset, limit)`, `Stores.Near(ctx, lat, lon, page)`, `Recipes.Search(ctx, query, offset, limit)`. The PHP defaults are the constants `DefaultTreeDepth` (2), `DefaultLimit` (25) and `DefaultRecipeLimit` (10). `Recipes.Get(ctx, id, ...RecipeOption)` takes `Portions(n)` |
| Amsterdam calendar date | Computed with the EU daylight saving rule (UTC+2 from 01:00 UTC on the last Sunday of March until 01:00 UTC on the last Sunday of October) so no time zone database is needed. It matches the `Europe/Amsterdam` zone for all years |
| Config names in snake_case | `Config` fields and `With...` options: `UserAgent`, `ClientName`, `ClientVersion`, `Timeout`, `ConnectTimeout`, `ReadAttempts`, `RequestInterval`, `BaseURL`. Durations are `time.Duration` |
| Upstream decimals | `*Number` (net content, coordinates, distance, quantity limits, calories, rating) keeps the literal: `1000.0` stays `1000.0` |
| Request header order | `Request.Headers` is ordered (Content-Type, Accept, User-Agent, apollographql-client-name, apollographql-client-version), but `net/http` writes headers in its own order on the wire |
| Prices | Integer cents (`PriceCents`) |

## Not supported on purpose

Login of any kind, basket, lists, checkout, orders, personal offers, the mobile app API, introspection, and any endpoint that is not listed in [Usage](usage.md).
