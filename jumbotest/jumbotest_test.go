package jumbotest_test

import (
	"context"
	"errors"
	"testing"
	"time"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

func request(body string) jumbo.Request {
	return jumbo.Request{Method: "POST", URL: "https://example.test/api/graphql", Body: []byte(body)}
}

func TestEverySeedHelperFeedsItsResource(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	h := jumbotest.NewHarness(t, jumbo.WithRequestInterval(0))

	h.SeedSearch([]map[string]any{jumbotest.ProductCard(jumbotest.CardOptions{SKU: "1AB"})}, 40, 0)

	options, err := jumbo.NewSearchOptions("x")
	if err != nil {
		t.Fatal(err)
	}

	page, err := h.Client.Products().Search(ctx, options)
	if err != nil || page.Count != 40 {
		t.Fatalf("search: %v %+v", err, page)
	}

	h.SeedSuggestions("melk", "melkpoeder")

	suggestions, err := h.Client.Products().Suggest(ctx, "mel")
	if err != nil || suggestions[1].Query != "melkpoeder" {
		t.Fatalf("suggest: %v %+v", err, suggestions)
	}

	h.SeedProduct(jumbotest.ProductDetail(jumbotest.CardOptions{SKU: "1AB", Title: "Melk"}))

	product, err := h.Client.Products().Get(ctx, "1AB")
	if err != nil || product.Title != "Melk" {
		t.Fatalf("product: %v %+v", err, product)
	}

	h.SeedProduct(nil)

	if _, err = h.Client.Products().Get(ctx, "1AB"); !errors.Is(err, jumbo.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}

	h.SeedProducts(jumbotest.ProductCard(jumbotest.CardOptions{SKU: "2AB"}))

	products, err := h.Client.Products().Many(ctx, []string{"2AB"})
	if err != nil || products[0].SKU != "2AB" {
		t.Fatalf("many: %v %+v", err, products)
	}

	h.SeedCategories(map[string]any{"name": "Zuivel", "seoURL": "/producten/zuivel/", "children": []any{}})

	tree, err := h.Client.Categories().Tree(ctx, 2)
	if err != nil || tree[0].Name != "Zuivel" || *tree[0].Path != "/producten/zuivel/" {
		t.Fatalf("tree: %v %+v", err, tree)
	}
}

func TestTheStoreAndRecipeSeedsWorkAndNilIsNotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	h := jumbotest.NewHarness(t)

	h.SeedStores([]map[string]any{jumbotest.StoreItem("", "", "")}, 25, 3, 1)

	stores, err := h.Client.Stores().Near(ctx, 52, 5, 1)
	if err != nil || stores.TotalCount != 25 || stores.TotalPages != 3 || stores.Page != 1 || stores.Stores[0].ID != "8041" {
		t.Fatalf("stores: %v %+v", err, stores)
	}

	h.SeedStore(nil)

	if _, err = h.Client.Stores().Get(ctx, "1"); !errors.Is(err, jumbo.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}

	h.SeedRecipes([]map[string]any{jumbotest.RecipeSummary("", "")}, 12, 10)

	recipes, err := h.Client.Recipes().Search(ctx, "x", 10, 10)
	if err != nil || recipes.Count != 12 || recipes.Offset != 10 {
		t.Fatalf("recipes: %v %+v", err, recipes)
	}

	h.SeedRecipe(nil)

	if _, err = h.Client.Recipes().Get(ctx, "1"); !errors.Is(err, jumbo.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}

	h.SeedRecipe(jumbotest.RecipeDetail("", ""))
	h.SeedPromotion(jumbotest.PromotionDetail(""))
	h.SeedPromotionTab(jumbotest.PromotionRuntime("", ""))

	recipe, err := h.Client.Recipes().Get(ctx, "1001408")
	if err != nil || recipe.Ingredients[1].Product != nil {
		t.Fatalf("recipe: %v %+v", err, recipe)
	}

	promotion, err := h.Client.Promotions().Get(ctx, "3022915")
	if err != nil || len(promotion.SKUs) != 2 {
		t.Fatalf("promotion: %v %+v", err, promotion)
	}

	periods, err := h.Client.Promotions().Current(ctx)
	if err != nil || len(periods) != 1 {
		t.Fatalf("periods: %v %+v", err, periods)
	}
}

