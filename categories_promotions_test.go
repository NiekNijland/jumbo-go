package jumbo_test

import (
	"context"
	"testing"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

func TestTheCategoryTreeIsMappedAndRequestsTheDepth(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationCategoriesTree, "categories-tree.json")

	tree, err := h.Client.Categories().Tree(context.Background(), 4)
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"depth":4,"megaMenuEnabled":true}`)
	equal(t, tree[0].Name, "Kerst")
	equal(t, deref(t, tree[0].Path), "/inspiratie/kerst/assortiment")
	equal(t, len(tree[0].Children), 0)
	equal(t, tree[0].Children != nil, true)
	equal(t, tree[2].Name, "Aardappelen, groente en fruit")
	equal(t, tree[2].Children[2].Name, "Aardappelen")
	equal(t, tree[2].Children[2].Children[0].Name, "Ongeschilde aardappelen")
}

func TestTheTreeDepthIsValidatedAndAMissingTreeIsInvalid(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	for _, depth := range []int{0, 5, -1} {
		_, err := h.Client.Categories().Tree(context.Background(), depth)
		requireReason(t, err, jumbo.ReasonInvalidArgument)
	}

	equal(t, len(h.Transport.Requests()), 0)

	h.Transport.On(jumbotest.OperationCategoriesTree, jumbotest.JSON(200, `{"data":{"other":[]}}`))

	_, err := h.Client.Categories().Tree(context.Background(), jumbo.DefaultTreeDepth)
	requireReason(t, err, jumbo.ReasonInvalidResponse)
}

func TestAnEmptyTreeIsAnEmptyList(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedCategories()

	tree, err := h.Client.Categories().Tree(context.Background(), jumbo.DefaultTreeDepth)
	mustNoError(t, err)

	equal(t, len(tree), 0)
	equal(t, tree != nil, true)
}

func TestNullChildrenBecomeAnEmptyListAndAMissingPathIsNil(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedCategories(
		map[string]any{"name": "Zuivel", "seoURL": "/producten/zuivel/", "children": nil},
		map[string]any{"name": "Zonder pad", "children": []any{map[string]any{"name": "Kind", "seoURL": nil}}},
	)

	tree, err := h.Client.Categories().Tree(context.Background(), 2)
	mustNoError(t, err)

	equal(t, deref(t, tree[0].Path), "/producten/zuivel/")
	equal(t, tree[0].Children != nil && len(tree[0].Children) == 0, true)
	equal(t, tree[1].Path == nil, true)
	equal(t, tree[1].Children[0].Name, "Kind")
	equal(t, tree[1].Children[0].Path == nil, true)
}

func TestMalformedTreeNodesAreInvalid(t *testing.T) {
	t.Parallel()

	for _, node := range []map[string]any{{"seoURL": "/x/"}, {"name": 5}, {"name": "x", "children": "y"}, {"name": "x", "children": []any{5}}} {
		h := newHarness(t).SeedCategories(node)

		_, err := h.Client.Categories().Tree(context.Background(), 2)

		requireReason(t, err, jumbo.ReasonInvalidResponse)
	}
}

func TestCategoryProductsSearchByCategoryID(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationSearchProducts, "search-category.json")

	page, err := h.Client.Categories().Products(context.Background(), "1460967906576", 0, 3)
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"input":{"searchType":"category","searchTerms":"1460967906576","offSet":0,"limit":3}}`)
	equal(t, len(page.Products) > 0, true)
	equal(t, page.Count > 0, true)
}

func TestCategoryProductsValidateBeforeAnyRequest(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	categories := h.Client.Categories()

	for _, call := range []func() error{
		func() error {
			_, err := categories.Products(context.Background(), "/producten/zuivel", 0, 10)
			return err
		},
		func() error { _, err := categories.Products(context.Background(), "1460967906576", -1, 10); return err },
		func() error { _, err := categories.Products(context.Background(), "1460967906576", 0, 101); return err },
	} {
		requireReason(t, call(), jumbo.ReasonInvalidArgument)
	}

	equal(t, len(h.Transport.Requests()), 0)
}

