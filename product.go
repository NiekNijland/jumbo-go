package jumbo

import (
	"github.com/NiekNijland/jumbo-go/internal/jsontree"
)

// ProductSummary is a product as seen in search results, category listings and batch lookups. Prices are
// integer cents exactly as Jumbo sends them. NetContent keeps its upstream number form (1000.0 stays
// 1000.0).
type ProductSummary struct {
	SKU                string             `json:"sku"`
	Title              string             `json:"title"`
	Subtitle           *string            `json:"subtitle"`
	Brand              *string            `json:"brand"`
	URL                *string            `json:"url"`
	ImageURL           *string            `json:"imageUrl"`
	PriceCents         *int               `json:"priceCents"`
	PromoPriceCents    *int               `json:"promoPriceCents"`
	UnitPrice          *UnitPrice         `json:"unitPrice"`
	Available          *bool              `json:"available"`
	AvailabilityReason *string            `json:"availabilityReason"`
	Promotions         []ProductPromotion `json:"promotions"`
	WeightMeasure      *string            `json:"weightMeasure"`
	NetContent         *Number            `json:"netContent"`
}

// UnitPrice is the price per unit in cents (for example 100 cents per litre).
type UnitPrice struct {
	PriceCents int     `json:"priceCents"`
	Unit       *string `json:"unit"`
	Quantity   *string `json:"quantity"`
}

// ProductPromotion is a promotion attached to a product. Multi-buy deals ("1+1 gratis") appear as tags,
// the price stays unchanged. StartsAt and EndsAt are ISO 8601 strings with offset, verbatim.
type ProductPromotion struct {
	ID       string   `json:"id"`
	Tags     []string `json:"tags"`
	StartsAt *string  `json:"startsAt"`
	EndsAt   *string  `json:"endsAt"`
}

// Product is the product detail: the summary fields plus EAN, categories, ingredients, allergens, the
// nutrition table, images and more. The nutrition table is Jumbo's untyped string table.
type Product struct {
	ProductSummary

	EAN          *string           `json:"ean"`
	Categories   []ProductCategory `json:"categories"`
	RootCategory *string           `json:"rootCategory"`
	Ingredients  []string          `json:"ingredients"`
	Allergens    Allergens         `json:"allergens"`
	Storage      *string           `json:"storage"`
	Nutrition    *NutritionTable   `json:"nutrition"`
	NutriScore   *string           `json:"nutriScore"`
	Images       []ProductImage    `json:"images"`
	Manufacturer *Manufacturer     `json:"manufacturer"`
	Quantity     *QuantityLimits   `json:"quantity"`
}

// ProductCategory is a category a product belongs to. The ID is what Categories.Products needs.
type ProductCategory struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Path *string `json:"path"`
}

// Allergens holds the allergen lists as Jumbo sends them: entries are kept verbatim, some carry a leading
// space or capitals.
type Allergens struct {
	Contains   []string `json:"contains"`
	MayContain []string `json:"mayContain"`
}

// NutritionTable is the untyped nutrition table exactly as Jumbo sends it: a header row and string rows.
// Units live inside the strings, the energy row is split over two rows (kJ, kCal), cells can be empty or
// nil and rows can be shorter than the header.
type NutritionTable struct {
	Columns []*string   `json:"columns"`
	Rows    [][]*string `json:"rows"`
}

// ProductImage is one image of a product.
type ProductImage struct {
	URL  string  `json:"url"`
	Type *string `json:"type"`
}

// Manufacturer is the manufacturer contact of a product.
type Manufacturer struct {
	Address *string `json:"address"`
	Phone   *string `json:"phone"`
	Website *string `json:"website"`
}

// QuantityLimits says how many units can be ordered at once. The numbers keep their upstream form (99.0
// stays 99.0).
type QuantityLimits struct {
	Min     *Number `json:"min"`
	Max     *Number `json:"max"`
	Step    *Number `json:"step"`
	Default *Number `json:"default"`
}

// ProductPage is one page of search or category results. Limit is soft upstream, so a page can hold more
// products than asked for; products are de-duplicated by sku (sponsored slots repeat items) and the first
// occurrence wins. Offset is the upstream start (or the requested offset), Limit the requested limit, and
// HasNextPage is Offset + len(Products) < Count.
type ProductPage struct {
	Products    []ProductSummary `json:"products"`
	Count       int              `json:"count"`
	Offset      int              `json:"offset"`
	Limit       int              `json:"limit"`
	HasNextPage bool             `json:"hasNextPage"`
}

// Suggestion is a search suggestion.
type Suggestion struct {
	Query       string  `json:"query"`
	DisplayText *string `json:"displayText"`
}

