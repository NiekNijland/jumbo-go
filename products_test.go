package jumbo_test

import (
	"context"
	"strconv"
	"testing"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

func searchOptions(t *testing.T, query string, opts ...jumbo.SearchOption) jumbo.SearchOptions {
	t.Helper()

	options, err := jumbo.NewSearchOptions(query, opts...)
	mustNoError(t, err)

	return options
}

func skusOf(products []jumbo.ProductSummary) []string {
	skus := make([]string, 0, len(products))

	for index := range products {
		skus = append(skus, products[index].SKU)
	}

	return skus
}

func TestSearchSendsTheDocumentedVariablesAndMapsThePage(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationSearchProducts, "search-keyword.json")

	page, err := h.Client.Products().Search(context.Background(), searchOptions(t, " melk ", jumbo.Offset(0), jumbo.Limit(4)))
	mustNoError(t, err)

	request := h.Transport.Requests()[0]
	equal(t, jumbotest.Operation(request), "SdkSearchProducts")
	equal(t, jumbotest.Payload(request)["query"].(string), jumbo.Documents()["SdkSearchProducts"])
	contains(t, string(request.Body), `"variables":{"input":{"searchType":"keyword","searchTerms":"melk","offSet":0,"limit":4}}`)

	equal(t, page.Count, 321)
	equal(t, page.Offset, 0)
	equal(t, page.Limit, 4)
	equal(t, len(page.Products), 4)
	equal(t, page.HasNextPage, true)

	first := page.Products[0]
	equal(t, first.SKU, "293407STK")
	equal(t, first.Title, "Campina Langlekker Halfvolle Melk 1 L")
	equal(t, deref(t, first.Subtitle), "1 liter")
	equal(t, deref(t, first.Brand), "Campina")
	equal(t, deref(t, first.URL), "https://www.jumbo.com/producten/campina-langlekker-halfvolle-melk-1-l-293407STK")
	contains(t, deref(t, first.ImageURL), "https://www.jumbo.com/dam-images/fit-in/360x360/Products/")
	equal(t, deref(t, first.PriceCents), 179)
	equal(t, first.PromoPriceCents == nil, true)
	equal(t, deref(t, first.UnitPrice).PriceCents, 179)
	equal(t, deref(t, deref(t, first.UnitPrice).Unit), "l")
	equal(t, deref(t, deref(t, first.UnitPrice).Quantity), "1")
	equal(t, deref(t, first.Available), true)
	equal(t, first.AvailabilityReason == nil, true)
	equal(t, len(first.Promotions), 0)
	equal(t, first.Promotions != nil, true)
	equal(t, deref(t, first.WeightMeasure), "ml")
	equal(t, string(deref(t, first.NetContent)), "1000.0")
}

func TestThePromoFixtureCarriesPromoPricesAndPromotions(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationSearchProducts, "search-promo.json")

	page, err := h.Client.Products().Search(context.Background(), searchOptions(t, "melk", jumbo.Limit(3), jumbo.OnlyPromotions()))
	mustNoError(t, err)

	product := page.Products[0]
	equal(t, deref(t, product.PriceCents), 1116)
	equal(t, deref(t, product.PromoPriceCents), 1004)
	equal(t, product.Promotions[0].ID, "3024022")
	equalSlice(t, product.Promotions[0].Tags, []string{"10% korting", "Alleen online"})
	equal(t, deref(t, product.Promotions[0].StartsAt), "2026-12-02T00:01:00+01:00")
	equal(t, deref(t, product.Promotions[0].EndsAt), "2026-12-27T23:59:59+01:00")
	equal(t, page.Count, 57)
}

func TestAnEmptyResultIsAnEmptyPage(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationSearchProducts, "search-empty.json")

	page, err := h.Client.Products().Search(context.Background(), searchOptions(t, "qzxwvkjh", jumbo.Limit(3)))
	mustNoError(t, err)

	equal(t, len(page.Products), 0)
	equal(t, page.Products != nil, true)
	equal(t, page.Count, 0)
	equal(t, page.HasNextPage, false)
}

