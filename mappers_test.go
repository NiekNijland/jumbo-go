package jumbo_test

import (
	"context"
	"testing"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

func productWith(t *testing.T, mutate func(detail map[string]any)) (jumbo.Product, error) {
	t.Helper()

	detail := jumbotest.ProductDetail(jumbotest.CardOptions{})
	mutate(detail)

	h := newHarness(t).SeedProduct(detail)

	return h.Client.Products().Get(context.Background(), "771364CAN")
}

func TestAnUnusableNutritionTableIsNil(t *testing.T) {
	t.Parallel()

	cases := map[string]any{
		"not an object":     "table",
		"missing rows":      map[string]any{"columns": []any{"a"}},
		"columns an object": map[string]any{"columns": map[string]any{"a": "b"}, "rows": []any{}},
		"column not string": map[string]any{"columns": []any{"a", 1}, "rows": []any{}},
		"rows an object":    map[string]any{"columns": []any{"a"}, "rows": map[string]any{"x": []any{"a"}}},
		"rows a string":     map[string]any{"columns": []any{"a"}, "rows": "x"},
		"row an object":     map[string]any{"columns": []any{"a"}, "rows": []any{map[string]any{"k": "v"}}},
		"cell not a string": map[string]any{"columns": []any{"a"}, "rows": []any{[]any{"v", 2}}},
	}

	for name, table := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			product, err := productWith(t, func(detail map[string]any) { detail["nutritionsTable"] = table })
			mustNoError(t, err)

			equal(t, product.Nutrition == nil, true)
			equal(t, product.SKU, "771364CAN")
		})
	}
}

func TestANutritionTableKeepsNullsAndRaggedRows(t *testing.T) {
	t.Parallel()

	product, err := productWith(t, func(detail map[string]any) {
		detail["nutritionsTable"] = map[string]any{"columns": []any{"Voedingswaarden", nil}, "rows": []any{[]any{"Energie", "", nil}, []any{"Vet"}}}
	})
	mustNoError(t, err)

	table := deref(t, product.Nutrition)
	equal(t, deref(t, table.Columns[0]), "Voedingswaarden")
	equal(t, table.Columns[1] == nil, true)
	equal(t, len(table.Rows), 2)
	equal(t, deref(t, table.Rows[0][1]), "")
	equal(t, table.Rows[0][2] == nil, true)
	equal(t, len(table.Rows[1]), 1)
}

func TestLenientFieldsDegradeToNilInsteadOfFailing(t *testing.T) {
	t.Parallel()

	product, err := productWith(t, func(detail map[string]any) {
		detail["subtitle"] = 5
		detail["brand"] = nil
		detail["link"] = "relative/path"
		detail["image"] = "http://insecure.example/x.png"
		detail["weightMeasure"] = false
		detail["netContent"] = "lots"
		detail["ean"] = 12
		detail["storage"] = []any{}
		detail["ingredients"] = "x"
		detail["images"] = nil
		detail["manufacturer"] = nil
		detail["quantityDetails"] = nil
		detail["nutriScore"] = map[string]any{"value": "A"}
		detail["productAllergens"] = map[string]any{"contains": []any{"a", 1, nil}, "mayContain": "x"}
		detail["availability"] = map[string]any{"isAvailable": "yes", "reason": 4}
	})
	mustNoError(t, err)

	equal(t, product.Subtitle == nil, true)
	equal(t, product.Brand == nil, true)
	equal(t, product.URL == nil, true)
	equal(t, product.ImageURL == nil, true)
	equal(t, product.WeightMeasure == nil, true)
	equal(t, product.NetContent == nil, true)
	equal(t, product.EAN == nil, true)
	equal(t, product.Storage == nil, true)
	equal(t, len(product.Ingredients), 0)
	equal(t, len(product.Images), 0)
	equal(t, product.Manufacturer == nil, true)
	equal(t, product.Quantity == nil, true)
	equal(t, deref(t, product.NutriScore), "A")
	equalSlice(t, product.Allergens.Contains, []string{"a"})
	equal(t, len(product.Allergens.MayContain), 0)
	equal(t, product.Available == nil, true)
	equal(t, product.AvailabilityReason == nil, true)
}

