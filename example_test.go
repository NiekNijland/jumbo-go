package jumbo_test

import (
	"context"
	"fmt"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

type exampleTB struct{}

func (exampleTB) Helper() {}

func (exampleTB) Fatalf(format string, args ...any) { fmt.Printf(format+"\n", args...) }

func ExampleNew() {
	client, err := jumbo.New(jumbo.WithUserAgent("my-app/1.0 (read-only)"), jumbo.WithClientName("my-app"))
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(client.Config().UserAgent)
	// Output: my-app/1.0 (read-only)
}

func ExampleProducts_Search() {
	harness := jumbotest.NewHarness(exampleTB{})
	harness.SeedSearch([]map[string]any{jumbotest.ProductCard(jumbotest.CardOptions{})}, -1, 0)

	options, err := jumbo.NewSearchOptions("melk", jumbo.Limit(5), jumbo.SortBy(jumbo.SortPriceAsc))
	if err != nil {
		fmt.Println(err)

		return
	}

	page, err := harness.Client.Products().Search(context.Background(), options)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(page.Products[0].SKU, page.Products[0].Title, *page.Products[0].PriceCents)
	// Output: 771364CAN Jumbo Halfvolle Melk 2 L 199
}

func ExampleProducts_Get() {
	harness := jumbotest.NewHarness(exampleTB{})
	harness.SeedProduct(nil)

	_, err := harness.Client.Products().Get(context.Background(), "0000000XX")

	reason, _ := jumbo.ReasonOf(err)
	fmt.Println(reason, err)
	// Output: not_found Product not found.
}

func ExampleProducts_Iterate() {
	harness := jumbotest.NewHarness(exampleTB{})
	harness.SeedSearch([]map[string]any{
		jumbotest.ProductCard(jumbotest.CardOptions{SKU: "1AB"}),
		jumbotest.ProductCard(jumbotest.CardOptions{SKU: "2AB"}),
	}, -1, 0)

	options, err := jumbo.NewSearchOptions("melk")
	if err != nil {
		fmt.Println(err)

		return
	}

	products, err := harness.Client.Products().Iterate(context.Background(), options, 1)
	if err != nil {
		fmt.Println(err)

		return
	}

	for product, err := range products {
		if err != nil {
			fmt.Println(err)

			return
		}

		fmt.Println(product.SKU)
	}
	// Output:
	// 1AB
	// 2AB
}

func ExampleStores_Near() {
	harness := jumbotest.NewHarness(exampleTB{})
	harness.SeedStores([]map[string]any{jumbotest.StoreItem("", "", "")}, -1, 1, 0)

	page, err := harness.Client.Stores().Near(context.Background(), 52.0919, 5.1229, 0)
	if err != nil {
		fmt.Println(err)

		return
	}

	monday, _ := page.Stores[0].OpeningHours.Day("monday")
	fmt.Println(page.Stores[0].ID, *monday.OpensAt, *monday.ClosesAt)
	// Output: 8041 08:00 20:00
}

func ExampleRecipes_Get() {
	harness := jumbotest.NewHarness(exampleTB{})
	harness.SeedRecipe(jumbotest.RecipeDetail("", ""))

	recipe, err := harness.Client.Recipes().Get(context.Background(), "1001408", jumbo.Portions(4))
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(recipe.Title, len(recipe.Ingredients))
	// Output: Pasta met Coquilles 2
}

func ExampleCanonicalJSON() {
	number := jumbo.Number("1000.0")

	encoded, err := jumbo.CanonicalJSON(jumbo.UnitPrice{PriceCents: 100, Quantity: ptr("1")})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Print(string(encoded))
	fmt.Println(number)
	// Output:
	// {
	//   "priceCents": 100,
	//   "unit": null,
	//   "quantity": "1"
	// }
	// 1000.0
}

func ExampleReasonOf() {
	_, err := jumbo.New(jumbo.WithClientName("jumbo_app"))

	reason, ok := jumbo.ReasonOf(err)
	fmt.Println(reason, ok)
	// Output: configuration true
}
