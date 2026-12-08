package jumbo_test

import (
	"encoding/json"
	"testing"
	"time"

	jumbo "github.com/NiekNijland/jumbo-go"
)

func TestAbsoluteURL(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"/producten/x-1AB":                              "https://www.jumbo.com/producten/x-1AB",
		"https://www.jumbo.com/dam-images/a.png":        "https://www.jumbo.com/dam-images/a.png",
		"https://recipe-service.prod.cloud.jumbo.com/a": "https://recipe-service.prod.cloud.jumbo.com/a",
		"//evil.example/x":                              "https://www.jumbo.com//evil.example/x",
	}

	for input, want := range cases {
		equal(t, deref(t, jumbo.AbsoluteURL(input)), want)
	}

	for _, value := range []any{nil, 5, []any{}, "http://www.jumbo.com/x", "producten/x", ""} {
		if got := jumbo.AbsoluteURL(value); got != nil {
			t.Fatalf("expected nil for %#v, got %q", value, *got)
		}
	}
}

func TestTrimRemovesUnicodeWhitespaceOnlyAtTheEdges(t *testing.T) {
	t.Parallel()

	equal(t, jumbo.Trim("\u00A0 a  b \u2003\n"), "a  b")
	equal(t, jumbo.Trim(" \t"), "")
	equal(t, jumbo.Trim("x"), "x")
	equal(t, jumbo.Trim("\u0085\u1680\u202F\u205F\u3000x\u2028\u2029"), "x")
}

func TestHourMinute(t *testing.T) {
	t.Parallel()

	valid := map[string]string{
		"07:00:00.000Z": "07:00",
		"19:30:00Z":     "19:30",
		"09:05":         "09:05",
		"23:59Z":        "23:59",
		"00:00:00.000Z": "00:00",
	}

	for input, want := range valid {
		equal(t, deref(t, jumbo.HourMinute(input)), want)
	}

	for _, value := range []any{"24:00:00.000Z", "07:60:00.000Z", "7:00", "2026-12-08T07:00:00Z", "", nil, 700} {
		if got := jumbo.HourMinute(value); got != nil {
			t.Fatalf("expected nil for %#v, got %q", value, *got)
		}
	}
}

func TestCoordinatesAreFormattedForAVariable(t *testing.T) {
	t.Parallel()

	cases := map[float64]string{
		52.0919:     "52.0919",
		5.1229:      "5.1229",
		52.12345678: "52.123457",
		5.0:         "5",
		-0.5:        "-0.5",
		-0.0000001:  "0",
		0.0:         "0",
		100.0:       "100",
		-52.1234565: "-52.123457",
		0.1 + 0.2:   "0.3",
		1234567.1:   "1234567.1",
	}

	for input, want := range cases {
		equal(t, jumbo.FormatCoordinate(input), want)
	}
}