func TestMalformedDetailPartsAreInvalidResponses(t *testing.T) {
	t.Parallel()

	cases := map[string]func(detail map[string]any){
		"categories not a list": func(detail map[string]any) { detail["categories"] = "x" },
		"category without id":   func(detail map[string]any) { detail["categories"] = []any{map[string]any{"name": "x"}} },
		"manufacturer a string": func(detail map[string]any) { detail["manufacturer"] = "x" },
		"quantity a string":     func(detail map[string]any) { detail["quantityDetails"] = "x" },
		"nutri score a string":  func(detail map[string]any) { detail["nutriScore"] = "A" },
		"allergens a list":      func(detail map[string]any) { detail["productAllergens"] = []any{"x"} },
		"sku not a string":      func(detail map[string]any) { detail["sku"] = 7 },
		"title missing":         func(detail map[string]any) { delete(detail, "title") },
		"price is a list":       func(detail map[string]any) { detail["price"] = []any{1} },
		"promotion without id":  func(detail map[string]any) { detail["promotions"] = []any{map[string]any{"tags": []any{}}} },
		"promotions not a list": func(detail map[string]any) { detail["promotions"] = map[string]any{"id": "x"} },
		"unit price not object": func(detail map[string]any) { detail["price"] = map[string]any{"price": 1, "pricePerUnit": "x"} },
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := productWith(t, mutate)

			requireReason(t, err, jumbo.ReasonInvalidResponse)
		})
	}
}

func TestImagesWithoutAUsableURLAreDroppedAndEmptyListsActAsEmptyObjects(t *testing.T) {
	t.Parallel()

	product, err := productWith(t, func(detail map[string]any) {
		detail["images"] = []any{map[string]any{"type": "x"}, map[string]any{"image": "/dam/a.png", "type": "IDShot"}, map[string]any{"image": "http://x/y.png"}}
		detail["price"] = []any{}
		detail["nutriScore"] = []any{}
	})
	mustNoError(t, err)

	equal(t, len(product.Images), 1)
	equal(t, product.Images[0].URL, "https://www.jumbo.com/dam/a.png")
	equal(t, product.PriceCents == nil, true)
	equal(t, product.NutriScore == nil, true)
}

func TestPricesAreIntegerCentsAndNegativeOrFractionalOnesAreDropped(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		price any
		want  *int
	}{
		{"integer", 199, ptr(199)},
		{"integral float", jsonNumber("199.0"), ptr(199)},
		{"digit string", "199", ptr(199)},
		{"zero", 0, ptr(0)},
		{"negative", -5, nil},
		{"fraction", jsonNumber("1.5"), nil},
		{"text", "cheap", nil},
		{"null", nil, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			product, err := productWith(t, func(detail map[string]any) {
				detail["price"] = map[string]any{"price": tc.price, "promoPrice": nil}
			})
			mustNoError(t, err)

			if tc.want == nil {
				equal(t, product.PriceCents == nil, true)

				return
			}

			equal(t, deref(t, product.PriceCents), *tc.want)
		})
	}
}

func TestAnUnusableUnitPriceIsNil(t *testing.T) {
	t.Parallel()

	product, err := productWith(t, func(detail map[string]any) {
		detail["price"] = map[string]any{"price": 100, "pricePerUnit": map[string]any{"price": "x", "unit": "l"}}
	})
	mustNoError(t, err)

	equal(t, product.UnitPrice == nil, true)

	product, err = productWith(t, func(detail map[string]any) {
		detail["price"] = map[string]any{"price": 100, "pricePerUnit": map[string]any{"price": 100}}
	})
	mustNoError(t, err)

	equal(t, deref(t, product.UnitPrice).PriceCents, 100)
	equal(t, deref(t, product.UnitPrice).Unit == nil, true)
	equal(t, deref(t, product.UnitPrice).Quantity == nil, true)
}

func TestStoreMappingToleratesMissingAndMalformedParts(t *testing.T) {
	t.Parallel()

	detail := jumbotest.StoreDetail("", "")
	detail["location"] = map[string]any{"address": nil, "latitude": "52.5", "longitude": nil}
	detail["openingHours"] = map[string]any{
		"monday":     map[string]any{"opensAt": nil, "closesAt": nil},
		"tuesday":    map[string]any{"opensAt": "25:00:00.000Z", "closesAt": "19:00:00.000Z"},
		"thursday":   map[string]any{"opensAt": "07:00:00.000Z", "closesAt": "19:00:00.000Z"},
		"exceptions": nil,
	}
	detail["commerce"] = map[string]any{"homeDelivery": map[string]any{"available": true}, "collection": map[string]any{"available": "yes"}}
	detail["contact"] = nil
	detail["facilities"] = map[string]any{"locationType": "SUPERMARKET", "selfScan": "yes"}
	detail["websiteURL"] = 5

	h := newHarness(t).SeedStore(detail)

	store, err := h.Client.Stores().Get(context.Background(), "4735")
	mustNoError(t, err)

	equal(t, store.Street == nil && store.City == nil && store.HouseNumber == nil && store.PostalCode == nil, true)
	equal(t, string(deref(t, store.Latitude)), "52.5")
	equal(t, store.Longitude == nil, true)
	equal(t, store.URL == nil, true)

	monday, _ := store.OpeningHours.Day("monday")
	equal(t, monday.OpensAtUTC == nil && monday.OpensAt == nil, true)

	tuesday, _ := store.OpeningHours.Day("tuesday")
	equal(t, tuesday.OpensAtUTC == nil && tuesday.OpensAt == nil, true)

	thursday, _ := store.OpeningHours.Day("thursday")
	equal(t, deref(t, thursday.OpensAt), "08:00")

	sunday, _ := store.OpeningHours.Day("sunday")
	equal(t, sunday.OpensAt == nil, true)

	equal(t, len(store.Exceptions), 0)
	equal(t, store.Exceptions != nil, true)
	equal(t, deref(t, store.HomeDelivery), true)
	equal(t, store.Collection == nil, true)
	equal(t, store.Phone == nil, true)
	equal(t, deref(t, store.LocationType), "SUPERMARKET")
	equal(t, deref(t, store.Facilities).SelfScan == nil, true)
}

