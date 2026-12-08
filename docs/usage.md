---
title: Usage
weight: 3
---

Prices are integer cents, ids are strings, and optional values are `nil` pointers when upstream sends nothing usable. Every call takes a `context.Context` first, validates its arguments before any request and fails with an `*Error` of reason `invalid_argument`.

## Products

```go
options, err := jumbo.NewSearchOptions("melk", jumbo.Offset(0), jumbo.Limit(25), jumbo.SortBy(jumbo.SortPriceAsc))
if err != nil {
	return err
}

page, err := client.Products().Search(ctx, options)
// page.Products    []ProductSummary, de-duplicated by sku
// page.Count       total number of matches
// page.HasNextPage

products, err := client.Products().Iterate(ctx, options, 3)
if err != nil {
	return err
}

for product, err := range products {
	if err != nil {
		return err
	}
	// a lazy sequence; at most 20 pages
}

product, err := client.Products().Get(ctx, "771364CAN")                          // Product: EAN, categories, ingredients, allergens, nutrition, images, ...
many, err := client.Products().Many(ctx, []string{"771364CAN", "778088ZK"})      // 1 to 50 distinct skus; unknown skus are dropped
suggestions, err := client.Products().Suggest(ctx, "mel")                         // []Suggestion
```

- `NewSearchOptions` validates: the query is trimmed, not blank and at most 200 characters, the offset is 0 or more and the limit is 1 to 100. `limit` is soft upstream: a page can hold a few more products. `OnlyPromotions()` restricts the search to promoted products.
- Sorts: `SortPriceAsc`, `SortPriceDesc`, `SortPricePerUnitAsc`, `SortRankA`, `SortRankB`; `Sorts()` lists them.
- A sku looks like `771364CAN` (digits followed by 2 to 5 capital letters).
- `Get` of an unknown sku fails with `not_found` and the message "Product not found.".
- `Iterate` starts at `options.Offset()`, reads at most `maxPages` pages (0 means 5, the cap is 20), yields every sku once and ends after the last page or an empty page.

## Categories

```go
tree, err := client.Categories().Tree(ctx, 2)                                    // []CategoryNode, depth 1 to 4
page, err := client.Categories().Products(ctx, "1460967906576", 0, 25)           // by category id, never by path
```

The tree carries names and paths but no ids. Take category ids from `Product.Categories` (`ProductCategory` has `ID`, `Name` and `Path`).

## Promotions

```go
periods, err := client.Promotions().Current(ctx)         // []PromotionPeriod of the "actieprijs" tab, with promotion summaries
promotion, err := client.Promotions().Get(ctx, "3022915") // Promotion: dates, tags and the covered skus
```

The tab is a curated selection. Resolve the skus of a promotion with `Products().Many`.

## Stores

```go
page, err := client.Stores().Near(ctx, 52.0919, 5.1229, 0)    // ten per page, nearest first; coordinates are sent as strings
monday, ok := page.Stores[0].OpeningHours.Day("monday")        // DayHours: OpensAtUTC, ClosesAtUTC, OpensAt, ClosesAt
store, err := client.Stores().Get(ctx, "4735")                 // adds phone and facilities
```

Jumbo sends hours as real UTC. `OpensAtUTC` and `ClosesAtUTC` are those values as `HH:MM`; `OpensAt` and `ClosesAt` are the Europe/Amsterdam local times for the next occurrence of that weekday on or after the current date, using the European summer time rule and the injected clock. `Exceptions` lists special days (holidays) as UTC timestamps. A store id is not unique per address: a store and its online fulfilment node can share one.

## Recipes

```go
page, err := client.Recipes().Search(ctx, "pasta", 0, 10)                       // limit 1 to 50
recipe, err := client.Recipes().Get(ctx, "1001408", jumbo.Portions(4))          // ingredients carry a purchasable product (or nil)
```

## Serialising

Every result encodes to JSON with camelCase keys in declaration order. `jumbo.CanonicalJSON(value)` produces the canonical form used by the `golden/` files.
