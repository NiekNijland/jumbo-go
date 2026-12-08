package jumbo

import (
	"math"
	"regexp"
	"strconv"
	"unicode/utf8"
)

// Bounds of caller input. The page sizes are small on purpose.
const (
	// DefaultLimit is the default page size of a product search and of the products of a category.
	DefaultLimit = 25
	// DefaultRecipeLimit is the default page size of a recipe search.
	DefaultRecipeLimit = 10
	// DefaultTreeDepth is the default depth of the category tree.
	DefaultTreeDepth = 2
	// DefaultIteratePages is the number of pages Products.Iterate reads when maxPages is 0.
	DefaultIteratePages = 5
	// MaxIteratePages is the hard cap of Products.Iterate, whatever the caller passes.
	MaxIteratePages = 20

	maxTerms        = 200
	maxLimit        = 100
	maxRecipeLimit  = 50
	maxPage         = 50
	maxDepth        = 4
	maxPortions     = 50
	maxSkus         = 50
	maxLatitude     = 90
	maxLongitude    = 180
	minPositiveBase = 1
)

var (
	skuPattern      = regexp.MustCompile(`^\d{1,12}[A-Z]{2,5}$`)
	idPattern       = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)
	storeIDPattern  = regexp.MustCompile(`^\d{1,10}$`)
	recipeIDPattern = regexp.MustCompile(`^\d{1,12}$`)
)

// terms validates search terms: valid UTF-8, not blank after trimming, at most 200 characters. It returns
// the trimmed text.
func terms(value string) (string, error) {
	if !utf8.ValidString(value) {
		return "", invalidArgument("The search terms must be valid UTF-8 text.")
	}

	trimmed := trim(value)

	if trimmed == "" {
		return "", invalidArgument("The search terms must not be blank.")
	}

	if utf8.RuneCountInString(trimmed) > maxTerms {
		return "", invalidArgument("The search terms must be at most 200 characters.")
	}

	return trimmed, nil
}

func validateOffset(value int) error {
	if value < 0 {
		return invalidArgument("The offset must be 0 or more.")
	}

	return nil
}

func validateRange(value, minimum, maximum int, what string) error {
	if value < minimum || value > maximum {
		return invalidArgument(what + " must be between " + strconv.Itoa(minimum) + " and " + strconv.Itoa(maximum) + ".")
	}

	return nil
}

func validateLimit(value, maximum int) error {
	return validateRange(value, minPositiveBase, maximum, "The limit")
}

func validateLatitude(value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < -maxLatitude || value > maxLatitude {
		return invalidArgument("The latitude must be between -90 and 90.")
	}

	return nil
}

func validateLongitude(value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < -maxLongitude || value > maxLongitude {
		return invalidArgument("The longitude must be between -180 and 180.")
	}

	return nil
}

func validateSKU(value string) error {
	if !skuPattern.MatchString(value) {
		return invalidArgument("Supply a product sku such as 771364CAN.")
	}

	return nil
}

// validateSKUs checks a list of 1 to 50 distinct valid skus.
func validateSKUs(skus []string) error {
	if len(skus) == 0 || len(skus) > maxSkus {
		return invalidArgument("Supply 1 to 50 product skus.")
	}

	seen := make(map[string]struct{}, len(skus))
	distinct := true

	for _, sku := range skus {
		if err := validateSKU(sku); err != nil {
			return err
		}

		_, duplicate := seen[sku]
		distinct = distinct && !duplicate
		seen[sku] = struct{}{}
	}

	if !distinct {
		return invalidArgument("Product skus must be distinct.")
	}

	return nil
}

func validateCategoryID(value string) error {
	if !idPattern.MatchString(value) {
		return invalidArgument("Supply a category id such as 1460967906576.")
	}

	return nil
}

func validatePromotionID(value string) error {
	if !idPattern.MatchString(value) {
		return invalidArgument("Supply a promotion id such as 3022915.")
	}

	return nil
}

func validateStoreID(value string) error {
	if !storeIDPattern.MatchString(value) {
		return invalidArgument("Supply a store id such as 4735.")
	}

	return nil
}

func validateRecipeID(value string) error {
	if !recipeIDPattern.MatchString(value) {
		return invalidArgument("Supply a recipe id such as 1001408.")
	}

	return nil
}