func parseSummary(data *jsontree.Object) (ProductSummary, error) {
	price, err := section(data, "price")
	if err != nil {
		return ProductSummary{}, err
	}

	availability, err := section(data, "availability")
	if err != nil {
		return ProductSummary{}, err
	}

	sku, err := requiredString(data.Get("sku"))
	if err != nil {
		return ProductSummary{}, err
	}

	title, err := requiredString(data.Get("title"))
	if err != nil {
		return ProductSummary{}, err
	}

	unitPrice, err := parseUnitPrice(price.Get("pricePerUnit"))
	if err != nil {
		return ProductSummary{}, err
	}

	promotions, err := parseProductPromotions(data.Get("promotions"))
	if err != nil {
		return ProductSummary{}, err
	}

	return ProductSummary{
		SKU:                sku,
		Title:              title,
		Subtitle:           optionalString(data.Get("subtitle")),
		Brand:              optionalString(data.Get("brand")),
		URL:                absoluteURL(data.Get("link")),
		ImageURL:           absoluteURL(data.Get("image")),
		PriceCents:         optionalCents(price.Get("price")),
		PromoPriceCents:    optionalCents(price.Get("promoPrice")),
		UnitPrice:          unitPrice,
		Available:          optionalBool(availability.Get("isAvailable")),
		AvailabilityReason: optionalString(availability.Get("reason")),
		Promotions:         promotions,
		WeightMeasure:      optionalString(data.Get("weightMeasure")),
		NetContent:         optionalNumber(data.Get("netContent")),
	}, nil
}

// parseUnitPrice returns nil when there is no unit price object or its price is not a whole number of cents.
func parseUnitPrice(value any) (*UnitPrice, error) {
	if value == nil {
		return nil, nil //nolint:nilnil // nil means upstream sent no unit price
	}

	unit, err := asObject(value)
	if err != nil {
		return nil, err
	}

	price := optionalCents(unit.Get("price"))
	if price == nil {
		return nil, nil //nolint:nilnil // nil means the unit price is unusable
	}

	return &UnitPrice{PriceCents: *price, Unit: optionalString(unit.Get("unit")), Quantity: optionalString(unit.Get("quantity"))}, nil
}

func parseProductPromotions(value any) ([]ProductPromotion, error) {
	items, err := optionalObjects(value)
	if err != nil {
		return nil, err
	}

	promotions := make([]ProductPromotion, 0, len(items))

	for _, item := range items {
		promotion, err := parseProductPromotion(item)
		if err != nil {
			return nil, err
		}

		promotions = append(promotions, promotion)
	}

	return promotions, nil
}

func parseProductPromotion(data *jsontree.Object) (ProductPromotion, error) {
	id, err := requiredString(data.Get("id"))
	if err != nil {
		return ProductPromotion{}, err
	}

	tags, err := tagTexts(data.Get("tags"))
	if err != nil {
		return ProductPromotion{}, err
	}

	start, err := section(data, "start")
	if err != nil {
		return ProductPromotion{}, err
	}

	end, err := section(data, "end")
	if err != nil {
		return ProductPromotion{}, err
	}

	return ProductPromotion{ID: id, Tags: tags, StartsAt: optionalString(start.Get("iso")), EndsAt: optionalString(end.Get("iso"))}, nil
}

// tagTexts returns the text of each tag object, in order.
func tagTexts(value any) ([]string, error) {
	tags, err := optionalObjects(value)
	if err != nil {
		return nil, err
	}

	texts := make([]string, 0, len(tags))

	for _, tag := range tags {
		if text, ok := tag.Get("text").(string); ok {
			texts = append(texts, text)
		}
	}

	return texts, nil
}

func parseProduct(data *jsontree.Object) (Product, error) {
	summary, err := parseSummary(data)
	if err != nil {
		return Product{}, err
	}

	categories, err := parseCategories(data.Get("categories"))
	if err != nil {
		return Product{}, err
	}

	allergens, err := parseAllergens(data.Get("productAllergens"))
	if err != nil {
		return Product{}, err
	}

	images, err := parseImages(data.Get("images"))
	if err != nil {
		return Product{}, err
	}

	score, err := section(data, "nutriScore")
	if err != nil {
		return Product{}, err
	}

	manufacturer, err := parseManufacturer(data.Get("manufacturer"))
	if err != nil {
		return Product{}, err
	}

	quantity, err := parseQuantity(data.Get("quantityDetails"))
	if err != nil {
		return Product{}, err
	}

	return Product{
		ProductSummary: summary,
		EAN:            optionalString(data.Get("ean")),
		Categories:     categories,
		RootCategory:   optionalString(data.Get("rootCategory")),
		Ingredients:    optionalStrings(data.Get("ingredients")),
		Allergens:      allergens,
		Storage:        optionalString(data.Get("storage")),
		Nutrition:      parseNutrition(data.Get("nutritionsTable")),
		NutriScore:     optionalString(score.Get("value")),
		Images:         images,
		Manufacturer:   manufacturer,
		Quantity:       quantity,
	}, nil
}

