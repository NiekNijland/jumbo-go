package jumbotest

import (
	jumbo "github.com/NiekNijland/jumbo-go"
)

// The operation names of the documents, for FakeTransport.On and RequestsFor.
const (
	OperationSearchProducts      = "SdkSearchProducts"
	OperationSearchSuggestions   = "SdkSearchSuggestions"
	OperationProduct             = "SdkProduct"
	OperationProducts            = "SdkProducts"
	OperationCategoriesTree      = "SdkCategoriesTree"
	OperationPromotionTab        = "SdkPromotionTab"
	OperationPromotion           = "SdkPromotion"
	OperationStoresByCoordinates = "SdkStoresByCoordinates"
	OperationStore               = "SdkStore"
	OperationSearchRecipes       = "SdkSearchRecipes"
	OperationRecipe              = "SdkRecipe"
)

// Harness is a real jumbo.Client wired to fakes.
type Harness struct {
	// Client is the client under test.
	Client *jumbo.Client
	// Transport replays the scripted replies.
	Transport *FakeTransport
	// Clock records the sleeps.
	Clock *FakeClock
}

// TB is the part of testing.TB that NewHarness needs, so examples can use a harness too.
type TB interface {
	Helper()
	Fatalf(format string, args ...any)
}

// NewHarness builds a client with a FakeTransport and a FakeClock. Extra options are applied last and can
// replace any of them, for example jumbo.WithRequestInterval(0).
func NewHarness(tb TB, opts ...jumbo.Option) *Harness {
	tb.Helper()

	harness := &Harness{Transport: NewFakeTransport(), Clock: NewFakeClock()}

	base := []jumbo.Option{jumbo.WithTransport(harness.Transport), jumbo.WithClock(harness.Clock)}

	client, err := jumbo.New(append(base, opts...)...)
	if err != nil {
		tb.Fatalf("building client: %v", err)
	}

	harness.Client = client

	return harness
}

// SeedSearch scripts a product search answer (see ProductCard); it serves Products.Search and
// Categories.Products. A negative count means the number of products.
func (h *Harness) SeedSearch(products []map[string]any, count, start int) *Harness {
	if count < 0 {
		count = len(products)
	}

	h.Transport.On(OperationSearchProducts, Data("searchProducts", map[string]any{keyCount: count, keyStart: start, "products": orEmpty(products)}))

	return h
}

// SeedSuggestions scripts a suggestions answer.
func (h *Harness) SeedSuggestions(queries ...string) *Harness {
	keywords := make([]any, 0, len(queries))

	for _, query := range queries {
		keywords = append(keywords, map[string]any{"query": query, "displayText": query})
	}

	h.Transport.On(OperationSearchSuggestions, Data("searchSuggestions", map[string]any{"keywords": keywords}))

	return h
}

// SeedProduct scripts a product detail answer (see ProductDetail), or the unknown-product answer for nil.
func (h *Harness) SeedProduct(product map[string]any) *Harness {
	h.Transport.On(OperationProduct, Data("product", nilIfEmpty(product)))

	return h
}

// SeedProducts scripts a batch answer (see ProductCard).
func (h *Harness) SeedProducts(products ...map[string]any) *Harness {
	h.Transport.On(OperationProducts, Data("products", orEmpty(products)))

	return h
}

// SeedCategories scripts a category tree answer of raw nodes with name, seoURL and children.
func (h *Harness) SeedCategories(nodes ...map[string]any) *Harness {
	h.Transport.On(OperationCategoriesTree, Data("categoriesTree", orEmpty(nodes)))

	return h
}

// SeedPromotionTab scripts a promotion tab answer (see PromotionRuntime).
func (h *Harness) SeedPromotionTab(runtimes ...map[string]any) *Harness {
	h.Transport.On(OperationPromotionTab, Data("promotionTab", map[string]any{"id": "actieprijs", "runtimes": orEmpty(runtimes)}))

	return h
}

// SeedPromotion scripts a promotion detail answer (see PromotionDetail), or the unknown-promotion answer
// for nil.
func (h *Harness) SeedPromotion(promotion map[string]any) *Harness {
	h.Transport.On(OperationPromotion, Data("promotion", nilIfEmpty(promotion)))

	return h
}

// SeedStores scripts a store search answer (see StoreItem). A negative totalCount means the number of
// stores.
func (h *Harness) SeedStores(stores []map[string]any, totalCount, totalPages, page int) *Harness {
	if totalCount < 0 {
		totalCount = len(stores)
	}

	answer := map[string]any{"totalCount": totalCount, "totalPages": totalPages, "page": page, "stores": orEmpty(stores)}
	h.Transport.On(OperationStoresByCoordinates, Data("storesByCoordinates", answer))

	return h
}

// SeedStore scripts a store detail answer (see StoreDetail), or the unknown-store answer for nil.
func (h *Harness) SeedStore(store map[string]any) *Harness {
	h.Transport.On(OperationStore, Data("storeV2", nilIfEmpty(store)))

	return h
}

// SeedRecipes scripts a recipe search answer (see RecipeSummary). A negative count means the number of
// recipes.
func (h *Harness) SeedRecipes(recipes []map[string]any, count, start int) *Harness {
	if count < 0 {
		count = len(recipes)
	}

	h.Transport.On(OperationSearchRecipes, Data("searchRecipes", map[string]any{keyCount: count, keyStart: start, "items": orEmpty(recipes)}))

	return h
}

// SeedRecipe scripts a recipe detail answer (see RecipeDetail), or the unknown-recipe answer for nil.
func (h *Harness) SeedRecipe(recipe map[string]any) *Harness {
	h.Transport.On(OperationRecipe, Data("recipe", nilIfEmpty(recipe)))

	return h
}

// SeedGraphQLError scripts a GraphQL error answer (HTTP 200, data null) for an operation.
func (h *Harness) SeedGraphQLError(operation, code string) *Harness {
	h.Transport.On(operation, GraphQLError(code))

	return h
}

const (
	keyCount = "count"
	keyStart = "start"
)

func orEmpty(items []map[string]any) []any {
	list := make([]any, 0, len(items))

	for _, item := range items {
		list = append(list, item)
	}

	return list
}

func nilIfEmpty(value map[string]any) any {
	if value == nil {
		return nil
	}

	return value
}