func TestStrictStoreSectionsRejectWrongShapes(t *testing.T) {
	t.Parallel()

	cases := map[string]func(map[string]any){
		"day a string":         func(item map[string]any) { item["openingHours"] = map[string]any{"monday": "closed"} },
		"commerce part string": func(item map[string]any) { item["commerce"] = map[string]any{"collection": "x"} },
		"location a string":    func(item map[string]any) { item["location"] = "x" },
		"facilities a string":  func(item map[string]any) { item["facilities"] = "x" },
		"contact a string":     func(item map[string]any) { item["contact"] = "x" },
		"exception a string":   func(item map[string]any) { item["openingHours"] = map[string]any{"exceptions": []any{"x"}} },
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			detail := jumbotest.StoreDetail("", "")
			mutate(detail)

			h := newHarness(t).SeedStore(detail)

			_, err := h.Client.Stores().Get(context.Background(), "4735")

			requireReason(t, err, jumbo.ReasonInvalidResponse)
		})
	}
}

func TestMalformedStoresAreInvalidResponses(t *testing.T) {
	t.Parallel()

	cases := []map[string]any{
		{"name": "x"},
		{"storeId": "1"},
		{"storeId": 1, "name": "x"},
	}

	for _, item := range cases {
		h := newHarness(t).SeedStores([]map[string]any{item}, -1, 0, 0)

		_, err := h.Client.Stores().Near(context.Background(), 52, 5, 0)

		requireReason(t, err, jumbo.ReasonInvalidResponse)
	}

	h := newHarness(t)
	h.Transport.On(jumbotest.OperationStoresByCoordinates, jumbotest.Data("storesByCoordinates", map[string]any{"stores": []any{}}))

	_, err := h.Client.Stores().Near(context.Background(), 52, 5, 0)
	requireReason(t, err, jumbo.ReasonInvalidResponse)
}

func TestMalformedRecipesAreInvalidResponses(t *testing.T) {
	t.Parallel()

	for _, mutate := range []func(map[string]any){
		func(recipe map[string]any) { delete(recipe, "title") },
		func(recipe map[string]any) { recipe["id"] = 5 },
		func(recipe map[string]any) { recipe["ingredients"] = "x" },
		func(recipe map[string]any) { recipe["ingredients"] = []any{map[string]any{"quantity": "1 g"}} },
		func(recipe map[string]any) {
			recipe["ingredients"] = []any{map[string]any{"name": "x", "product": map[string]any{"title": "no sku"}}}
		},
	} {
		recipe := jumbotest.RecipeDetail("", "")
		mutate(recipe)

		h := newHarness(t).SeedRecipe(recipe)

		_, err := h.Client.Recipes().Get(context.Background(), "1001408")

		requireReason(t, err, jumbo.ReasonInvalidResponse)
	}
}

func TestRecipeSummariesKeepNumberLiterals(t *testing.T) {
	t.Parallel()

	summary := jumbotest.RecipeSummary("", "")
	summary["calories"] = jsonNumber("512.0")
	summary["rating"] = map[string]any{"count": 3, "value": jsonNumber("4.5")}

	h := newHarness(t).SeedRecipes([]map[string]any{summary}, -1, 0)

	page, err := h.Client.Recipes().Search(context.Background(), "pasta", 0, 10)
	mustNoError(t, err)

	recipe := page.Recipes[0]
	equal(t, string(deref(t, recipe.Calories)), "512.0")
	equal(t, string(deref(t, recipe.RatingValue)), "4.5")
	equal(t, deref(t, recipe.RatingCount), 3)
}

func TestTheStoreFixtureKeepsTheCoordinateLiterals(t *testing.T) {
	t.Parallel()

	h := fixtureHarness(t, jumbotest.OperationStore, "store-detail.json")

	store, err := h.Client.Stores().Get(context.Background(), "4735")
	mustNoError(t, err)

	encoded, err := jumbo.CanonicalJSON(store)
	mustNoError(t, err)

	contains(t, string(encoded), `"latitude": `+string(deref(t, store.Latitude)))
}