func TestASeededGraphQLErrorSurfacesOnlyTheCode(t *testing.T) {
	t.Parallel()

	h := jumbotest.NewHarness(t).SeedGraphQLError(jumbotest.OperationProduct, "UNAUTHENTICATED")

	_, err := h.Client.Products().Get(context.Background(), "1AB")

	if !errors.Is(err, jumbo.ErrAuthentication) {
		t.Fatalf("expected authentication, got %v", err)
	}

	if err.Error() != "Jumbo requires authentication for this operation (code UNAUTHENTICATED)." {
		t.Fatalf("unexpected message %q", err)
	}
}

func TestAnUnscriptedRequestFailsAsAConnectionErrorInsteadOfReachingTheNetwork(t *testing.T) {
	t.Parallel()

	h := jumbotest.NewHarness(t, jumbo.WithReadAttempts(1))

	_, err := h.Client.Products().Get(context.Background(), "1AB")

	if !errors.Is(err, jumbo.ErrConnection) {
		t.Fatalf("expected a connection error, got %v", err)
	}

	if _, direct := jumbotest.NewFakeTransport().Do(context.Background(), request("{}")); !errors.Is(direct, jumbotest.ErrNoReply) {
		t.Fatalf("expected ErrNoReply, got %v", direct)
	}
}

func TestTheTransportPrefersRoutesThenTheQueueAndSupportsFunctions(t *testing.T) {
	t.Parallel()

	h := jumbotest.NewHarness(t, jumbo.WithRequestInterval(0))
	h.Transport.Queue(jumbotest.Data("product", nil))
	h.Transport.On(jumbotest.OperationProduct, jumbotest.ReplyFunc(func(req jumbo.Request) (jumbo.Response, error) {
		sku, _ := jumbotest.Variables(req)["sku"].(string)
		body := `{"data":{"product":{"sku":"` + sku + `","title":"Via function"}}}`

		return jumbo.NewResponse(200, body).WithHeader("Content-Type", "application/json"), nil
	}))

	product, err := h.Client.Products().Get(context.Background(), "1AB")
	if err != nil || product.Title != "Via function" {
		t.Fatalf("expected the route first: %v %+v", err, product)
	}

	if _, err = h.Client.Products().Get(context.Background(), "2AB"); !errors.Is(err, jumbo.ErrNotFound) {
		t.Fatalf("expected the queue next, got %v", err)
	}

	if len(h.Transport.RequestsFor(jumbotest.OperationProduct)) != 2 || len(h.Transport.Requests()) != 2 || len(h.Transport.RequestsFor("SdkRecipe")) != 0 {
		t.Fatal("unexpected recorded requests")
	}
}

func TestTransportFailuresCanBeScripted(t *testing.T) {
	t.Parallel()

	h := jumbotest.NewHarness(t, jumbo.WithReadAttempts(1))
	h.Transport.On(jumbotest.OperationProduct, jumbotest.Fail(jumbotest.ErrConnection), jumbotest.Fail(jumbo.ErrResponseTooLarge))

	if _, err := h.Client.Products().Get(context.Background(), "1AB"); !errors.Is(err, jumbo.ErrConnection) {
		t.Fatalf("expected a connection error, got %v", err)
	}

	if _, err := h.Client.Products().Get(context.Background(), "1AB"); !errors.Is(err, jumbo.ErrInvalidResponse) {
		t.Fatalf("expected an invalid response, got %v", err)
	}
}

