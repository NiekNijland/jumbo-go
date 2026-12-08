//nolint:goconst,mnd // sample data builders
package jumbotest

import (
	"encoding/json"
	"strings"
)

func slug(title string) string {
	return strings.ToLower(strings.ReplaceAll(title, " ", "-"))
}

// CardOptions describe a product card. The zero value is the 2 litre milk used in the examples.
type CardOptions struct {
	// SKU is the sku. Empty means 771364CAN.
	SKU string
	// Title is the title. Empty means "Jumbo Halfvolle Melk 2 L".
	Title string
	// PriceCents is the regular price in cents. Zero means 199.
	PriceCents int
	// PromoPriceCents is the promotional price in cents, when not zero.
	PromoPriceCents int
	// Promotions are raw promotions (see Promotion).
	Promotions []map[string]any
}

// ProductCard builds a raw product as search and batch results return it.
func ProductCard(options CardOptions) map[string]any {
	sku, title, price := options.SKU, options.Title, options.PriceCents

	if sku == "" {
		sku = "771364CAN"
	}

	if title == "" {
		title = "Jumbo Halfvolle Melk 2 L"
	}

	if price == 0 {
		price = 199
	}

	var promoPrice any
	if options.PromoPriceCents != 0 {
		promoPrice = options.PromoPriceCents
	}

	return map[string]any{
		"sku":           sku,
		"title":         title,
		"subtitle":      "2 L",
		"brand":         "Jumbo",
		"link":          "/producten/" + slug(title) + "-" + sku,
		"image":         "https://www.jumbo.com/dam-images/fit-in/360x360/Products/" + sku + ".png",
		"weightMeasure": "ml",
		"netContent":    json.Number("2000.0"),
		"availability":  map[string]any{"isAvailable": true, "reason": nil},
		"price": map[string]any{
			"price":        price,
			"promoPrice":   promoPrice,
			"pricePerUnit": map[string]any{"price": 100, "quantity": "1", "unit": "l"},
		},
		"promotions": orEmpty(options.Promotions),
	}
}

// Promotion builds a raw promotion of a product. Empty arguments mean id 3024022 and tag "10% korting".
func Promotion(id, tag string) map[string]any {
	if id == "" {
		id = "3024022"
	}

	if tag == "" {
		tag = "10% korting"
	}

	return map[string]any{
		"id":    id,
		"tags":  []any{map[string]any{"text": tag}},
		"start": map[string]any{"iso": "2026-12-02T00:01:00+01:00"},
		"end":   map[string]any{"iso": "2026-12-27T23:59:59+01:00"},
	}
}

// ProductDetail builds a raw product as the product query returns it: a card plus EAN, categories,
// ingredients, allergens, a nutrition table, images, manufacturer and quantity limits.
func ProductDetail(options CardOptions) map[string]any {
	detail := ProductCard(options)
	sku, _ := detail["sku"].(string)

	for key, value := range map[string]any{
		"ean":              "8717228611803",
		"rootCategory":     "Zuivel, boter en eieren",
		"categories":       []any{map[string]any{"id": "SG8", "name": "Zuivel, boter en eieren", "path": "/producten/zuivel,-boter-en-eieren/"}},
		"ingredients":      []any{"Halfvolle MELK"},
		"storage":          "Gekoeld bewaren (max. 7°C).",
		"productAllergens": map[string]any{"contains": []any{"melk", "lactose"}, "mayContain": []any{}},
		"nutritionsTable": map[string]any{
			"columns": []any{"Voedingswaarden", "Per 100 g"},
			"rows":    []any{[]any{"Energie", "200.0 kJ"}, []any{"", "48.0 kCal"}},
		},
		"nutriScore":   nil,
		"images":       []any{map[string]any{"image": "https://www.jumbo.com/dam-images/fit-in/720x720/Products/" + sku + "_1.png", "type": "IDShot"}},
		"manufacturer": map[string]any{"address": "Jumbo Supermarkten B.V.", "phone": "0800-0220161", "website": "Jumbo.com"},
		"quantityDetails": map[string]any{
			"maxAmount": json.Number("99.0"), "minAmount": json.Number("1.0"),
			"stepAmount": json.Number("1.0"), "defaultAmount": json.Number("1.0"),
		},
	} {
		detail[key] = value
	}

	return detail
}

// PromotionRuntime builds a period of the promotion tab with one section. Without promotions it holds the
// promotion of PromotionSummary.
func PromotionRuntime(id, title string, promotions ...map[string]any) map[string]any {
	if id == "" {
		id = "actieprijs_20261202-20261208"
	}

	if title == "" {
		title = "Nu in de aanbieding"
	}

	if len(promotions) == 0 {
		promotions = []map[string]any{PromotionSummary("", "")}
	}

	return map[string]any{
		"id":         id,
		"title":      title,
		"shortTitle": "Nu geldig",
		"sections":   []any{map[string]any{"promotions": orEmpty(promotions)}},
	}
}

// PromotionSummary builds a promotion as the promotion tab lists it. Empty arguments mean id 3022915 and
// title "Alle Wapenaer 48+ kaas stukken".
func PromotionSummary(id, title string) map[string]any {
	if id == "" {
		id = "3022915"
	}

	if title == "" {
		title = "Alle Wapenaer 48+ kaas stukken"
	}

	return map[string]any{
		"id":       id,
		"title":    title,
		"subtitle": nil,
		"tags":     []any{map[string]any{"text": "1+1 gratis"}},
		"url":      "/aanbiedingen/alle-wapenaer-48+-kaas-stukken/" + id,
	}
}

