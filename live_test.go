//go:build live

package jumbo_test

import (
	"context"
	"errors"
	"os"
	"regexp"
	"sync/atomic"
	"testing"
	"time"

	jumbo "github.com/NiekNijland/jumbo-go"
)

// The live checks are opt-in (JUMBO_LIVE_TESTS=1). They are anonymous and read-only, low volume, and use the
// default honest user agent and the default request spacing. They stop on any block: after the first
// access_denied or connection failure (a reset or stall at the edge counts as a block) the remaining tests
// are skipped instead of trying again or working around it.

const (
	liveSKU        = "771364CAN"
	liveCategoryID = "1460967906576"
	livePause      = 2 * time.Second
	liveTimeout    = 2 * time.Minute
)

var (
	liveBlocked atomic.Bool
	liveSKUForm = regexp.MustCompile(`^[0-9A-Z]{3,}$`)
)

func liveClient(t *testing.T) (*jumbo.Client, context.Context) {
	t.Helper()

	if os.Getenv("JUMBO_LIVE_TESTS") != "1" {
		t.Skip("opt in with JUMBO_LIVE_TESTS=1; live tests only read public Jumbo data, for personal use")
	}

	if liveBlocked.Load() {
		t.Skip("Jumbo blocked, challenged or reset a request earlier in this run; stopping, not working around it")
	}

	client, err := jumbo.New()
	if err != nil {
		t.Fatalf("building the client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), liveTimeout)
	t.Cleanup(cancel)
	t.Cleanup(func() { time.Sleep(livePause) })

	return client, ctx
}

// stopOnBlock ends the whole run when Jumbo blocks, challenges or resets a request.
func stopOnBlock(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		return
	}

	if errors.Is(err, jumbo.ErrAccessDenied) || errors.Is(err, jumbo.ErrConnection) {
		liveBlocked.Store(true)
		t.Fatalf("Jumbo blocked or reset the request, stopping: %v", err)
	}
}

func liveNoError(t *testing.T, err error) {
	t.Helper()

	stopOnBlock(t, err)
	mustNoError(t, err)
}

func TestLiveSearchAndSuggest(t *testing.T) { //nolint:paralleltest // live steps run one after the other
	client, ctx := liveClient(t)

	page, err := client.Products().Search(ctx, searchOptions(t, "melk", jumbo.Limit(5)))
	liveNoError(t, err)

	if page.Count == 0 || len(page.Products) == 0 || !liveSKUForm.MatchString(page.Products[0].SKU) || page.Products[0].PriceCents == nil {
		t.Fatalf("unexpected search page: %d products of %d", len(page.Products), page.Count)
	}

	suggestions, err := client.Products().Suggest(ctx, "mel")
	liveNoError(t, err)

	if len(suggestions) == 0 {
		t.Fatal("expected suggestions")
	}
}

func TestLiveProductDetailAndBatch(t *testing.T) { //nolint:paralleltest // live steps run one after the other
	client, ctx := liveClient(t)

	product, err := client.Products().Get(ctx, liveSKU)
	liveNoError(t, err)

	if product.SKU != liveSKU || product.Title == "" || len(product.Categories) == 0 {
		t.Fatalf("unexpected product %q %q", product.SKU, product.Title)
	}

	many, err := client.Products().Many(ctx, []string{liveSKU})
	liveNoError(t, err)

	if len(many) != 1 || many[0].SKU != liveSKU {
		t.Fatalf("unexpected batch %v", skusOf(many))
	}
}

func TestLiveAnUnknownProductIsNotFound(t *testing.T) { //nolint:paralleltest // live steps run one after the other
	client, ctx := liveClient(t)

	_, err := client.Products().Get(ctx, "0000000XX")
	stopOnBlock(t, err)

	equal(t, expectReason(t, err, jumbo.ReasonNotFound).Message, "Product not found.")
}

func TestLiveCategoriesTreeAndCategoryProducts(t *testing.T) { //nolint:paralleltest // live steps run one after the other
	client, ctx := liveClient(t)

	tree, err := client.Categories().Tree(ctx, 2)
	liveNoError(t, err)

	if len(tree) == 0 || tree[0].Name == "" {
		t.Fatal("expected a category tree")
	}

	page, err := client.Categories().Products(ctx, liveCategoryID, 0, 5)
	liveNoError(t, err)

	if len(page.Products) == 0 {
		t.Fatal("expected category products")
	}
}

func TestLivePromotionsCurrentAndDetail(t *testing.T) { //nolint:paralleltest // live steps run one after the other
	client, ctx := liveClient(t)

	periods, err := client.Promotions().Current(ctx)
	liveNoError(t, err)

	var first *jumbo.PromotionSummary

	for _, period := range periods {
		if len(period.Promotions) > 0 && first == nil {
			first = &period.Promotions[0]
		}
	}

	if first == nil {
		t.Fatal("expected at least one promotion")
	}

	promotion, err := client.Promotions().Get(ctx, first.ID)
	liveNoError(t, err)

	equal(t, promotion.ID, first.ID)
}

func TestLiveStoresNearUtrechtAndDetail(t *testing.T) { //nolint:paralleltest // live steps run one after the other
	client, ctx := liveClient(t)

	page, err := client.Stores().Near(ctx, 52.0919, 5.1229, 0)
	liveNoError(t, err)

	if len(page.Stores) == 0 {
		t.Fatal("expected stores near Utrecht")
	}

	for _, weekday := range []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"} {
		if _, ok := page.Stores[0].OpeningHours.Day(weekday); !ok {
			t.Fatalf("no hours for %s", weekday)
		}
	}

	store, err := client.Stores().Get(ctx, "4735")
	liveNoError(t, err)

	equal(t, store.ID, "4735")
}

func TestLiveRecipesSearchAndDetail(t *testing.T) { //nolint:paralleltest // live steps run one after the other
	client, ctx := liveClient(t)

	page, err := client.Recipes().Search(ctx, "pasta", 0, 3)
	liveNoError(t, err)

	if len(page.Recipes) == 0 {
		t.Fatal("expected recipes")
	}

	recipe, err := client.Recipes().Get(ctx, page.Recipes[0].ID, jumbo.Portions(4))
	liveNoError(t, err)

	if recipe.ID != page.Recipes[0].ID || len(recipe.Ingredients) == 0 {
		t.Fatalf("unexpected recipe %q", recipe.ID)
	}
}