func TestHelpersToleratesNonJSONBodies(t *testing.T) {
	t.Parallel()

	for _, body := range []string{"not json", "[1,2]", `{"query":5}`, ""} {
		req := request(body)

		if jumbotest.Operation(req) != "" || jumbotest.Variables(req) != nil {
			t.Fatalf("expected nothing for %q", body)
		}
	}

	if jumbotest.Payload(request("[1,2]")) != nil {
		t.Fatal("a list is not a payload")
	}

	req := request(`{"query":"query SdkProduct($sku: String!) { x }","variables":{"sku":"1AB"}}`)

	if jumbotest.Operation(req) != "SdkProduct" || jumbotest.Variables(req)["sku"] != "1AB" {
		t.Fatal("expected the operation and variables")
	}
}

func TestHTMLRepliesLookLikeAChallenge(t *testing.T) {
	t.Parallel()

	h := jumbotest.NewHarness(t, jumbo.WithReadAttempts(1))
	h.Transport.On(jumbotest.OperationProduct, jumbotest.HTML(200, "<html>Just a moment</html>"))

	if _, err := h.Client.Products().Get(context.Background(), "1AB"); !errors.Is(err, jumbo.ErrAccessDenied) {
		t.Fatalf("expected access denied, got %v", err)
	}
}

func TestTheFakeClockRecordsSleepsAndAdvancesTime(t *testing.T) {
	t.Parallel()

	clock := jumbotest.NewFakeClockAt(time.Unix(100, 0))

	if err := clock.Sleep(context.Background(), 250*time.Millisecond); err != nil {
		t.Fatal(err)
	}

	clock.Advance(750 * time.Millisecond)

	if sleeps := clock.Sleeps(); len(sleeps) != 1 || sleeps[0] != 250*time.Millisecond {
		t.Fatalf("unexpected sleeps %v", sleeps)
	}

	if !clock.Now().Equal(time.Unix(101, 0)) {
		t.Fatalf("unexpected time %s", clock.Now())
	}

	clock.SetNow(time.Unix(5, 0))

	if clock.Now().Unix() != 5 {
		t.Fatal("SetNow did not apply")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := clock.Sleep(ctx, time.Second); !errors.Is(err, context.Canceled) || len(clock.Sleeps()) != 1 {
		t.Fatalf("expected a cancelled sleep that is not recorded, got %v", err)
	}

	if !jumbotest.NewFakeClock().Now().Equal(jumbotest.DefaultNow) {
		t.Fatal("NewFakeClock must start at DefaultNow")
	}
}

func TestTheFactoriesProduceCompleteRawShapes(t *testing.T) {
	t.Parallel()

	card := jumbotest.ProductCard(jumbotest.CardOptions{})
	detail := jumbotest.ProductDetail(jumbotest.CardOptions{SKU: "1AB", Title: "A B", PromoPriceCents: 100, PriceCents: 150, Promotions: []map[string]any{jumbotest.Promotion("", "")}})

	if card["sku"] != "771364CAN" || detail["link"] != "/producten/a-b-1AB" || detail["ean"] == nil || detail["nutritionsTable"] == nil {
		t.Fatalf("unexpected factory output: %v %v", card["sku"], detail["link"])
	}

	if jumbotest.StoreDetail("", "")["distance"] != nil || jumbotest.StoreItem("", "", "")["distance"] != "0.55" {
		t.Fatal("a store detail has no distance, a store item has one")
	}

	if jumbotest.PromotionSummary("", "")["id"] != "3022915" || jumbotest.RecipeSummary("", "")["id"] != "1001408" {
		t.Fatal("unexpected defaults")
	}
}

func TestTheHarnessReportsAnInvalidConfigurationThroughTheTB(t *testing.T) {
	t.Parallel()

	failure := &recordingTB{}

	jumbotest.NewHarness(failure, jumbo.WithUserAgent(""))

	if !failure.failed {
		t.Fatal("expected a failure")
	}
}

type recordingTB struct{ failed bool }

func (*recordingTB) Helper() {}

func (r *recordingTB) Fatalf(string, ...any) { r.failed = true }