func TestNearSendsCoordinatesAsStrings(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedStores(nil, 0, 0, 0)

	_, err := jumbo.NewSearchOptions("x")
	mustNoError(t, err)

	_, err = h.Client.Stores().Near(t.Context(), 52.0919, -0.0000001, 3)
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"variables":{"input":{"latitude":"52.0919","longitude":"0","page":3}}`)
}

func TestWriteFloatFollowsTheShortestRoundTripForm(t *testing.T) {
	t.Parallel()

	cases := map[float64]string{
		1.0:      "1.0",
		0.55:     "0.55",
		100.0:    "100.0",
		1e15:     "1.0e+15",
		1.5e20:   "1.5e+20",
		0.0001:   "0.0001",
		0.00001:  "1.0e-5",
		1.25e-7:  "1.25e-7",
		-3.0:     "-3.0",
		123456.5: "123456.5",
	}

	for input, want := range cases {
		equal(t, jumbo.WriteFloat(input), want)
	}
}

func TestCanonicalJSONIsUnescapedTwoSpaceIndentedAndNewlineTerminated(t *testing.T) {
	t.Parallel()

	type sample struct {
		Text   string         `json:"text"`
		Number *jumbo.Number  `json:"number"`
		List   []int          `json:"list"`
		Empty  []string       `json:"empty"`
		Null   *string        `json:"null"`
		Object map[string]int `json:"object"`
	}

	number := jumbo.Number("100.0")
	encoded, err := jumbo.CanonicalJSON(sample{Text: "<a href=\"x\">&/ \u2028\u2029 é \U0001F600</a>", Number: &number, List: []int{1, 2}, Empty: []string{}, Object: map[string]int{}})
	mustNoError(t, err)

	want := "{\n  \"text\": \"<a href=\\\"x\\\">&/ \u2028\u2029 é \U0001F600</a>\",\n  \"number\": 100.0,\n  \"list\": [\n    1,\n    2\n  ],\n  \"empty\": [],\n  \"null\": null,\n  \"object\": {}\n}\n"
	equal(t, string(encoded), want)
}

func TestCanonicalJSONKeepsEscapedBackslashesBeforeU2028(t *testing.T) {
	t.Parallel()

	encoded, err := jumbo.CanonicalJSON(map[string]string{"a": `\u2028`, "b": "x\\", "c": "\\\u2028", "d": `\\u2029`})
	mustNoError(t, err)

	want := "{\n  \"a\": \"\\\\u2028\",\n  \"b\": \"x\\\\\",\n  \"c\": \"\\\\\u2028\",\n  \"d\": \"\\\\\\\\u2029\"\n}\n"
	equal(t, string(encoded), want)

	var decoded map[string]string
	mustNoError(t, json.Unmarshal(encoded, &decoded))
	equal(t, decoded["c"], "\\\u2028")
	equal(t, decoded["a"], `\u2028`)
}

func TestUnescapeLineSeparatorsHandlesEdges(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		``:                    ``,
		`\`:                   `\`,
		`\u202`:               `\u202`,
		`\u2028`:              "\u2028",
		`\u2029x`:             "\u2029x",
		`\\u2028`:             `\\u2028`,
		`\\\u2028`:            "\\\\\u2028",
		`\u2027`:              `\u2027`,
		`\n\u2028\t`:          "\\n\u2028\\t",
		`plain`:               `plain`,
		`\"\u2028\"`:          "\\\"\u2028\\\"",
		`\u2028\u2029`:        "\u2028\u2029",
		`trailing backslash\`: `trailing backslash\`,
	}

	for input, want := range cases {
		if got := string(jumbo.UnescapeLineSeparators([]byte(input))); got != want {
			t.Fatalf("UnescapeLineSeparators(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestCanonicalJSONFailsForUnsupportedValues(t *testing.T) {
	t.Parallel()

	_, err := jumbo.CanonicalJSON(make(chan int))

	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestNumberReadsLiteralsAndRejectsOthers(t *testing.T) {
	t.Parallel()

	whole := jumbo.Number("2000.0")
	integer := jumbo.Number("4")
	fraction := jumbo.Number("52.09271")
	broken := jumbo.Number("abc")

	value, err := whole.Float64()
	mustNoError(t, err)
	equal(t, value, 2000.0)

	count, err := integer.Int64()
	mustNoError(t, err)
	equal(t, count, int64(4))

	_, err = whole.Int64()
	equal(t, err != nil, true)

	value, err = fraction.Float64()
	mustNoError(t, err)
	equal(t, value, 52.09271)

	_, err = broken.Float64()
	equal(t, err != nil, true)

	_, err = broken.MarshalJSON()
	equal(t, err != nil, true)

	encoded, err := whole.MarshalJSON()
	mustNoError(t, err)
	equal(t, string(encoded), "2000.0")
	equal(t, whole.String(), "2000.0")
}

func TestEuropeAmsterdamOffsetsAroundBothTransitions2026(t *testing.T) {
	t.Parallel()

	cases := []struct {
		at   time.Time
		want int64
	}{
		{time.Date(2026, 3, 29, 0, 59, 59, 0, time.UTC), 3600},
		{time.Date(2026, 3, 29, 1, 0, 0, 0, time.UTC), 7200},
		{time.Date(2026, 10, 25, 0, 59, 59, 0, time.UTC), 7200},
		{time.Date(2026, 10, 25, 1, 0, 0, 0, time.UTC), 3600},
		{time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC), 3600},
		{time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC), 7200},
		{time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), 3600},
	}

	for _, tc := range cases {
		equal(t, jumbo.AmsterdamOffsetAt(tc.at.Unix()), tc.want)
	}
}

func TestTheLastSundaysOfMarchAndOctober(t *testing.T) {
	t.Parallel()

	cases := []struct{ year, march, october int }{
		{2024, 31, 27}, {2025, 30, 26}, {2026, 29, 25}, {2027, 28, 31}, {2028, 26, 29}, {2030, 31, 27},
	}

	for _, tc := range cases {
		equal(t, jumbo.LastSunday(tc.year, 3), tc.march)
		equal(t, jumbo.LastSunday(tc.year, 10), tc.october)

		equal(t, jumbo.AmsterdamOffsetAt(time.Date(tc.year, 3, tc.march, 0, 59, 59, 0, time.UTC).Unix()), int64(3600))
		equal(t, jumbo.AmsterdamOffsetAt(time.Date(tc.year, 3, tc.march, 1, 0, 0, 0, time.UTC).Unix()), int64(7200))
		equal(t, jumbo.AmsterdamOffsetAt(time.Date(tc.year, 10, tc.october, 0, 59, 59, 0, time.UTC).Unix()), int64(7200))
		equal(t, jumbo.AmsterdamOffsetAt(time.Date(tc.year, 10, tc.october, 1, 0, 0, 0, time.UTC).Unix()), int64(3600))
	}
}

func TestTheOffsetRuleAgreesWithTheTimeZoneDatabaseWhenItIsAvailable(t *testing.T) {
	t.Parallel()

	location, err := time.LoadLocation("Europe/Amsterdam")
	if err != nil {
		t.Skip("no time zone database")
	}

	for unix := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).Unix(); unix < time.Date(2036, 1, 1, 0, 0, 0, 0, time.UTC).Unix(); unix += 3600 {
		_, offset := time.Unix(unix, 0).In(location).Zone()

		if int64(offset) != jumbo.AmsterdamOffsetAt(unix) {
			t.Fatalf("offset differs at %d: tzdata %d, rule %d", unix, offset, jumbo.AmsterdamOffsetAt(unix))
		}
	}
}

func TestLocalTimesOnTheTransitionDaysUseTheOffsetOfEachInstant(t *testing.T) {
	t.Parallel()

	cases := []struct{ date, utc, local string }{
		{"2026-03-29", "00:30", "01:30"},
		{"2026-03-29", "01:00", "03:00"},
		{"2026-03-29", "09:00", "11:00"},
		{"2026-10-25", "00:30", "02:30"},
		{"2026-10-25", "01:00", "02:00"},
		{"2026-10-25", "09:00", "10:00"},
		{"2026-12-14", "07:00", "08:00"},
		{"2026-07-13", "07:00", "09:00"},
		{"2026-07-13", "23:30", "01:30"},
		{"2026-12-14", "23:30", "00:30"},
		{"2026-07-13", "00:00", "02:00"},
	}

	for _, tc := range cases {
		equal(t, jumbo.AmsterdamLocalHourMinute(tc.date, tc.utc), tc.local)
	}
}

func TestTheAmsterdamDateFollowsLocalMidnight(t *testing.T) {
	t.Parallel()

	cases := []struct {
		at   time.Time
		want string
	}{
		{time.Date(2026, 12, 7, 22, 59, 59, 0, time.UTC), "2026-12-07"},
		{time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC), "2026-12-08"},
		{time.Date(2026, 6, 30, 21, 59, 59, 0, time.UTC), "2026-06-30"},
		{time.Date(2026, 6, 30, 22, 0, 0, 0, time.UTC), "2026-07-01"},
		{time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC), "2027-01-01"},
	}

	for _, tc := range cases {
		equal(t, jumbo.AmsterdamDateAt(tc.at), tc.want)
	}
}

func TestNextWeekdayOnOrAfterADate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		date    string
		weekday int
		want    string
	}{
		{"2026-12-08", 2, "2026-12-08"},
		{"2026-12-08", 1, "2026-12-14"},
		{"2026-12-08", 7, "2026-12-13"},
		{"2026-12-29", 5, "2027-01-01"},
		{"2028-02-26", 2, "2028-02-29"},
		{"2026-03-26", 7, "2026-03-29"},
		{"1970-01-01", 4, "1970-01-01"},
	}

	for _, tc := range cases {
		equal(t, jumbo.NextWeekday(tc.date, tc.weekday), tc.want)
	}
}

func TestCivilDateArithmeticRoundTripsAgainstTheTimePackage(t *testing.T) {
	t.Parallel()

	for days := int64(-800000); days < 3000000; days += 37 {
		date := jumbo.CivilFromDays(days)
		expected := time.Unix(days*86400, 0).UTC()

		if date[0] != expected.Year() || date[1] != int(expected.Month()) || date[2] != expected.Day() {
			t.Fatalf("civil date of day %d is %v, want %s", days, date, expected.Format("2006-01-02"))
		}

		if jumbo.DaysFromCivil(date[0], date[1], date[2]) != days {
			t.Fatalf("days of %v differ from %d", date, days)
		}
	}
}

func TestNumberFromAny(t *testing.T) {
	t.Parallel()

	valid := []struct {
		input any
		want  string
	}{
		{int64(5), "5"},
		{jumbo.TreeNumber("0.55"), "0.55"},
		{jumbo.TreeNumber("100.0"), "100.0"},
		{"0.55", "0.55"},
		{"1.10", "1.1"},
		{"3.00", "3.0"},
		{"12", "12"},
		{"-1.5", "-1.5"},
		{"007", "7"},
	}

	for _, tc := range valid {
		equal(t, string(deref(t, jumbo.NumberFromAny(tc.input))), tc.want)
	}

	for _, value := range []any{"1234567890123456", "abc", "1,5", "1e5", "", " 1", nil, true, []any{int64(1)}, "1e400", "99999999999999999999.5e"} {
		if got := jumbo.NumberFromAny(value); got != nil {
			t.Fatalf("expected nil for %#v, got %q", value, *got)
		}
	}
}