// PromotionDetail builds a raw promotion as the promotion query returns it. Without skus it covers
// 771364CAN and 778088ZK.
func PromotionDetail(id string, skus ...string) map[string]any {
	if id == "" {
		id = "3022915"
	}

	if len(skus) == 0 {
		skus = []string{"771364CAN", "778088ZK"}
	}

	products := make([]any, 0, len(skus))
	for _, sku := range skus {
		products = append(products, map[string]any{"sku": sku})
	}

	return map[string]any{
		"id":           id,
		"title":        "Alle Wapenaer 48+ kaas stukken",
		"group":        "Week",
		"isKiesAndMix": false,
		"url":          "/aanbiedingen/alle-wapenaer-48+-kaas-stukken/" + id,
		"start":        map[string]any{"iso": "2026-12-02T00:01:00+01:00"},
		"end":          map[string]any{"iso": "2026-12-08T23:59:59+01:00"},
		"tags":         []any{map[string]any{"text": "1+1 gratis"}},
		"products":     products,
	}
}

// StoreItem builds a raw store as the store search returns it. Opening hours are real UTC
// ("HH:MM:SS.000Z"). Empty arguments mean store 8041, "Jumbo Utrecht Vredenburg" and distance "0.55".
func StoreItem(storeID, name, distance string) map[string]any {
	if storeID == "" {
		storeID = "8041"
	}

	if name == "" {
		name = "Jumbo Utrecht Vredenburg"
	}

	if distance == "" {
		distance = "0.55"
	}

	weekday := map[string]any{"opensAt": "07:00:00.000Z", "closesAt": "19:00:00.000Z"}

	return map[string]any{
		"storeId":    storeID,
		"name":       name,
		"distance":   distance,
		"websiteURL": "https://www.jumbo.com/winkel/utrecht/" + slug(name),
		"location": map[string]any{
			"address":   map[string]any{"street": "Vredenburg", "houseNumber": "9", "city": "UTRECHT", "postalCode": "3511BA"},
			"latitude":  json.Number("52.09271"),
			"longitude": json.Number("5.115"),
		},
		"openingHours": map[string]any{
			"monday": weekday, "tuesday": weekday, "wednesday": weekday, "thursday": weekday, "friday": weekday,
			"saturday":   weekday,
			"sunday":     map[string]any{"opensAt": "09:00:00.000Z", "closesAt": "19:00:00.000Z"},
			"exceptions": []any{},
		},
		"commerce": map[string]any{
			"homeDelivery": map[string]any{"available": false},
			"collection":   map[string]any{"available": false},
			"inStore":      map[string]any{"available": false},
		},
		"facilities": map[string]any{"locationType": "SUPERMARKET"},
	}
}

// StoreDetail builds a raw single store as storeV2 returns it: no distance, plus contact and facilities.
// Empty arguments mean store 4735 and "Jumbo Utrecht Rijnkade".
func StoreDetail(storeID, name string) map[string]any {
	if storeID == "" {
		storeID = "4735"
	}

	if name == "" {
		name = "Jumbo Utrecht Rijnkade"
	}

	store := StoreItem(storeID, name, "")
	delete(store, "distance")
	store["contact"] = map[string]any{"phoneNumber": "0302027460"}
	store["facilities"] = map[string]any{
		"locationType": "SUPERMARKET", "pickUpType": "NONE", "parking": "NO_INFO",
		"pharmacy": false, "selfScan": true, "selfCheckout": false,
	}

	return store
}

// RecipeSummary builds a raw recipe as the recipe search returns it. Empty arguments mean recipe 1001408
// and "Pasta met Coquilles".
func RecipeSummary(id, title string) map[string]any {
	if id == "" {
		id = "1001408"
	}

	if title == "" {
		title = "Pasta met Coquilles"
	}

	return map[string]any{
		"id":                  id,
		"title":               title,
		"time":                20,
		"link":                "/recepten/" + slug(title) + "-" + id,
		"numberOfIngredients": 13,
		"numberOfPersons":     4,
		"calories":            0,
		"course":              "hoofdgerecht",
		"rating":              map[string]any{"count": 0, "value": 0},
	}
}

// RecipeDetail builds a raw recipe with one mapped and one unmapped ingredient. Empty arguments mean
// recipe 1001408 and "Pasta met Coquilles".
func RecipeDetail(id, title string) map[string]any {
	if id == "" {
		id = "1001408"
	}

	if title == "" {
		title = "Pasta met Coquilles"
	}

	linguine := map[string]any{
		"sku": "83575ZK", "title": "Grand'Italia Linguine all'Uovo 500 g",
		"price": map[string]any{"price": 249, "promoPrice": nil},
	}

	return map[string]any{
		"id":              id,
		"title":           title,
		"description":     "Linguine met coquilles",
		"time":            20,
		"course":          "hoofdgerecht",
		"dishType":        "pasta",
		"numberOfPersons": 4,
		"fullImageUrl":    "https://recipe-service.prod.cloud.jumbo.com/recipes/" + id + "/image_560x560",
		"link":            "/recepten/" + slug(title) + "-" + id,
		"instructions":    []any{"Maak de pangrattato.", "Kook de linguine."},
		"cookingTip":      "",
		"kitchenUtensils": []any{},
		"ingredients": []any{
			map[string]any{"quantity": "320 g", "name": "linguine", "product": linguine},
			map[string]any{"quantity": "20 stuks", "name": "coquilles", "product": nil},
		},
	}
}