func TestThePageIsDeduplicatedBySKUAndMayExceedTheLimit(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedSearch([]map[string]any{
		jumbotest.ProductCard(jumbotest.CardOptions{SKU: "1AB", Title: "First"}),
		jumbotest.ProductCard(jumbotest.CardOptions{SKU: "2AB"}),
		jumbotest.ProductCard(jumbotest.CardOptions{SKU: "1AB", Title: "Duplicate"}),
		jumbotest.ProductCard(jumbotest.CardOptions{SKU: "3AB"}),
	}, 10, 20)

	page, err := h.Client.Products().Search(context.Background(), searchOptions(t, "x", jumbo.Offset(20), jumbo.Limit(2)))
	mustNoError(t, err)

	equalSlice(t, skusOf(page.Products), []string{"1AB", "2AB", "3AB"})
	equal(t, page.Products[0].Title, "First")
	equal(t, page.Offset, 20)
	equal(t, page.Limit, 2)
}

func TestTheOffsetFallsBackToTheRequestedOneWhenStartIsMissing(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.Transport.On(jumbotest.OperationSearchProducts, jumbotest.Data("searchProducts", map[string]any{"count": 3, "products": []any{jumbotest.ProductCard(jumbotest.CardOptions{SKU: "1AB"})}}))

	page, err := h.Client.Products().Search(context.Background(), searchOptions(t, "x", jumbo.Offset(7)))
	mustNoError(t, err)

	equal(t, page.Offset, 7)
}

func TestHasNextPageFollowsOffsetPlusReturnedAgainstCount(t *testing.T) {
	t.Parallel()

	cases := []struct {
		offset, limit, returned, count int
		want                           bool
	}{
		{0, 25, 25, 26, true},
		{0, 25, 25, 25, false},
		{50, 25, 10, 60, false},
		{50, 25, 10, 61, true},
	}

	for _, tc := range cases {
		cards := make([]map[string]any, 0, tc.returned)

		for i := 1; i <= tc.returned; i++ {
			cards = append(cards, jumbotest.ProductCard(jumbotest.CardOptions{SKU: strconv.Itoa(i) + "AB"}))
		}

		h := newHarness(t).SeedSearch(cards, tc.count, tc.offset)

		page, err := h.Client.Products().Search(context.Background(), searchOptions(t, "x", jumbo.Offset(tc.offset), jumbo.Limit(tc.limit)))
		mustNoError(t, err)

		equal(t, page.HasNextPage, tc.want)
	}
}

func TestSearchValidationHappensBeforeAnyRequest(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	_, err := jumbo.NewSearchOptions("")
	requireReason(t, err, jumbo.ReasonInvalidArgument)

	var zero jumbo.SearchOptions

	_, err = h.Client.Products().Search(context.Background(), zero)
	requireReason(t, err, jumbo.ReasonInvalidArgument)
	equal(t, len(h.Transport.Requests()), 0)
}

func TestGetMapsTheFullDetail(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationProduct, "product-milk.json")

	product, err := h.Client.Products().Get(context.Background(), "771364CAN")
	mustNoError(t, err)

	request := h.Transport.Requests()[0]
	equal(t, jumbotest.Operation(request), "SdkProduct")
	contains(t, string(request.Body), `"variables":{"sku":"771364CAN"}`)

	equal(t, product.SKU, "771364CAN")
	equal(t, deref(t, product.EAN), "8717228611803")
	equal(t, deref(t, product.RootCategory), "Zuivel, boter en eieren")
	equal(t, len(product.Categories), 3)
	equal(t, product.Categories[2].ID, "1460967906576")
	equal(t, product.Categories[2].Name, "Halfvolle melk")
	equal(t, deref(t, product.Categories[2].Path), "/producten/zuivel,-boter-en-eieren/verse-melk/halfvolle-melk/")
	equalSlice(t, product.Ingredients, []string{"Halfvolle MELK"})
	equalSlice(t, product.Allergens.Contains, []string{"melk", "lactose"})
	equal(t, len(product.Allergens.MayContain), 0)
	contains(t, deref(t, product.Storage), "Gekoeld bewaren")

	nutrition := deref(t, product.Nutrition)
	equalSlice(t, []string{deref(t, nutrition.Columns[0]), deref(t, nutrition.Columns[1]), deref(t, nutrition.Columns[2])}, []string{"Voedingswaarden", "Per 100 g", "Per 250 ml"})
	equal(t, deref(t, nutrition.Rows[0][1]), "200.0 kJ")
	equal(t, deref(t, nutrition.Rows[1][0]), "")
	equal(t, deref(t, nutrition.Rows[1][2]), "119.0 kCal")
	equal(t, len(nutrition.Rows), 9)

	equal(t, product.NutriScore == nil, true)
	equal(t, len(product.Images), 2)
	equal(t, deref(t, product.Images[0].Type), "IDShot")
	contains(t, product.Images[0].URL, "720x720")
	equal(t, deref(t, deref(t, product.Manufacturer).Phone), "0800-0220161")
	equal(t, deref(t, deref(t, product.Manufacturer).Website), "Jumbo.com")

	quantity := deref(t, product.Quantity)
	equal(t, string(deref(t, quantity.Min)), "1.0")
	equal(t, string(deref(t, quantity.Max)), "99.0")
	equal(t, string(deref(t, quantity.Step)), "1.0")
	equal(t, string(deref(t, quantity.Default)), "1.0")
	equal(t, deref(t, product.PriceCents), 199)
}

