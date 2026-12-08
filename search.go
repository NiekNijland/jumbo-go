package jumbo

import (
	"strconv"
	"strings"
)

// Sort is the sort order of a product search.
type Sort string

// The sort orders of a product search, each mapped to the upstream enum name.
const (
	// SortPriceAsc is cheapest first (PRICE_ASC).
	SortPriceAsc Sort = "price_asc"
	// SortPriceDesc is most expensive first (PRICE_DESC).
	SortPriceDesc Sort = "price_desc"
	// SortPricePerUnitAsc is the lowest unit price first (PRICE_PER_WEIGHT_MEASURE_ASC).
	SortPricePerUnitAsc Sort = "price_per_unit_asc"
	// SortRankA is Jumbo's relevance ranking A (RANK_A).
	SortRankA Sort = "rank_a"
	// SortRankB is Jumbo's relevance ranking B (RANK_B).
	SortRankB Sort = "rank_b"
)

// Sorts lists every sort order.
func Sorts() []Sort {
	return []Sort{SortPriceAsc, SortPriceDesc, SortPricePerUnitAsc, SortRankA, SortRankB}
}

// upstream returns the Jumbo enum name, and false for an unknown value.
func (s Sort) upstream() (string, bool) {
	switch s {
	case SortPriceAsc:
		return "PRICE_ASC", true
	case SortPriceDesc:
		return "PRICE_DESC", true
	case SortPricePerUnitAsc:
		return "PRICE_PER_WEIGHT_MEASURE_ASC", true
	case SortRankA:
		return "RANK_A", true
	case SortRankB:
		return "RANK_B", true
	default:
		return "", false
	}
}

// SearchOptions are the options of a keyword search. Build them with NewSearchOptions, which validates
// them before any request. The page size is small on purpose (at most 100) and limit is soft upstream: a
// page can hold a few more products.
type SearchOptions struct {
	query          string
	offset         int
	limit          int
	sort           Sort
	onlyPromotions bool
}

// SearchOption changes a product search.
type SearchOption func(*SearchOptions)

// Offset sets the item offset of the page, 0 or more. The default is 0.
func Offset(offset int) SearchOption {
	return func(o *SearchOptions) { o.offset = offset }
}

// Limit sets the page size, 1 to 100. The default is 25.
func Limit(limit int) SearchOption {
	return func(o *SearchOptions) { o.limit = limit }
}

// SortBy sets the sort order. The default is Jumbo's own relevance order.
func SortBy(sort Sort) SearchOption {
	return func(o *SearchOptions) { o.sort = sort }
}

// OnlyPromotions restricts the search to products with a promotion.
func OnlyPromotions() SearchOption {
	return func(o *SearchOptions) { o.onlyPromotions = true }
}

// NewSearchOptions validates a keyword search: the query is trimmed, not blank and at most 200
// characters, the offset is 0 or more and the limit is 1 to 100.
func NewSearchOptions(query string, opts ...SearchOption) (SearchOptions, error) {
	options := SearchOptions{query: query, limit: DefaultLimit}

	for _, opt := range opts {
		opt(&options)
	}

	if err := options.validate(); err != nil {
		return SearchOptions{}, err
	}

	options.query, _ = terms(options.query)

	return options, nil
}

// Query returns the trimmed search terms.
func (o SearchOptions) Query() string { return o.query }

// Offset returns the item offset.
func (o SearchOptions) Offset() int { return o.offset }

// Limit returns the page size.
func (o SearchOptions) Limit() int { return o.limit }

// Sort returns the sort order, empty for the default order.
func (o SearchOptions) Sort() Sort { return o.sort }

// OnlyPromotions reports whether only products with a promotion are searched.
func (o SearchOptions) OnlyPromotions() bool { return o.onlyPromotions }

// WithOffset returns a copy with another offset.
func (o SearchOptions) WithOffset(offset int) SearchOptions {
	o.offset = offset

	return o
}

// String describes the options without anything but the search fields.
func (o SearchOptions) String() string {
	return "jumbo.SearchOptions{query: " + o.query + ", offset: " + strconv.Itoa(o.offset) + ", limit: " + strconv.Itoa(o.limit) +
		", sort: " + string(o.sort) + ", onlyPromotions: " + strconv.FormatBool(o.onlyPromotions) + "}"
}

// GoString is the same as String.
func (o SearchOptions) GoString() string {
	return o.String()
}

// validate checks the options; it also rejects the zero value, which has no query.
func (o SearchOptions) validate() error {
	if _, err := terms(o.query); err != nil {
		return err
	}

	if err := validateOffset(o.offset); err != nil {
		return err
	}

	if err := validateLimit(o.limit, maxLimit); err != nil {
		return err
	}

	if _, known := o.sort.upstream(); o.sort != "" && !known {
		return invalidArgument("The sort must be one of " + strings.Join(sortNames(), ", ") + ".")
	}

	return nil
}

func sortNames() []string {
	sorts := Sorts()
	names := make([]string, 0, len(sorts))

	for _, sort := range sorts {
		names = append(names, string(sort))
	}

	return names
}

// input builds the input variable of the search document, keys in the shared order.
func (o SearchOptions) input() object {
	query, _ := terms(o.query)
	input := object{
		{"searchType", "keyword"},
		{keySearchTerms, query},
		{keyOffSet, o.offset},
		{keyLimit, o.limit},
	}

	if upstream, known := o.sort.upstream(); known {
		input = append(input, member{"sort", upstream})
	}

	if o.onlyPromotions {
		input = append(input, member{"filters", object{{"key", "Aanbiedingen"}, {"values", []string{"Aanbiedingen"}}}})
	}

	return input
}
