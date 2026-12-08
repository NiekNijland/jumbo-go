package jumbo

import (
	"context"
	"iter"
)

// Products reads product search, detail, batch lookups and suggestions. It is meant for small, occasional
// lookups: pages are small, Iterate is capped and there is no bulk-crawl helper.
type Products struct {
	http *exchanger
}

// Search runs a keyword search. Limit is soft upstream: a page can hold more products than asked for.
func (p Products) Search(ctx context.Context, options SearchOptions) (ProductPage, error) {
	if err := options.validate(); err != nil {
		return ProductPage{}, err
	}

	data, err := p.http.query(ctx, documentSearchProducts, object{{keyInput, options.input()}})
	if err != nil {
		return ProductPage{}, err
	}

	search, err := asObject(data.Get("searchProducts"))
	if err != nil {
		return ProductPage{}, err
	}

	return parsePage(search, options.offset, options.limit)
}

// Get returns the detail of one product by sku; an unknown sku is ReasonNotFound.
func (p Products) Get(ctx context.Context, sku string) (Product, error) {
	if err := validateSKU(sku); err != nil {
		return Product{}, err
	}

	data, err := p.http.query(ctx, documentProduct, object{{"sku", sku}})
	if err != nil {
		return Product{}, err
	}

	value, err := presentValue(data, "product", "Product not found.")
	if err != nil {
		return Product{}, err
	}

	product, err := asObject(value)
	if err != nil {
		return Product{}, err
	}

	return parseProduct(product)
}

// Many returns the list-level data of 1 to 50 distinct skus in the order of the response. Jumbo drops
// unknown skus silently, so the result can be shorter than the input.
func (p Products) Many(ctx context.Context, skus []string) ([]ProductSummary, error) {
	if err := validateSKUs(skus); err != nil {
		return nil, err
	}

	data, err := p.http.query(ctx, documentProducts, object{{"skus", skus}})
	if err != nil {
		return nil, err
	}

	items, err := asObjects(data.Get("products"))
	if err != nil {
		return nil, err
	}

	products := make([]ProductSummary, 0, len(items))

	for _, item := range items {
		summary, err := parseSummary(item)
		if err != nil {
			return nil, err
		}

		products = append(products, summary)
	}

	return products, nil
}

// Suggest returns search suggestions for a (partial) term.
func (p Products) Suggest(ctx context.Context, query string) ([]Suggestion, error) {
	trimmed, err := terms(query)
	if err != nil {
		return nil, err
	}

	data, err := p.http.query(ctx, documentSearchSuggestions, object{{keyInput, object{{keySearchTerms, trimmed}}}})
	if err != nil {
		return nil, err
	}

	suggestions, err := asObject(data.Get("searchSuggestions"))
	if err != nil {
		return nil, err
	}

	items, err := optionalObjects(suggestions.Get("keywords"))
	if err != nil {
		return nil, err
	}

	result := make([]Suggestion, 0, len(items))

	for _, item := range items {
		suggestion, err := parseSuggestion(item)
		if err != nil {
			return nil, err
		}

		result = append(result, suggestion)
	}

	return result, nil
}

// Iterate lazily walks the search pages starting at options.Offset. It reads at most maxPages pages (0 means
// DefaultIteratePages, values below 0 or above MaxIteratePages are invalid), yields every sku once, which
// removes sponsored repeats, and stops after the last page or the first empty page. The next page starts at
// the page offset plus the number of products returned, because the page size is soft. Both the options and
// maxPages are validated when Iterate is called, not on the first iteration. An error ends the sequence and
// is yielded as its last element.
func (p Products) Iterate(ctx context.Context, options SearchOptions, maxPages int) (iter.Seq2[ProductSummary, error], error) {
	if maxPages == 0 {
		maxPages = DefaultIteratePages
	}

	if err := validateRange(maxPages, 1, MaxIteratePages, "The maxPages"); err != nil {
		return nil, err
	}

	if err := options.validate(); err != nil {
		return nil, err
	}

	return func(yield func(ProductSummary, error) bool) {
		seen := map[string]struct{}{}

		for range maxPages {
			page, err := p.Search(ctx, options)
			if err != nil {
				yield(ProductSummary{}, err)

				return
			}

			if !yieldFresh(page.Products, seen, yield) || len(page.Products) == 0 || !page.HasNextPage {
				return
			}

			options = options.WithOffset(page.Offset + len(page.Products))
		}
	}, nil
}

// yieldFresh yields the products that were not seen before and reports whether the consumer wants more.
func yieldFresh(products []ProductSummary, seen map[string]struct{}, yield func(ProductSummary, error) bool) bool {
	for index := range products {
		if _, duplicate := seen[products[index].SKU]; duplicate {
			continue
		}

		seen[products[index].SKU] = struct{}{}

		if !yield(products[index], nil) {
			return false
		}
	}

	return true
}