func TestAProductWithoutNutritionOrIngredientsMapsToNullsAndEmptyLists(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationProduct, "product-no-nutrition.json")

	product, err := h.Client.Products().Get(context.Background(), "778088ZK")
	mustNoError(t, err)

	equal(t, product.Nutrition == nil, true)
	equal(t, len(product.Ingredients), 0)
	equal(t, product.Ingredients != nil, true)
	equal(t, product.Storage == nil, true)
	equal(t, len(product.Allergens.Contains), 0)
	equal(t, product.Allergens.Contains != nil, true)
	equal(t, product.Promotions[0].Tags[0], "2+1 gratis")
	equal(t, deref(t, product.PriceCents), 749)
	equal(t, deref(t, product.UnitPrice).PriceCents, 62)
	equal(t, deref(t, deref(t, product.UnitPrice).Unit), "pieces")
}

func TestAnUntypedNutritionTableKeepsNullsEmptyCellsAndRaggedRows(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationProduct, "product-promo.json")

	product, err := h.Client.Products().Get(context.Background(), "74004DSL")
	mustNoError(t, err)

	nutrition := deref(t, product.Nutrition)
	equal(t, deref(t, nutrition.Columns[0]), "Voedingswaarden")
	equal(t, nutrition.Columns[1] == nil, true)
	equal(t, deref(t, nutrition.Columns[2]), "Per 100 ml")
	equal(t, len(nutrition.Columns), 6)
	equal(t, deref(t, nutrition.Rows[0][1]), "")
	equal(t, deref(t, nutrition.Rows[0][5]), "5.0%")
	equal(t, deref(t, product.PromoPriceCents), 1004)
	equalSlice(t, product.Allergens.Contains, []string{"melk"})
}

func TestAnUnknownSKUIsNotFound(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationProduct, "error-product-null.json")

	_, err := h.Client.Products().Get(context.Background(), "0000000XX")
	apiErr := expectReason(t, err, jumbo.ReasonNotFound)

	equal(t, apiErr.Message, "Product not found.")
	equal(t, apiErr.Status, 0)
}

func TestAResponseWithoutTheProductFieldIsInvalid(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.Transport.On(jumbotest.OperationProduct, jumbotest.JSON(200, `{"data":{"other":1}}`))

	_, err := h.Client.Products().Get(context.Background(), "771364CAN")

	requireReason(t, err, jumbo.ReasonInvalidResponse)
}

func TestManyReturnsTheResponseOrderAndDropsUnknownSKUs(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationProducts, "products-batch.json")

	products, err := h.Client.Products().Many(context.Background(), []string{"778088ZK", "0000000XX", "429024KGR", "771364CAN"})
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"skus":["778088ZK","0000000XX","429024KGR","771364CAN"]}`)
	equalSlice(t, skusOf(products), []string{"778088ZK", "429024KGR", "771364CAN"})
	equal(t, products[1].Promotions[0].ID, "wa49_rollade")
	equalSlice(t, products[1].Promotions[0].Tags, []string{"7,99 per 900 gram"})
}

func TestManyRejectsAMalformedList(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.Transport.On(jumbotest.OperationProducts, jumbotest.JSON(200, `{"data":{"products":"x"}}`))

	_, err := h.Client.Products().Many(context.Background(), []string{"771364CAN"})

	requireReason(t, err, jumbo.ReasonInvalidResponse)
}

func TestSuggestMapsKeywords(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationSearchSuggestions, "suggestions.json")

	suggestions, err := h.Client.Products().Suggest(context.Background(), " mel ")
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"input":{"searchTerms":"mel"}}`)
	equal(t, len(suggestions), 5)
	equal(t, suggestions[1].Query, "halfvolle melk")
	equal(t, deref(t, suggestions[1].DisplayText), "halfvolle melk")
}

