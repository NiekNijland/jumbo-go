package jumbo

import (
	"context"
	"time"

	"github.com/NiekNijland/jumbo-go/internal/jsontree"
)

// FormatCoordinate exposes formatCoordinate for tests.
func FormatCoordinate(value float64) string { return formatCoordinate(value) }

// WriteFloat exposes writeFloat for tests.
func WriteFloat(value float64) string { return writeFloat(value) }

// UnescapeLineSeparators exposes unescapeLineSeparators for tests.
func UnescapeLineSeparators(encoded []byte) []byte { return unescapeLineSeparators(encoded) }

// AmsterdamOffsetAt exposes amsterdamOffsetAt for tests.
func AmsterdamOffsetAt(unix int64) int64 { return amsterdamOffsetAt(unix) }

// AmsterdamDateAt exposes amsterdamDateAt for tests.
func AmsterdamDateAt(instant time.Time) string { return amsterdamDateAt(instant) }

// NextWeekday exposes nextWeekday for tests.
func NextWeekday(date string, isoWeekdayWanted int) string {
	return nextWeekday(date, isoWeekdayWanted)
}

// AmsterdamLocalHourMinute exposes amsterdamLocalHourMinute for tests.
func AmsterdamLocalHourMinute(date, utcHourMinute string) string {
	return amsterdamLocalHourMinute(date, utcHourMinute)
}

// LastSunday exposes lastSunday for tests.
func LastSunday(year, month int) int { return lastSunday(year, month) }

// DaysFromCivil exposes daysFromCivil for tests.
func DaysFromCivil(year, month, day int) int64 { return daysFromCivil(year, month, day) }

// CivilFromDays exposes civilFromDays for tests.
func CivilFromDays(days int64) [3]int {
	date := civilFromDays(days)

	return [3]int{date.year, date.month, date.day}
}

// HourMinute exposes hourMinute for tests.
func HourMinute(value any) *string { return hourMinute(value) }

// AbsoluteURL exposes absoluteURL for tests.
func AbsoluteURL(value any) *string { return absoluteURL(value) }

// Trim exposes trim for tests.
func Trim(value string) string { return trim(value) }

// Documents exposes the eleven documents by operation name for tests.
func Documents() map[string]string {
	return map[string]string{
		"SdkSearchProducts":      documentSearchProducts,
		"SdkSearchSuggestions":   documentSearchSuggestions,
		"SdkProduct":             documentProduct,
		"SdkProducts":            documentProducts,
		"SdkCategoriesTree":      documentCategoriesTree,
		"SdkPromotionTab":        documentPromotionTab,
		"SdkPromotion":           documentPromotion,
		"SdkStoresByCoordinates": documentStoresByCoordinates,
		"SdkStore":               documentStore,
		"SdkSearchRecipes":       documentSearchRecipes,
		"SdkRecipe":              documentRecipe,
	}
}

// RawQuery runs a document through the exchanger of the client and returns the data object.
func RawQuery(ctx context.Context, client *Client, document string, variables ...[2]any) (*jsontree.Object, error) {
	vars := make(object, 0, len(variables))

	for _, pair := range variables {
		key, _ := pair[0].(string)
		vars = append(vars, member{key: key, value: pair[1]})
	}

	return client.http.query(ctx, document, vars)
}

// NumberFromAny exposes numberFromAny for tests; floats are given as jsontree numbers.
func NumberFromAny(value any) *Number { return numberFromAny(value) }

// TreeNumber builds the generic decoder's number literal.
func TreeNumber(literal string) any { return jsontree.Number(literal) }

// ParseJSONValue exposes the generic decoder for fuzzing.
func ParseJSONValue(src string) (any, error) { return jsontree.Parse(src, jsontree.MaxDepth) }
