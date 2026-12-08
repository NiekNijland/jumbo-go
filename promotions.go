package jumbo

import (
	"context"
	"regexp"
	"strconv"
	"time"

	"github.com/NiekNijland/jumbo-go/internal/jsontree"
)

const promotionTabID = "actieprijs"

var periodSuffixPattern = regexp.MustCompile(`_([0-9]{4})([0-9]{2})([0-9]{2})-([0-9]{4})([0-9]{2})([0-9]{2})$`)

// Promotions reads the curated promotion tab and promotion detail. The tab is a selection, not the
// complete promo catalogue; search with OnlyPromotions to find promoted products.
type Promotions struct {
	http *exchanger
}

// PromotionPeriod is a runtime of the curated "actieprijs" promotion tab (Jumbo's promo weeks run
// Wednesday to Tuesday). StartsOn and EndsOn (YYYY-MM-DD) come from the id suffix _YYYYMMDD-YYYYMMDD when
// both are real calendar dates, else both are nil. Promotions holds all sections, flattened in order.
type PromotionPeriod struct {
	ID         string             `json:"id"`
	Title      *string            `json:"title"`
	ShortTitle *string            `json:"shortTitle"`
	StartsOn   *string            `json:"startsOn"`
	EndsOn     *string            `json:"endsOn"`
	Promotions []PromotionSummary `json:"promotions"`
}

// PromotionSummary is a promotion as listed in a promotion period. The skus come from Promotions.Get.
type PromotionSummary struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Subtitle *string  `json:"subtitle"`
	Tags     []string `json:"tags"`
	URL      *string  `json:"url"`
}

// Promotion is the promotion detail with the skus of the products it covers (fetch them with
// Products.Many for prices). StartsAt and EndsAt are ISO 8601 strings with offset, verbatim.
type Promotion struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Group        *string  `json:"group"`
	IsKiesAndMix *bool    `json:"isKiesAndMix"`
	StartsAt     *string  `json:"startsAt"`
	EndsAt       *string  `json:"endsAt"`
	Tags         []string `json:"tags"`
	SKUs         []string `json:"skus"`
	URL          *string  `json:"url"`
}

// Current returns the running and upcoming periods of the "actieprijs" tab.
func (p Promotions) Current(ctx context.Context) ([]PromotionPeriod, error) {
	data, err := p.http.query(ctx, documentPromotionTab, object{{"id", promotionTabID}})
	if err != nil {
		return nil, err
	}

	tab, err := asObject(data.Get("promotionTab"))
	if err != nil {
		return nil, err
	}

	runtimes, err := optionalObjects(tab.Get("runtimes"))
	if err != nil {
		return nil, err
	}

	periods := make([]PromotionPeriod, 0, len(runtimes))

	for _, runtime := range runtimes {
		period, err := parsePeriod(runtime)
		if err != nil {
			return nil, err
		}

		periods = append(periods, period)
	}

	return periods, nil
}

func parsePeriod(data *jsontree.Object) (PromotionPeriod, error) {
	id, err := requiredString(data.Get("id"))
	if err != nil {
		return PromotionPeriod{}, err
	}

	sections, err := optionalObjects(data.Get("sections"))
	if err != nil {
		return PromotionPeriod{}, err
	}

	promotions := []PromotionSummary{}

	for _, section := range sections {
		items, err := optionalObjects(section.Get("promotions"))
		if err != nil {
			return PromotionPeriod{}, err
		}

		for _, item := range items {
			summary, err := parsePromotionSummary(item)
			if err != nil {
				return PromotionPeriod{}, err
			}

			promotions = append(promotions, summary)
		}
	}

	dates := periodDates(id)

	return PromotionPeriod{
		ID:         id,
		Title:      optionalString(data.Get("title")),
		ShortTitle: optionalString(data.Get("shortTitle")),
		StartsOn:   dates.start,
		EndsOn:     dates.end,
		Promotions: promotions,
	}, nil
}

// periodDates reads the dates from an id suffix _YYYYMMDD-YYYYMMDD when both are real calendar dates.
func periodDates(id string) periodRange {
	match := periodSuffixPattern.FindStringSubmatch(id)
	if match == nil {
		return periodRange{}
	}

	start, ok := calendarDate(match[1], match[2], match[3])
	if !ok {
		return periodRange{}
	}

	end, ok := calendarDate(match[4], match[5], match[6])
	if !ok {
		return periodRange{}
	}

	return periodRange{start: &start, end: &end}
}

// periodRange is the first and last day of a promotion period, both nil when the id has no valid dates.
type periodRange struct {
	start, end *string
}

func calendarDate(yearText, monthText, dayText string) (string, bool) {
	year, _ := strconv.Atoi(yearText)
	month, _ := strconv.Atoi(monthText)
	day, _ := strconv.Atoi(dayText)

	if year < 1 {
		return "", false
	}

	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if date.Year() != year || int(date.Month()) != month || date.Day() != day {
		return "", false
	}

	return yearText + "-" + monthText + "-" + dayText, true
}

func parsePromotionSummary(data *jsontree.Object) (PromotionSummary, error) {
	id, err := requiredString(data.Get("id"))
	if err != nil {
		return PromotionSummary{}, err
	}

	title, err := requiredString(data.Get("title"))
	if err != nil {
		return PromotionSummary{}, err
	}

	tags, err := tagTexts(data.Get("tags"))
	if err != nil {
		return PromotionSummary{}, err
	}

	return PromotionSummary{
		ID:       id,
		Title:    title,
		Subtitle: optionalString(data.Get("subtitle")),
		Tags:     tags,
		URL:      absoluteURL(data.Get("url")),
	}, nil
}

func parsePromotion(data *jsontree.Object) (Promotion, error) {
	id, err := requiredString(data.Get("id"))
	if err != nil {
		return Promotion{}, err
	}

	title, err := requiredString(data.Get("title"))
	if err != nil {
		return Promotion{}, err
	}

	products, err := optionalObjects(data.Get("products"))
	if err != nil {
		return Promotion{}, err
	}

	skus := make([]string, 0, len(products))

	for _, product := range products {
		if sku, ok := product.Get("sku").(string); ok {
			skus = append(skus, sku)
		}
	}

	tags, err := tagTexts(data.Get("tags"))
	if err != nil {
		return Promotion{}, err
	}

	start, err := section(data, "start")
	if err != nil {
		return Promotion{}, err
	}

	end, err := section(data, "end")
	if err != nil {
		return Promotion{}, err
	}

	return Promotion{
		ID:           id,
		Title:        title,
		Group:        optionalString(data.Get("group")),
		IsKiesAndMix: optionalBool(data.Get("isKiesAndMix")),
		StartsAt:     optionalString(start.Get("iso")),
		EndsAt:       optionalString(end.Get("iso")),
		Tags:         tags,
		SKUs:         skus,
		URL:          absoluteURL(data.Get("url")),
	}, nil
}

// Get returns one promotion with the skus it covers; an unknown id is ReasonNotFound.
func (p Promotions) Get(ctx context.Context, id string) (Promotion, error) {
	if err := validatePromotionID(id); err != nil {
		return Promotion{}, err
	}

	data, err := p.http.query(ctx, documentPromotion, object{{"id", id}})
	if err != nil {
		return Promotion{}, err
	}

	value, err := presentValue(data, "promotion", "Promotion not found.")
	if err != nil {
		return Promotion{}, err
	}

	promotion, err := asObject(value)
	if err != nil {
		return Promotion{}, err
	}

	return parsePromotion(promotion)
}