func TestSuggestValidatesAndToleratesNoKeywords(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	_, err := h.Client.Products().Suggest(context.Background(), "  ")
	requireReason(t, err, jumbo.ReasonInvalidArgument)
	equal(t, len(h.Transport.Requests()), 0)

	h.Transport.On(jumbotest.OperationSearchSuggestions, jumbotest.Data("searchSuggestions", map[string]any{"keywords": nil}))

	suggestions, err := h.Client.Products().Suggest(context.Background(), "mel")
	mustNoError(t, err)
	equal(t, len(suggestions), 0)
	equal(t, suggestions != nil, true)
}

func TestMalformedProductsAreInvalidResponses(t *testing.T) {
	t.Parallel()

	cases := []map[string]any{
		{"sku": 5, "title": "x"},
		{"sku": "1AB"},
		{"sku": "1AB", "title": "x", "price": "free"},
		{"sku": "1AB", "title": "x", "promotions": "none"},
		{"sku": "1AB", "title": "x", "promotions": []any{map[string]any{"tags": []any{}}}},
		{"sku": "1AB", "title": "x", "availability": "yes"},
	}

	for _, card := range cases {
		h := newHarness(t).SeedSearch([]map[string]any{card}, -1, 0)

		_, err := h.Client.Products().Search(context.Background(), searchOptions(t, "x"))

		requireReason(t, err, jumbo.ReasonInvalidResponse)
	}
}

func TestAMissingCountIsInvalid(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.Transport.On(jumbotest.OperationSearchProducts, jumbotest.Data("searchProducts", map[string]any{"products": []any{}}))

	_, err := h.Client.Products().Search(context.Background(), searchOptions(t, "x"))

	requireReason(t, err, jumbo.ReasonInvalidResponse)
}

func pageReply(count, start int, skus ...string) jumbotest.Reply {
	cards := make([]any, 0, len(skus))

	for _, sku := range skus {
		cards = append(cards, jumbotest.ProductCard(jumbotest.CardOptions{SKU: sku}))
	}

	return jumbotest.Data("searchProducts", map[string]any{"count": count, "start": start, "products": cards})
}

func collect(t *testing.T, sequence func(yield func(jumbo.ProductSummary, error) bool)) []string {
	t.Helper()

	var skus []string

	for product, err := range sequence {
		mustNoError(t, err)

		skus = append(skus, product.SKU)
	}

	return skus
}

func TestIterateWalksPagesByReturnedCountAndDeduplicates(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.Transport.On(jumbotest.OperationSearchProducts, pageReply(5, 0, "1AB", "2AB"), pageReply(5, 2, "2AB", "3AB", "4AB"))

	sequence, err := h.Client.Products().Iterate(context.Background(), searchOptions(t, "x", jumbo.Limit(2)), 0)
	mustNoError(t, err)

	equalSlice(t, collect(t, sequence), []string{"1AB", "2AB", "3AB", "4AB"})

	offsets := make([]float64, 0, 2)

	for _, request := range h.Transport.Requests() {
		input, _ := jumbotest.Variables(request)["input"].(map[string]any)
		offsets = append(offsets, input["offSet"].(float64))
	}

	equalSlice(t, offsets, []float64{0, 2})
}

func TestIterateStopsAtMaxPagesOnAnEmptyPageAndIsLazy(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.Transport.Queue(pageReply(100, 0, "1AB"), pageReply(100, 1, "2AB"), pageReply(100, 2, "3AB"))

	sequence, err := h.Client.Products().Iterate(context.Background(), searchOptions(t, "x", jumbo.Limit(1)), 2)
	mustNoError(t, err)
	equal(t, len(h.Transport.Requests()), 0)

	equalSlice(t, collect(t, sequence), []string{"1AB", "2AB"})
	equal(t, len(h.Transport.Requests()), 2)

	empty := newHarness(t).SeedSearch(nil, 10, 0)

	sequence, err = empty.Client.Products().Iterate(context.Background(), searchOptions(t, "x"), 0)
	mustNoError(t, err)

	equal(t, len(collect(t, sequence)), 0)
	equal(t, len(empty.Transport.Requests()), 1)
}

