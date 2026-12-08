---
title: Testing
weight: 6
---

## In your application

`jumbotest.NewHarness` builds a real `*jumbo.Client` wired to a scripted transport and a clock that records sleeps, so your code runs through the real validation, mapping and resilience layers without network or sleeping:

```go
func TestMyCode(t *testing.T) {
	h := jumbotest.NewHarness(t, jumbo.WithRequestInterval(0))

	h.SeedSearch([]map[string]any{jumbotest.ProductCard(jumbotest.CardOptions{SKU: "771364CAN", Title: "Jumbo Halfvolle Melk 2 L", PriceCents: 199})}, 40, 0)
	h.SeedProduct(jumbotest.ProductDetail(jumbotest.CardOptions{SKU: "771364CAN"}))
	h.SeedProduct(nil) // the next product request is not_found
	h.SeedStores([]map[string]any{jumbotest.StoreItem("8041", "Jumbo Utrecht", "0.55")}, -1, 1, 0)
	h.SeedGraphQLError(jumbotest.OperationProduct, "UNAUTHENTICATED")
	h.Transport.On(jumbotest.OperationProduct, jumbotest.Fail(jumbotest.ErrConnection), jumbotest.JSON(200, `{"data":{"product":null}}`))

	// ... exercise your code with h.Client ...

	h.Transport.Requests() // recorded requests (method, url, headers, body)
	h.Clock.Sleeps()       // exact sleep durations, nothing is slept
}
```

- All requests go to one endpoint, so scripted answers are routed by operation name (`jumbotest.OperationProduct` is `SdkProduct`). `FakeTransport` replays scripted replies: `On(operation, ...)` per operation, `Queue(...)` for any operation. Each reply is used once. A request without a reply fails with `ErrNoReply`, which the client reports as a `connection` error, instead of reaching the network. Replies are built with `JSON`, `HTML`, `Data`, `GraphQLError`, `Respond`, `Fail` and `ReplyFunc`.
- Every `Seed...` helper has a matching raw factory: `ProductCard`, `ProductDetail`, `Promotion`, `PromotionRuntime`, `PromotionSummary`, `PromotionDetail`, `StoreItem`, `StoreDetail`, `RecipeSummary` and `RecipeDetail`. Number fields that must keep their literal use `json.Number`.
- `FakeClock` records sleeps instead of sleeping and advances its time (`Advance` simulates a slow request, `SetNow` moves the time).
- Extra options passed to `NewHarness` are applied last, for example `jumbo.WithRequestInterval(0)`.

In your own code, depend on a small interface of the accessors you use, or build the client with `WithTransport` and `WithClock`.

## This package's tests

```bash
scripts/check.sh            # module tidy, format, vet, lint, build, race tests, govulncheck, typos
FULL=1 scripts/check.sh     # plus the 85% coverage floor
go test -fuzz=FuzzParseJSONValue -fuzztime=30s .
```

The suite covers the transport and its resilience rules (exact sleep sequences, request spacing, long `Retry-After` returned not slept, 403 and challenges never retried, the size limit), GraphQL error mapping and redaction, every resource, the DST conversion of opening hours, configuration, input validation, the pinned query documents, the fakes and the golden files. Fuzz targets: `FuzzParseJSONValue`, `FuzzUnescapeLineSeparators`, `FuzzNumberFromAny`, `FuzzHourMinute`, `FuzzAmsterdamArithmetic`, `FuzzFormatCoordinate`, `FuzzNewSearchOptions` and the `Retry-After` parser.

### Fixtures

`testdata/` holds real, anonymous captures of December 2026 (search, product, batch, categories, promotions, stores, recipes and the error bodies), trimmed and pretty printed. They are not edited or re-recorded; the unit tests map them through the real client.

### Golden files

`golden/` contains canonical JSON produced from the fixtures through the real client, with the clock fixed at 2026-12-08T12:00:00Z: `product-page.json`, `product.json`, `products-many.json`, `suggestions.json`, `categories-tree.json`, `category-products.json`, `promotions-current.json`, `promotion.json`, `stores-near.json`, `store.json`, `recipes-search.json` and `recipe.json`. Keys are camelCase in declaration order, 2-space indent, UTF-8 with unescaped slashes and unicode, numbers keep their upstream form, trailing newline. `TestGoldenFiles` asserts that the implementation reproduces them byte for byte. The other ports produce the same files; regenerate with `JUMBO_UPDATE_GOLDEN=1 go test -run Golden .` only for an intended change and review the diff.

### Live tests

Live tests are opt-in and never run by default:

```bash
JUMBO_LIVE_TESTS=1 go test -tags live -run 'TestLive' -count=1 -p 1 -v .
```

They are anonymous and read-only, use the default honest `User-Agent` and request spacing with an extra pause after each test, and make about 15 requests: search and suggestions, a product and a batch, an unknown product, the category tree and a category, the promotion tab and a promotion, stores near Utrecht and one store, recipes search and one recipe. If Jumbo blocks, challenges or resets a request, the run stops and does not retry. The GitHub workflow `Live Tests` runs the same thing manually.
