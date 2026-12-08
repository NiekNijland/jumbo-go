package jumbo_test

import (
	"context"
	"math"
	"testing"
	"time"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

func TestStoresNearSendsStringCoordinatesAndMapsThePage(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationStoresByCoordinates, "stores-near-page0.json")

	page, err := h.Client.Stores().Near(context.Background(), 52.0919, 5.1229, 0)
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"input":{"latitude":"52.0919","longitude":"5.1229","page":0}}`)
	equal(t, page.TotalCount, 29)
	equal(t, page.TotalPages, 3)
	equal(t, page.Page, 0)
	equal(t, len(page.Stores), 3)

	store := page.Stores[0]
	equal(t, store.ID, "8041")
	equal(t, string(deref(t, store.Latitude)), "52.09271")
	equal(t, string(deref(t, store.DistanceKm)), "0.55")

	monday, ok := store.OpeningHours.Day("monday")
	equal(t, ok, true)
	equal(t, deref(t, monday.OpensAtUTC), "07:00")
	equal(t, deref(t, monday.OpensAt), "08:00")

	_, ok = store.OpeningHours.Day("nonday")
	equal(t, ok, false)
	equal(t, store.Phone == nil, true)
	equal(t, store.Facilities == nil, true)
}

func TestTheSecondPageIsRequestedAndReported(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationStoresByCoordinates, "stores-near-page1.json")

	page, err := h.Client.Stores().Near(context.Background(), 52.0919, 5.1229, 1)
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"page":1}`)
	equal(t, page.Page, 1)
}

func TestStoresNearValidatesBeforeAnyRequest(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	stores := h.Client.Stores()
	ctx := context.Background()

	for _, call := range []func() error{
		func() error { _, err := stores.Near(ctx, 91, 5, 0); return err },
		func() error { _, err := stores.Near(ctx, -91, 5, 0); return err },
		func() error { _, err := stores.Near(ctx, 52, 181, 0); return err },
		func() error { _, err := stores.Near(ctx, 52, 5, -1); return err },
		func() error { _, err := stores.Near(ctx, math.NaN(), 5, 0); return err },
	} {
		requireReason(t, call(), jumbo.ReasonInvalidArgument)
	}

	equal(t, len(h.Transport.Requests()), 0)
}

func TestStoreDetailMapsPhoneFacilitiesAndExceptions(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationStore, "store-detail.json")

	store, err := h.Client.Stores().Get(context.Background(), "4735")
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"storeId":"4735"}`)
	equal(t, deref(t, store.Phone), "0302027460")
	equal(t, deref(t, store.HomeDelivery), true)
	equal(t, deref(t, store.Collection), false)
	equal(t, deref(t, deref(t, store.Facilities).PickUpType), "NONE")
	equal(t, deref(t, deref(t, store.Facilities).SelfScan), true)
	equal(t, store.DistanceKm == nil, true)
	equal(t, len(store.Exceptions), 9)
	equal(t, store.Exceptions[3].StartsOn == nil, true)
	equal(t, deref(t, store.Exceptions[3].EndsOn), "2026-12-24T23:01:00Z")
}

func TestTheLocalHoursFollowDSTFromTheClock(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		now    time.Time
		opens  string
		closes string
	}{
		{"winter", time.Unix(fixedNow, 0), "08:00", "20:00"},
		{"summer", time.Unix(1782043200, 0), "09:00", "21:00"},
		{"late evening UTC", time.Unix(1796680800-1, 0), "08:00", "20:00"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			h := newHarness(t).SeedStore(jumbotest.StoreDetail("", ""))
			h.Clock.SetNow(tc.now)

			store, err := h.Client.Stores().Get(context.Background(), "4735")
			mustNoError(t, err)

			monday, _ := store.OpeningHours.Day("monday")
			equal(t, deref(t, monday.OpensAt), tc.opens)
			equal(t, deref(t, monday.ClosesAt), tc.closes)
		})
	}
}

func TestAnUnknownStoreIsNotFoundAndIDsAreValidated(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationStore, "store-null.json")

	_, err := h.Client.Stores().Get(context.Background(), "9999999")
	equal(t, expectReason(t, err, jumbo.ReasonNotFound).Message, "Store not found.")

	before := len(h.Transport.Requests())

	_, err = h.Client.Stores().Get(context.Background(), "not-an-id")
	requireReason(t, err, jumbo.ReasonInvalidArgument)
	equal(t, len(h.Transport.Requests()), before)

	h.Transport.On(jumbotest.OperationStore, jumbotest.JSON(200, `{"data":{}}`))

	_, err = h.Client.Stores().Get(context.Background(), "4735")
	requireReason(t, err, jumbo.ReasonInvalidResponse)
}

func TestRecipeSearchMapsSummaries(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationSearchRecipes, "recipes-search.json")

	page, err := h.Client.Recipes().Search(context.Background(), " pasta ", 0, 3)
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"input":{"searchTerms":"pasta","offSet":0,"limit":3}}`)
	equal(t, len(page.Recipes), 3)
	equal(t, page.Recipes[0].ID, "1001408")
	equal(t, deref(t, page.Recipes[0].Minutes), 20)
	equal(t, deref(t, page.Recipes[0].URL), "https://www.jumbo.com/recepten/pasta-met-coquilles-1001408")
	equal(t, page.Offset, 0)
	equal(t, page.Limit, 3)
}

