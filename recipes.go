package jumbo

import "context"

// Recipes reads recipe search and detail. Jumbo maps the ingredients to purchasable products (sku and
// price).
type Recipes struct {
	http *exchanger
}

// RecipeOption changes a recipe request.
type RecipeOption func(*recipeSettings)

type recipeSettings struct {
	portions    int
	hasPortions bool
}

// Portions rescales the recipe to this many persons, 1 to 50.
func Portions(portions int) RecipeOption {
	return func(s *recipeSettings) {
		s.portions = portions
		s.hasPortions = true
	}
}

// Search searches recipes. The limit is 1 to 50; DefaultRecipeLimit is 10.
func (r Recipes) Search(ctx context.Context, query string, offset, limit int) (RecipePage, error) {
	trimmed, err := terms(query)
	if err != nil {
		return RecipePage{}, err
	}

	if err := validateOffset(offset); err != nil {
		return RecipePage{}, err
	}

	if err := validateLimit(limit, maxRecipeLimit); err != nil {
		return RecipePage{}, err
	}

	input := object{{keySearchTerms, trimmed}, {keyOffSet, offset}, {keyLimit, limit}}

	data, err := r.http.query(ctx, documentSearchRecipes, object{{keyInput, input}})
	if err != nil {
		return RecipePage{}, err
	}

	search, err := asObject(data.Get("searchRecipes"))
	if err != nil {
		return RecipePage{}, err
	}

	return parseRecipePage(search, offset, limit)
}

// Get returns one recipe, rescaled when Portions is given; an unknown id is ReasonNotFound.
func (r Recipes) Get(ctx context.Context, id string, opts ...RecipeOption) (Recipe, error) {
	var chosen recipeSettings

	for _, opt := range opts {
		opt(&chosen)
	}

	if err := validateRecipeID(id); err != nil {
		return Recipe{}, err
	}

	variables := object{{"id", id}}

	if chosen.hasPortions {
		if err := validateRange(chosen.portions, 1, maxPortions, "The portions"); err != nil {
			return Recipe{}, err
		}

		variables = append(variables, member{"portions", chosen.portions})
	}

	data, err := r.http.query(ctx, documentRecipe, variables)
	if err != nil {
		return Recipe{}, err
	}

	value, err := presentValue(data, "recipe", "Recipe not found.")
	if err != nil {
		return Recipe{}, err
	}

	recipe, err := asObject(value)
	if err != nil {
		return Recipe{}, err
	}

	return parseRecipe(recipe)
}
