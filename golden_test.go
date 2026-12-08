package jumbo_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

func assertGolden(t *testing.T, name string, value any) {
	t.Helper()

	actual, err := jumbo.CanonicalJSON(value)
	if err != nil {
		t.Fatalf("encoding %s: %v", name, err)
	}

	path := filepath.Join("golden", name)

	if os.Getenv("JUMBO_UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, actual, 0o600); err != nil {
			t.Fatalf("writing golden %s: %v", name, err)
		}

		return
	}

	expected, err := os.ReadFile(path) //nolint:gosec // golden path
	if err != nil {
		t.Fatalf("reading golden %s: %v", name, err)
	}

	if !bytes.Equal(expected, actual) {
		t.Errorf("golden %s differs from the implementation output:\n%s", name, actual)
	}
}

func TestGoldenFiles(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	cases := []struct {
		golden    string
		operation string
		fixture   string
		call      func(client *jumbo.Client) (any, error)
	}{
		{"product-page.json", jumbotest.OperationSearchProducts, "search-keyword.json", func(c *jumbo.Client) (any, error) {
			options, err := jumbo.NewSearchOptions("melk", jumbo.Offset(0), jumbo.Limit(4))
			if err != nil {
				return nil, err
			}

			return c.Products().Search(ctx, options)
		}},
		{"product.json", jumbotest.OperationProduct, "product-milk.json", func(c *jumbo.Client) (any, error) {
			return c.Products().Get(ctx, "771364CAN")
		}},
		{"products-many.json", jumbotest.OperationProducts, "products-batch.json", func(c *jumbo.Client) (any, error) {
			return c.Products().Many(ctx, []string{"778088ZK", "0000000XX", "429024KGR", "771364CAN"})
		}},
		{"suggestions.json", jumbotest.OperationSearchSuggestions, "suggestions.json", func(c *jumbo.Client) (any, error) {
			return c.Products().Suggest(ctx, "mel")
		}},
		{"categories-tree.json", jumbotest.OperationCategoriesTree, "categories-tree.json", func(c *jumbo.Client) (any, error) {
			return c.Categories().Tree(ctx, 4)
		}},
		{"category-products.json", jumbotest.OperationSearchProducts, "search-category.json", func(c *jumbo.Client) (any, error) {
			return c.Categories().Products(ctx, "1460967906576", 0, 3)
		}},
		{"promotions-current.json", jumbotest.OperationPromotionTab, "promotion-tab.json", func(c *jumbo.Client) (any, error) {
			return c.Promotions().Current(ctx)
		}},
		{"promotion.json", jumbotest.OperationPromotion, "promotion-detail.json", func(c *jumbo.Client) (any, error) {
			return c.Promotions().Get(ctx, "3022915")
		}},
		{"stores-near.json", jumbotest.OperationStoresByCoordinates, "stores-near-page0.json", func(c *jumbo.Client) (any, error) {
			return c.Stores().Near(ctx, 52.0919, 5.1229, 0)
		}},
		{"store.json", jumbotest.OperationStore, "store-detail.json", func(c *jumbo.Client) (any, error) {
			return c.Stores().Get(ctx, "4735")
		}},
		{"recipes-search.json", jumbotest.OperationSearchRecipes, "recipes-search.json", func(c *jumbo.Client) (any, error) {
			return c.Recipes().Search(ctx, "pasta", 0, 3)
		}},
		{"recipe.json", jumbotest.OperationRecipe, "recipe-detail.json", func(c *jumbo.Client) (any, error) {
			return c.Recipes().Get(ctx, "1001408", jumbo.Portions(4))
		}},
	}

	for _, tc := range cases {
		t.Run(tc.golden, func(t *testing.T) {
			t.Parallel()

			h := fixtureHarness(t, tc.operation, tc.fixture)

			value, err := tc.call(h.Client)
			mustNoError(t, err)

			assertGolden(t, tc.golden, value)
		})
	}
}