func TestRecipeSearchAllowsFiftyAndValidates(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedRecipes([]map[string]any{jumbotest.RecipeSummary("", "")}, -1, 0)

	_, err := h.Client.Recipes().Search(context.Background(), "pasta", 0, 50)
	mustNoError(t, err)
	contains(t, string(h.Transport.Requests()[0].Body), `"limit":50`)

	before := len(h.Transport.Requests())

	_, err = h.Client.Recipes().Search(context.Background(), "pasta", 0, 51)
	requireReason(t, err, jumbo.ReasonInvalidArgument)

	_, err = h.Client.Recipes().Search(context.Background(), "", 0, 5)
	requireReason(t, err, jumbo.ReasonInvalidArgument)

	equal(t, len(h.Transport.Requests()), before)
}

func TestARecipeMapsIngredientsWithAndWithoutProducts(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationRecipe, "recipe-detail.json")

	recipe, err := h.Client.Recipes().Get(context.Background(), "1001408", jumbo.Portions(4))
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"id":"1001408","portions":4}`)
	equal(t, recipe.Title, "Pasta met Coquilles")
	equal(t, deref(t, recipe.NumberOfPersons), 4)
	equal(t, len(recipe.Steps), 2)
	equal(t, deref(t, recipe.Ingredients[0].Product).SKU, "83575ZK")
	equal(t, deref(t, deref(t, recipe.Ingredients[0].Product).PriceCents), 249)
	equal(t, recipe.Ingredients[1].Product == nil, true)
}

func TestThePortionsVariableIsOmittedWhenNotGiven(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedRecipe(jumbotest.RecipeDetail("", ""))

	_, err := h.Client.Recipes().Get(context.Background(), "1001408")
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"id":"1001408"}`)
}

func TestAnUnknownRecipeIsNotFoundAndArgumentsAreValidated(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationRecipe, "recipe-null.json")

	_, err := h.Client.Recipes().Get(context.Background(), "1")
	equal(t, expectReason(t, err, jumbo.ReasonNotFound).Message, "Recipe not found.")

	before := len(h.Transport.Requests())

	_, err = h.Client.Recipes().Get(context.Background(), "x y")
	requireReason(t, err, jumbo.ReasonInvalidArgument)

	_, err = h.Client.Recipes().Get(context.Background(), "1", jumbo.Portions(0))
	requireReason(t, err, jumbo.ReasonInvalidArgument)

	equal(t, len(h.Transport.Requests()), before)

	h.Transport.On(jumbotest.OperationRecipe, jumbotest.JSON(200, `{"data":{}}`))

	_, err = h.Client.Recipes().Get(context.Background(), "1")
	requireReason(t, err, jumbo.ReasonInvalidResponse)
}

func TestRecipeUtensilsKeepOnlyNamedEntries(t *testing.T) {
	t.Parallel()

	detail := jumbotest.RecipeDetail("", "")
	detail["kitchenUtensils"] = []any{map[string]any{"id": "1", "name": "Pan"}, map[string]any{"id": "2"}, map[string]any{"id": "3", "name": 7}}

	h := newHarness(t).SeedRecipe(detail)

	recipe, err := h.Client.Recipes().Get(context.Background(), "1001408")
	mustNoError(t, err)

	equalSlice(t, recipe.Utensils, []string{"Pan"})
}
