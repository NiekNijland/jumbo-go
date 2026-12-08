package jumbo

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	canonicalOrigin       = "https://www.jumbo.com"
	maxNumberStringLength = 15
	coordinateDigits      = 6
)

var (
	numericStringPattern = regexp.MustCompile(`^-?\d+(?:\.\d+)?$`)
	hourMinutePattern    = regexp.MustCompile(`^([01][0-9]|2[0-3]):([0-5][0-9])(?::[0-5][0-9](?:\.[0-9]+)?)?Z?$`)
	leadingSpacePattern  = regexp.MustCompile(`^` + whitespaceClass + `+`)
	trailingSpacePattern = regexp.MustCompile(whitespaceClass + `+$`)
)

// whitespaceClass is the whitespace set of trim in every port: U+0009 to U+000D, U+0020, U+0085, U+00A0,
// U+1680, U+2000 to U+200A, U+2028, U+2029, U+202F, U+205F and U+3000.
const whitespaceClass = `[\x{0009}-\x{000D}\x{0020}\x{0085}\x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}]`

// trim removes leading and trailing whitespace of the set above, so also no-break spaces.
func trim(value string) string {
	return trailingSpacePattern.ReplaceAllString(leadingSpacePattern.ReplaceAllString(value, ""), "")
}

// absoluteURL returns https://www.jumbo.com plus a path starting with "/"; https:// URLs are kept;
// anything else is nil.
func absoluteURL(value any) *string {
	text, ok := value.(string)
	if !ok {
		return nil
	}

	switch {
	case strings.HasPrefix(text, "/"):
		full := canonicalOrigin + text

		return &full
	case strings.HasPrefix(text, "https://"):
		return &text
	default:
		return nil
	}
}

// numberFromAny reads a JSON number, or a numeric string, the way the upstream wrote it: an int stays an
// int and a float keeps its literal. A string with a decimal point becomes a float (so "3.00" is 3.0), any
// other digit string an integer. Everything else is nil.
func numberFromAny(value any) *Number {
	if number := optionalNumber(value); number != nil {
		return number
	}

	text, ok := value.(string)
	if !ok || !numericStringPattern.MatchString(text) {
		return nil
	}

	if strings.Contains(text, ".") {
		parsed, err := strconv.ParseFloat(text, 64)
		if err != nil || math.IsInf(parsed, 0) {
			return nil
		}

		number := Number(writeFloat(parsed))

		return &number
	}

	if len(text) > maxNumberStringLength {
		return nil
	}

	parsed, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return nil
	}

	number := Number(strconv.FormatInt(parsed, 10))

	return &number
}

// hourMinute returns the "HH:MM" of an upstream UTC time such as "07:00:00.000Z" (seconds, fraction and
// the Z are dropped), nil for anything else.
func hourMinute(value any) *string {
	text, ok := value.(string)
	if !ok {
		return nil
	}

	match := hourMinutePattern.FindStringSubmatch(text)
	if match == nil {
		return nil
	}

	result := match[1] + ":" + match[2]

	return &result
}

// formatCoordinate formats a coordinate for a variable: "." separator, at most six decimals, no trailing
// zeros, "-0" is "0".
func formatCoordinate(value float64) string {
	text := strconv.FormatFloat(value, 'f', coordinateDigits, 64)
	text = strings.TrimRight(strings.TrimRight(text, "0"), ".")

	if text == "-0" {
		return "0"
	}

	return text
}
