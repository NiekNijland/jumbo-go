package jumbo_test

import (
	"context"
	"math"
	"strconv"
	"strings"
	"testing"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

func TestSearchTermsAreTrimmedAndBounded(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"  melk\t\n":             "melk",
		" melk　":                 "melk",
		strings.Repeat("é", 200): strings.Repeat("é", 200),
		"halfvolle melk":         "halfvolle melk",
		" melk ":                 "melk",
		"\u0085melk\u000B":       "melk",
	}

	for input, want := range cases {
		options, err := jumbo.NewSearchOptions(input)
		mustNoError(t, err)
		equal(t, options.Query(), want)
	}
}

func TestInvalidSearchTerms(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		value   string
		message string
	}{
		{"empty", "", "The search terms must not be blank."},
		{"spaces", "   ", "The search terms must not be blank."},
		{"unicode spaces", "  ", "The search terms must not be blank."},
		{"too long", strings.Repeat("a", 201), "The search terms must be at most 200 characters."},
		{"too long multibyte", strings.Repeat("é", 201), "The search terms must be at most 200 characters."},
		{"invalid utf-8", "mel\xB1k", "The search terms must be valid UTF-8 text."},
	}

	for _, tc := range cases {
		_, err := jumbo.NewSearchOptions(tc.value)

		equal(t, expectReason(t, err, jumbo.ReasonInvalidArgument).Message, tc.message)
	}
}

func TestSearchOptionBounds(t *testing.T) {
	t.Parallel()

	for _, limit := range []int{1, 100} {
		_, err := jumbo.NewSearchOptions("a", jumbo.Limit(limit))
		mustNoError(t, err)
	}

	cases := []struct {
		opt     jumbo.SearchOption
		message string
	}{
		{jumbo.Offset(-1), "The offset must be 0 or more."},
		{jumbo.Limit(0), "The limit must be between 1 and 100."},
		{jumbo.Limit(101), "The limit must be between 1 and 100."},
		{jumbo.SortBy("sideways"), "The sort must be one of price_asc, price_desc, price_per_unit_asc, rank_a, rank_b."},
	}

	for _, tc := range cases {
		_, err := jumbo.NewSearchOptions("a", tc.opt)

		equal(t, expectReason(t, err, jumbo.ReasonInvalidArgument).Message, tc.message)
	}
}

func TestSearchOptionsBuildTheInputAndKeepTheirFields(t *testing.T) {
	t.Parallel()

	options, err := jumbo.NewSearchOptions("  melk ", jumbo.Offset(25), jumbo.Limit(50), jumbo.SortBy(jumbo.SortPriceAsc), jumbo.OnlyPromotions())
	mustNoError(t, err)

	equal(t, options.Query(), "melk")
	equal(t, options.Offset(), 25)
	equal(t, options.Limit(), 50)
	equal(t, options.Sort(), jumbo.SortPriceAsc)
	equal(t, options.OnlyPromotions(), true)

	next := options.WithOffset(75)
	equal(t, next.Offset(), 75)
	equal(t, next.Sort(), jumbo.SortPriceAsc)
	equal(t, next.OnlyPromotions(), true)
	equal(t, options.Offset(), 25)

	defaults, err := jumbo.NewSearchOptions("melk")
	mustNoError(t, err)
	equal(t, defaults.Offset(), 0)
	equal(t, defaults.Limit(), 25)
	equal(t, defaults.Sort(), jumbo.Sort(""))
	equal(t, defaults.OnlyPromotions(), false)
}

func TestEverySortMapsToTheUpstreamEnumName(t *testing.T) {
	t.Parallel()

	wantValues := []string{"price_asc", "price_desc", "price_per_unit_asc", "rank_a", "rank_b"}
	wantUpstream := []string{"PRICE_ASC", "PRICE_DESC", "PRICE_PER_WEIGHT_MEASURE_ASC", "RANK_A", "RANK_B"}
	sorts := jumbo.Sorts()

	equal(t, len(sorts), len(wantValues))

	for index, sort := range sorts {
		equal(t, string(sort), wantValues[index])

		h := newHarness(t).SeedSearch(nil, 0, 0)
		options, err := jumbo.NewSearchOptions("melk", jumbo.SortBy(sort))
		mustNoError(t, err)

		_, err = h.Client.Products().Search(context.Background(), options)
		mustNoError(t, err)

		input, _ := jumbotest.Variables(h.Transport.Requests()[0])["input"].(map[string]any)
		equal(t, input["sort"], any(wantUpstream[index]))
	}
}