func parseCategories(value any) ([]ProductCategory, error) {
	items, err := optionalObjects(value)
	if err != nil {
		return nil, err
	}

	categories := make([]ProductCategory, 0, len(items))

	for _, item := range items {
		id, err := requiredString(item.Get("id"))
		if err != nil {
			return nil, err
		}

		name, err := requiredString(item.Get("name"))
		if err != nil {
			return nil, err
		}

		categories = append(categories, ProductCategory{ID: id, Name: name, Path: optionalString(item.Get("path"))})
	}

	return categories, nil
}

func parseAllergens(value any) (Allergens, error) {
	data, err := asObjectOrAbsent(value)
	if err != nil {
		return Allergens{}, err
	}

	return Allergens{Contains: optionalStrings(data.Get("contains")), MayContain: optionalStrings(data.Get("mayContain"))}, nil
}

// asObjectOrAbsent reads an optional object strictly: nil is an empty object, anything else must be one.
func asObjectOrAbsent(value any) (*jsontree.Object, error) {
	if value == nil {
		return jsontree.NewObject(), nil
	}

	return asObject(value)
}

func parseImages(value any) ([]ProductImage, error) {
	items, err := optionalObjects(value)
	if err != nil {
		return nil, err
	}

	images := make([]ProductImage, 0, len(items))

	for _, item := range items {
		if url := absoluteURL(item.Get("image")); url != nil {
			images = append(images, ProductImage{URL: *url, Type: optionalString(item.Get("type"))})
		}
	}

	return images, nil
}

func parseManufacturer(value any) (*Manufacturer, error) {
	if value == nil {
		return nil, nil //nolint:nilnil // nil means upstream sent no manufacturer
	}

	data, err := asObject(value)
	if err != nil {
		return nil, err
	}

	return &Manufacturer{
		Address: optionalString(data.Get("address")),
		Phone:   optionalString(data.Get("phone")),
		Website: optionalString(data.Get("website")),
	}, nil
}

func parseQuantity(value any) (*QuantityLimits, error) {
	if value == nil {
		return nil, nil //nolint:nilnil // nil means upstream sent no quantity details
	}

	data, err := asObject(value)
	if err != nil {
		return nil, err
	}

	return &QuantityLimits{
		Min:     optionalNumber(data.Get("minAmount")),
		Max:     optionalNumber(data.Get("maxAmount")),
		Step:    optionalNumber(data.Get("stepAmount")),
		Default: optionalNumber(data.Get("defaultAmount")),
	}, nil
}

// parseNutrition returns nil when the table is absent or is not a header list plus a list of cell lists
// of strings and nulls.
func parseNutrition(value any) *NutritionTable {
	table, ok := value.(*jsontree.Object)
	if !ok {
		return nil
	}

	columns, ok := cells(table.Get("columns"))
	if !ok {
		return nil
	}

	list, ok := table.Get("rows").([]any)
	if !ok {
		return nil
	}

	rows := make([][]*string, 0, len(list))

	for _, item := range list {
		row, ok := cells(item)
		if !ok {
			return nil
		}

		rows = append(rows, row)
	}

	return &NutritionTable{Columns: columns, Rows: rows}
}

// cells reads a list of strings and nulls.
func cells(value any) ([]*string, bool) {
	list, ok := value.([]any)
	if !ok {
		return nil, false
	}

	result := make([]*string, 0, len(list))

	for _, item := range list {
		switch typed := item.(type) {
		case nil:
			result = append(result, nil)
		case string:
			result = append(result, &typed)
		default:
			return nil, false
		}
	}

	return result, true
}

func parsePage(search *jsontree.Object, requestedOffset, requestedLimit int) (ProductPage, error) {
	items, err := optionalObjects(search.Get("products"))
	if err != nil {
		return ProductPage{}, err
	}

	products := make([]ProductSummary, 0, len(items))
	seen := make(map[string]struct{}, len(items))

	for _, item := range items {
		summary, err := parseSummary(item)
		if err != nil {
			return ProductPage{}, err
		}

		if _, duplicate := seen[summary.SKU]; duplicate {
			continue
		}

		seen[summary.SKU] = struct{}{}

		products = append(products, summary)
	}

	count, err := requiredCount(search.Get("count"))
	if err != nil {
		return ProductPage{}, err
	}

	offset := requestedOffset
	if start := optionalInteger(search.Get("start")); start != nil {
		offset = *start
	}

	return ProductPage{
		Products:    products,
		Count:       count,
		Offset:      offset,
		Limit:       requestedLimit,
		HasNextPage: offset+len(products) < count,
	}, nil
}

func parseSuggestion(data *jsontree.Object) (Suggestion, error) {
	query, err := requiredString(data.Get("query"))
	if err != nil {
		return Suggestion{}, err
	}

	return Suggestion{Query: query, DisplayText: optionalString(data.Get("displayText"))}, nil
}
