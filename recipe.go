package jumbo

import (
	"github.com/NiekNijland/jumbo-go/internal/jsontree"
)

// RecipePage is one page of recipe search results.
type RecipePage struct {
	Recipes []RecipeSummary `json:"recipes"`
	Count   int             `json:"count"`
	Offset  int             `json:"offset"`
	Limit   int             `json:"limit"`
}

// RecipeSummary is a recipe as listed in a search. Calories are 0 for the recipes sampled: do not rely on
// them.
type RecipeSummary struct {
	ID                  string  `json:"id"`
	Title               string  `json:"title"`
	Minutes             *int    `json:"minutes"`
	URL                 *string `json:"url"`
	NumberOfIngredients *int    `json:"numberOfIngredients"`
	NumberOfPersons     *int    `json:"numberOfPersons"`
	Calories            *Number `json:"calories"`
	Course              *string `json:"course"`
	RatingValue         *Number `json:"ratingValue"`
	RatingCount         *int    `json:"ratingCount"`
}

// Recipe is the recipe detail. The recipe nutrition values are not exposed: they are all zero for the
// recipes sampled. Utensils holds the names of the kitchen utensils.
type Recipe struct {
	ID              string             `json:"id"`
	Title           string             `json:"title"`
	Description     *string            `json:"description"`
	Minutes         *int               `json:"minutes"`
	Course          *string            `json:"course"`
	DishType        *string            `json:"dishType"`
	NumberOfPersons *int               `json:"numberOfPersons"`
	ImageURL        *string            `json:"imageUrl"`
	URL             *string            `json:"url"`
	Steps           []string           `json:"steps"`
	Tip             *string            `json:"tip"`
	Utensils        []string           `json:"utensils"`
	Ingredients     []RecipeIngredient `json:"ingredients"`
}

// RecipeIngredient is a recipe ingredient. Quantity is a display string ("320 g", "1 klontje"), not a
// number plus unit, and both strings are kept verbatim (names can carry a trailing space). Product is nil
// for ingredients Jumbo cannot map to a product.
type RecipeIngredient struct {
	Quantity *string        `json:"quantity"`
	Name     string         `json:"name"`
	Product  *RecipeProduct `json:"product"`
}

// RecipeProduct is the purchasable product Jumbo maps a recipe ingredient to.
type RecipeProduct struct {
	SKU             string  `json:"sku"`
	Title           *string `json:"title"`
	PriceCents      *int    `json:"priceCents"`
	PromoPriceCents *int    `json:"promoPriceCents"`
}

func parseRecipePage(search *jsontree.Object, requestedOffset, requestedLimit int) (RecipePage, error) {
	items, err := optionalObjects(search.Get("items"))
	if err != nil {
		return RecipePage{}, err
	}

	recipes := make([]RecipeSummary, 0, len(items))

	for _, item := range items {
		summary, err := parseRecipeSummary(item)
		if err != nil {
			return RecipePage{}, err
		}

		recipes = append(recipes, summary)
	}

	count, err := requiredCount(search.Get("count"))
	if err != nil {
		return RecipePage{}, err
	}

	offset := requestedOffset
	if start := optionalInteger(search.Get("start")); start != nil {
		offset = *start
	}

	return RecipePage{Recipes: recipes, Count: count, Offset: offset, Limit: requestedLimit}, nil
}

func parseRecipeSummary(data *jsontree.Object) (RecipeSummary, error) {
	rating, err := section(data, "rating")
	if err != nil {
		return RecipeSummary{}, err
	}

	id, err := requiredString(data.Get("id"))
	if err != nil {
		return RecipeSummary{}, err
	}

	title, err := requiredString(data.Get("title"))
	if err != nil {
		return RecipeSummary{}, err
	}

	return RecipeSummary{
		ID:                  id,
		Title:               title,
		Minutes:             optionalInteger(data.Get("time")),
		URL:                 absoluteURL(data.Get("link")),
		NumberOfIngredients: optionalInteger(data.Get("numberOfIngredients")),
		NumberOfPersons:     optionalInteger(data.Get("numberOfPersons")),
		Calories:            optionalNumber(data.Get("calories")),
		Course:              optionalString(data.Get("course")),
		RatingValue:         optionalNumber(rating.Get("value")),
		RatingCount:         optionalInteger(rating.Get("count")),
	}, nil
}

func parseRecipe(data *jsontree.Object) (Recipe, error) {
	utensils, err := parseUtensils(data.Get("kitchenUtensils"))
	if err != nil {
		return Recipe{}, err
	}

	id, err := requiredString(data.Get("id"))
	if err != nil {
		return Recipe{}, err
	}

	title, err := requiredString(data.Get("title"))
	if err != nil {
		return Recipe{}, err
	}

	ingredients, err := parseIngredients(data.Get("ingredients"))
	if err != nil {
		return Recipe{}, err
	}

	return Recipe{
		ID:              id,
		Title:           title,
		Description:     optionalString(data.Get("description")),
		Minutes:         optionalInteger(data.Get("time")),
		Course:          optionalString(data.Get("course")),
		DishType:        optionalString(data.Get("dishType")),
		NumberOfPersons: optionalInteger(data.Get("numberOfPersons")),
		ImageURL:        absoluteURL(data.Get("fullImageUrl")),
		URL:             absoluteURL(data.Get("link")),
		Steps:           optionalStrings(data.Get("instructions")),
		Tip:             optionalString(data.Get("cookingTip")),
		Utensils:        utensils,
		Ingredients:     ingredients,
	}, nil
}

func parseUtensils(value any) ([]string, error) {
	items, err := optionalObjects(value)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(items))

	for _, item := range items {
		if name, ok := item.Get("name").(string); ok {
			names = append(names, name)
		}
	}

	return names, nil
}

func parseIngredients(value any) ([]RecipeIngredient, error) {
	items, err := optionalObjects(value)
	if err != nil {
		return nil, err
	}

	ingredients := make([]RecipeIngredient, 0, len(items))

	for _, item := range items {
		name, err := requiredString(item.Get("name"))
		if err != nil {
			return nil, err
		}

		product, err := parseRecipeProduct(item.Get("product"))
		if err != nil {
			return nil, err
		}

		ingredients = append(ingredients, RecipeIngredient{Quantity: optionalString(item.Get("quantity")), Name: name, Product: product})
	}

	return ingredients, nil
}

func parseRecipeProduct(value any) (*RecipeProduct, error) {
	if value == nil {
		return nil, nil //nolint:nilnil // nil means upstream could not map the ingredient to a product
	}

	data, err := asObject(value)
	if err != nil {
		return nil, err
	}

	price, err := section(data, "price")
	if err != nil {
		return nil, err
	}

	sku, err := requiredString(data.Get("sku"))
	if err != nil {
		return nil, err
	}

	return &RecipeProduct{
		SKU:             sku,
		Title:           optionalString(data.Get("title")),
		PriceCents:      optionalCents(price.Get("price")),
		PromoPriceCents: optionalCents(price.Get("promoPrice")),
	}, nil
}