func TestThePromotionTabMapsPeriodsWithDatesAndTags(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationPromotionTab, "promotion-tab.json")

	periods, err := h.Client.Promotions().Current(context.Background())
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"id":"actieprijs"}`)
	equal(t, periods[0].ID, "actieprijs_20261202-20261208")
	equal(t, deref(t, periods[0].StartsOn), "2026-12-02")
	equal(t, deref(t, periods[0].EndsOn), "2026-12-08")
	equal(t, periods[0].Promotions[0].ID, "wa45_spellen")
	equalSlice(t, periods[0].Promotions[0].Tags, []string{"50% korting", "Online spellen spelen"})
	equal(t, periods[0].Promotions[1].Subtitle == nil, true)
	equal(t, deref(t, periods[0].Promotions[1].URL), "https://www.jumbo.com/aanbiedingen/alle-gourmet-of-pizzarette/3022726")
}

func TestTheFactoryRuntimeMapsThroughTheClient(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedPromotionTab(jumbotest.PromotionRuntime("", ""))

	periods, err := h.Client.Promotions().Current(context.Background())
	mustNoError(t, err)

	equal(t, len(periods), 1)
	equal(t, periods[0].Promotions[0].ID, "3022915")
}

func TestPromotionPeriodDatesComeFromAValidIDSuffixOnly(t *testing.T) {
	t.Parallel()

	cases := []struct {
		id         string
		start, end string
	}{
		{"actieprijs_20261202-20261208", "2026-12-02", "2026-12-08"},
		{"actieprijs", "", ""},
		{"actieprijs_20261302-20261208", "", ""},
		{"actieprijs_20261202-20261232", "", ""},
		{"actieprijs_20261202-20261208-x", "", ""},
		{"actieprijs_20260229-20260301", "", ""},
		{"actieprijs_20240229-20240306", "2024-02-29", "2024-03-06"},
	}

	for _, tc := range cases {
		h := newHarness(t).SeedPromotionTab(map[string]any{"id": tc.id, "sections": []any{}})

		periods, err := h.Client.Promotions().Current(context.Background())
		mustNoError(t, err)

		if tc.start == "" {
			equal(t, periods[0].StartsOn == nil && periods[0].EndsOn == nil, true)

			continue
		}

		equal(t, deref(t, periods[0].StartsOn), tc.start)
		equal(t, deref(t, periods[0].EndsOn), tc.end)
	}
}

func TestPromotionPeriodsFlattenAllSections(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedPromotionTab(map[string]any{
		"id":    "actieprijs_20261202-20261208",
		"title": "Period title",
		"sections": []any{
			map[string]any{"promotions": []any{jumbotest.PromotionSummary("1", "Een")}},
			map[string]any{"promotions": []any{jumbotest.PromotionSummary("2", "Twee"), jumbotest.PromotionSummary("3", "Drie")}},
		},
	})

	periods, err := h.Client.Promotions().Current(context.Background())
	mustNoError(t, err)

	equal(t, len(periods[0].Promotions), 3)
	equal(t, periods[0].Promotions[2].Title, "Drie")
	equal(t, deref(t, periods[0].Title), "Period title")
	equal(t, periods[0].ShortTitle == nil, true)
}

func TestAMissingTabIsInvalid(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.Transport.On(jumbotest.OperationPromotionTab, jumbotest.JSON(200, `{"data":{"promotionTab":null}}`))

	_, err := h.Client.Promotions().Current(context.Background())

	requireReason(t, err, jumbo.ReasonInvalidResponse)
}

func TestAPromotionMapsDatesTagsAndSKUs(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationPromotion, "promotion-detail.json")

	promotion, err := h.Client.Promotions().Get(context.Background(), "3022915")
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"id":"3022915"}`)
	equal(t, deref(t, promotion.Group), "Week")
	equal(t, deref(t, promotion.IsKiesAndMix), false)
	equal(t, deref(t, promotion.StartsAt), "2026-12-02T00:01:00+01:00")
	equalSlice(t, promotion.Tags, []string{"1+1 gratis"})
	equalSlice(t, promotion.SKUs, []string{"584567KGR", "337890KGR", "532616KGR", "337888KGR", "584558KGR"})
}

func TestAnUnknownPromotionIsNotFoundAndIDsAreValidated(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationPromotion, "promotion-null.json")

	_, err := h.Client.Promotions().Get(context.Background(), "999")
	equal(t, expectReason(t, err, jumbo.ReasonNotFound).Message, "Promotion not found.")

	before := len(h.Transport.Requests())

	_, err = h.Client.Promotions().Get(context.Background(), "bad id!")
	requireReason(t, err, jumbo.ReasonInvalidArgument)
	equal(t, len(h.Transport.Requests()), before)

	h.Transport.On(jumbotest.OperationPromotion, jumbotest.JSON(200, `{"data":{}}`))

	_, err = h.Client.Promotions().Get(context.Background(), "3022915")
	requireReason(t, err, jumbo.ReasonInvalidResponse)
}

func TestThePromotionFactoryDetailMapsThroughTheClient(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedPromotion(jumbotest.PromotionDetail("55", "1AB"))

	promotion, err := h.Client.Promotions().Get(context.Background(), "55")
	mustNoError(t, err)

	equalSlice(t, promotion.SKUs, []string{"1AB"})
	equal(t, jumbotest.ProductCard(jumbotest.CardOptions{SKU: "1AB"})["sku"], any("1AB"))
}