func TestSearchRequestVariablesAreOrdered(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedSearch(nil, 0, 0)
	options, err := jumbo.NewSearchOptions("melk", jumbo.Offset(25), jumbo.Limit(50), jumbo.SortBy(jumbo.SortPriceAsc), jumbo.OnlyPromotions())
	mustNoError(t, err)

	_, err = h.Client.Products().Search(context.Background(), options)
	mustNoError(t, err)

	body := string(h.Transport.Requests()[0].Body)
	contains(t, body, `"variables":{"input":{"searchType":"keyword","searchTerms":"melk","offSet":25,"limit":50,"sort":"PRICE_ASC","filters":{"key":"Aanbiedingen","values":["Aanbiedingen"]}}}`)

	h = newHarness(t).SeedSearch(nil, 0, 0)
	defaults, err := jumbo.NewSearchOptions("melk")
	mustNoError(t, err)

	_, err = h.Client.Products().Search(context.Background(), defaults)
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"input":{"searchType":"keyword","searchTerms":"melk","offSet":0,"limit":25}}`)
}

func TestSKUPattern(t *testing.T) {
	t.Parallel()

	valid := []string{"771364CAN", "47869PAK", "614386ZK", "1ABCDE", "123456789012AB", "1AB", "0000000XX"}
	invalid := []string{"CAN", "771364", "771364C", "1ABCDEF", "1234567890123AB", "771364can", " 771364CAN", "771364CAN\n", "771364-CAN", "", "CAN771364"}

	for _, sku := range valid {
		h := newHarness(t).SeedProduct(jumbotest.ProductDetail(jumbotest.CardOptions{SKU: sku}))
		_, err := h.Client.Products().Get(context.Background(), sku)
		mustNoError(t, err)
	}

	for _, sku := range invalid {
		h := newHarness(t)
		_, err := h.Client.Products().Get(context.Background(), sku)

		equal(t, expectReason(t, err, jumbo.ReasonInvalidArgument).Message, "Supply a product sku such as 771364CAN.")
		equal(t, len(h.Transport.Requests()), 0)
	}
}

func TestSKUListsAreValidatedBeforeAnyRequest(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedProducts().SeedProducts()

	_, err := h.Client.Products().Many(context.Background(), []string{"771364CAN", "778088ZK"})
	mustNoError(t, err)

	cases := []struct {
		skus    []string
		message string
	}{
		{nil, "Supply 1 to 50 product skus."},
		{[]string{}, "Supply 1 to 50 product skus."},
		{numberedSKUs(51), "Supply 1 to 50 product skus."},
		{[]string{"771364CAN", "bad"}, "Supply a product sku such as 771364CAN."},
		{[]string{"771364CAN", "771364CAN"}, "Product skus must be distinct."},
	}

	for _, tc := range cases {
		_, err := h.Client.Products().Many(context.Background(), tc.skus)

		equal(t, expectReason(t, err, jumbo.ReasonInvalidArgument).Message, tc.message)
	}

	_, err = h.Client.Products().Many(context.Background(), numberedSKUs(50))
	mustNoError(t, err)

	equal(t, len(h.Transport.Requests()), 2)
}

func numberedSKUs(count int) []string {
	skus := make([]string, 0, count)

	for i := 1; i <= count; i++ {
		skus = append(skus, strconv.Itoa(i)+"AB")
	}

	return skus
}

func TestIDsAreValidated(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	h := newHarness(t)
	h.SeedCategories().SeedSearch(nil, 0, 0).SeedPromotion(jumbotest.PromotionDetail("wa45_spellen")).SeedStore(jumbotest.StoreDetail("", "")).SeedRecipe(jumbotest.RecipeDetail("", ""))

	_, err := h.Client.Categories().Products(ctx, "SG8HG1_1", 0, 10)
	mustNoError(t, err)

	_, err = h.Client.Promotions().Get(ctx, "wa45_spellen")
	mustNoError(t, err)

	_, err = h.Client.Stores().Get(ctx, "4735")
	mustNoError(t, err)

	_, err = h.Client.Recipes().Get(ctx, "1001408")
	mustNoError(t, err)

	cases := []struct {
		call    func() error
		message string
	}{
		{func() error { _, err := h.Client.Categories().Products(ctx, "", 0, 10); return err }, "Supply a category id such as 1460967906576."},
		{func() error { _, err := h.Client.Categories().Products(ctx, "/producten/zuivel/", 0, 10); return err }, "Supply a category id such as 1460967906576."},
		{func() error {
			_, err := h.Client.Categories().Products(ctx, strings.Repeat("a", 41), 0, 10)
			return err
		}, "Supply a category id such as 1460967906576."},
		{func() error { _, err := h.Client.Promotions().Get(ctx, "a b"); return err }, "Supply a promotion id such as 3022915."},
		{func() error { _, err := h.Client.Promotions().Get(ctx, "3022915\n"); return err }, "Supply a promotion id such as 3022915."},
		{func() error { _, err := h.Client.Stores().Get(ctx, "abc"); return err }, "Supply a store id such as 4735."},
		{func() error { _, err := h.Client.Stores().Get(ctx, "12345678901"); return err }, "Supply a store id such as 4735."},
		{func() error { _, err := h.Client.Stores().Get(ctx, ""); return err }, "Supply a store id such as 4735."},
		{func() error { _, err := h.Client.Recipes().Get(ctx, "R1"); return err }, "Supply a recipe id such as 1001408."},
		{func() error { _, err := h.Client.Recipes().Get(ctx, "1234567890123"); return err }, "Supply a recipe id such as 1001408."},
	}

	for _, tc := range cases {
		equal(t, expectReason(t, tc.call(), jumbo.ReasonInvalidArgument).Message, tc.message)
	}
}

func TestPageSizeDepthPageAndPortionBounds(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	h := newHarness(t)

	for range 4 {
		h.SeedSearch(nil, 0, 0).SeedCategories().SeedStores(nil, 0, 0, 0).SeedRecipes(nil, 0, 0).SeedRecipe(jumbotest.RecipeDetail("", ""))
	}

	for _, depth := range []int{1, 4} {
		_, err := h.Client.Categories().Tree(ctx, depth)
		mustNoError(t, err)
	}

	for _, page := range []int{0, 50} {
		_, err := h.Client.Stores().Near(ctx, 52, 5, page)
		mustNoError(t, err)
	}

	for _, portions := range []int{1, 50} {
		_, err := h.Client.Recipes().Get(ctx, "1001408", jumbo.Portions(portions))
		mustNoError(t, err)
	}

	for _, limit := range []int{1, 50} {
		_, err := h.Client.Recipes().Search(ctx, "pasta", 0, limit)
		mustNoError(t, err)
	}

	_, err := h.Client.Categories().Products(ctx, "1460967906576", 0, 100)
	mustNoError(t, err)

	requests := len(h.Transport.Requests())

	cases := []struct {
		call    func() error
		message string
	}{
		{func() error { _, err := h.Client.Categories().Tree(ctx, 0); return err }, "The depth must be between 1 and 4."},
		{func() error { _, err := h.Client.Categories().Tree(ctx, 5); return err }, "The depth must be between 1 and 4."},
		{func() error { _, err := h.Client.Stores().Near(ctx, 52, 5, -1); return err }, "The page must be between 0 and 50."},
		{func() error { _, err := h.Client.Stores().Near(ctx, 52, 5, 51); return err }, "The page must be between 0 and 50."},
		{func() error { _, err := h.Client.Recipes().Get(ctx, "1001408", jumbo.Portions(0)); return err }, "The portions must be between 1 and 50."},
		{func() error { _, err := h.Client.Recipes().Get(ctx, "1001408", jumbo.Portions(51)); return err }, "The portions must be between 1 and 50."},
		{func() error { _, err := h.Client.Recipes().Search(ctx, "pasta", 0, 51); return err }, "The limit must be between 1 and 50."},
		{func() error { _, err := h.Client.Recipes().Search(ctx, "pasta", 0, 0); return err }, "The limit must be between 1 and 50."},
		{func() error { _, err := h.Client.Recipes().Search(ctx, "pasta", -1, 10); return err }, "The offset must be 0 or more."},
		{func() error { _, err := h.Client.Recipes().Search(ctx, " ", 0, 10); return err }, "The search terms must not be blank."},
		{func() error { _, err := h.Client.Categories().Products(ctx, "1460967906576", -1, 10); return err }, "The offset must be 0 or more."},
		{func() error { _, err := h.Client.Categories().Products(ctx, "1460967906576", 0, 101); return err }, "The limit must be between 1 and 100."},
	}

	for _, tc := range cases {
		equal(t, expectReason(t, tc.call(), jumbo.ReasonInvalidArgument).Message, tc.message)
	}

	equal(t, len(h.Transport.Requests()), requests)
}

func TestCoordinates(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	h := newHarness(t).SeedStores(nil, 0, 0, 0)

	_, err := h.Client.Stores().Near(ctx, -90, 180, 0)
	mustNoError(t, err)

	for _, value := range []float64{-90.1, 90.1, math.NaN(), math.Inf(1)} {
		_, err := h.Client.Stores().Near(ctx, value, 5, 0)

		equal(t, expectReason(t, err, jumbo.ReasonInvalidArgument).Message, "The latitude must be between -90 and 90.")
	}

	for _, value := range []float64{-180.1, 180.1, math.NaN(), math.Inf(-1)} {
		_, err := h.Client.Stores().Near(ctx, 52, value, 0)

		equal(t, expectReason(t, err, jumbo.ReasonInvalidArgument).Message, "The longitude must be between -180 and 180.")
	}
}