func TestIterateStopsWhenTheConsumerBreaks(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.Transport.Queue(pageReply(100, 0, "1AB", "2AB"), pageReply(100, 2, "3AB"))

	sequence, err := h.Client.Products().Iterate(context.Background(), searchOptions(t, "x", jumbo.Limit(2)), 0)
	mustNoError(t, err)

	for product, err := range sequence {
		mustNoError(t, err)
		equal(t, product.SKU, "1AB")

		break
	}

	equal(t, len(h.Transport.Requests()), 1)
}

func TestIterateYieldsAnErrorAsTheLastElement(t *testing.T) {
	t.Parallel()

	h := newHarness(t, jumbo.WithReadAttempts(1))
	h.Transport.Queue(pageReply(100, 0, "1AB"), jumbotest.JSON(403, "denied"))

	sequence, err := h.Client.Products().Iterate(context.Background(), searchOptions(t, "x", jumbo.Limit(1)), 0)
	mustNoError(t, err)

	var seen []string

	var failure error

	for product, err := range sequence {
		if err != nil {
			failure = err

			continue
		}

		seen = append(seen, product.SKU)
	}

	equalSlice(t, seen, []string{"1AB"})
	requireReason(t, failure, jumbo.ReasonAccessDenied)
}

func TestIterateHasAHardCapAndValidatesEagerly(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	products := h.Client.Products()

	_, err := products.Iterate(context.Background(), searchOptions(t, "x"), -1)
	requireReason(t, err, jumbo.ReasonInvalidArgument)

	_, err = products.Iterate(context.Background(), searchOptions(t, "x"), 21)
	equal(t, expectReason(t, err, jumbo.ReasonInvalidArgument).Message, "The maxPages must be between 1 and 20.")

	var zero jumbo.SearchOptions

	_, err = products.Iterate(context.Background(), zero, 1)
	requireReason(t, err, jumbo.ReasonInvalidArgument)
	equal(t, len(h.Transport.Requests()), 0)

	endless := newHarness(t)

	for page := range jumbo.MaxIteratePages + 1 {
		endless.Transport.Queue(pageReply(1000, page, strconv.Itoa(page)+"AB"))
	}

	sequence, err := endless.Client.Products().Iterate(context.Background(), searchOptions(t, "x", jumbo.Limit(1)), jumbo.MaxIteratePages)
	mustNoError(t, err)

	equal(t, len(collect(t, sequence)), jumbo.MaxIteratePages)
	equal(t, len(endless.Transport.Requests()), jumbo.MaxIteratePages)
}

func TestIterateReadsDefaultPagesWhenMaxPagesIsZero(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	for page := range jumbo.DefaultIteratePages + 1 {
		h.Transport.Queue(pageReply(1000, page, strconv.Itoa(page+1)+"AB"))
	}

	sequence, err := h.Client.Products().Iterate(context.Background(), searchOptions(t, "x", jumbo.Limit(1)), 0)
	mustNoError(t, err)

	equal(t, len(collect(t, sequence)), jumbo.DefaultIteratePages)
}

func TestTheFakeFactoriesProduceMappableCards(t *testing.T) {
	t.Parallel()

	promotion := jumbotest.Promotion("9", "2 voor 1")
	h := newHarness(t).SeedSearch([]map[string]any{
		jumbotest.ProductCard(jumbotest.CardOptions{SKU: "1AB", Title: "Promo Melk", PriceCents: 300, PromoPriceCents: 250, Promotions: []map[string]any{promotion}}),
	}, -1, 0)

	page, err := h.Client.Products().Search(context.Background(), searchOptions(t, "x"))
	mustNoError(t, err)

	product := page.Products[0]
	equal(t, deref(t, product.PromoPriceCents), 250)
	equal(t, deref(t, product.PriceCents), 300)
	equalSlice(t, product.Promotions[0].Tags, []string{"2 voor 1"})
	equal(t, deref(t, product.URL), "https://www.jumbo.com/producten/promo-melk-1AB")
}
