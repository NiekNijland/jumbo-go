package jumbo_test

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	jumbo "github.com/NiekNijland/jumbo-go"
)

func FuzzParseJSONValue(f *testing.F) {
	for _, seed := range []string{`{"a":[1,2.0,"x",null,true]}`, `[`, `{"a":`, `"\ud800"`, `1e999`, `-0`, strings.Repeat("[", 600)} {
		f.Add(seed)
	}

	f.Fuzz(func(_ *testing.T, src string) {
		_, _ = jumbo.ParseJSONValue(src)
	})
}

func FuzzUnescapeLineSeparators(f *testing.F) {
	for _, seed := range []string{` `, `\\u2029`, `\`, `abc`} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		got := jumbo.UnescapeLineSeparators([]byte(text))

		if len(got) > len(text) {
			t.Fatalf("output longer than the input for %q", text)
		}
	})
}

func FuzzNumberFromAny(f *testing.F) {
	for _, seed := range []string{"1.99", "0", "-1", "1e3", "99999999999999999999", "0.005", "", "12.", ".5"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		number := jumbo.NumberFromAny(text)
		if number == nil {
			return
		}

		if _, err := number.Float64(); err != nil {
			t.Fatalf("%q produced the unreadable number %q", text, *number)
		}
	})
}

func FuzzHourMinute(f *testing.F) {
	for _, seed := range []string{"07:00:00.000Z", "24:00", "7:00", "", "23:59Z"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		got := jumbo.HourMinute(text)
		if got == nil {
			return
		}

		if len(*got) != 5 || (*got)[2] != ':' {
			t.Fatalf("unexpected result %q for %q", *got, text)
		}
	})
}

func FuzzAmsterdamArithmetic(f *testing.F) {
	f.Add(int64(0))
	f.Add(int64(1_796_731_200))
	f.Add(int64(-62_135_596_800))

	f.Fuzz(func(t *testing.T, seconds int64) {
		if seconds < -62_135_596_800 || seconds > 253_402_300_799 {
			t.Skip()
		}

		offset := jumbo.AmsterdamOffsetAt(seconds)
		if offset != 3600 && offset != 7200 {
			t.Fatalf("impossible offset %d at %d", offset, seconds)
		}

		date := jumbo.AmsterdamDateAt(time.Unix(seconds, 0))
		if len(date) != 10 {
			t.Fatalf("impossible date %q at %d", date, seconds)
		}

		local := jumbo.AmsterdamLocalHourMinute(date, "12:30")
		if len(local) != 5 {
			t.Fatalf("impossible local time %q", local)
		}
	})
}

func FuzzFormatCoordinate(f *testing.F) {
	for _, seed := range []float64{0, -0.0000001, 52.0919, 180, -180.5, 1e-9} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, value float64) {
		if value != value || value > 1e12 || value < -1e12 {
			t.Skip()
		}

		text := jumbo.FormatCoordinate(value)

		if text == "" || text == "-0" || strings.HasSuffix(text, ".") || !utf8.ValidString(text) {
			t.Fatalf("unexpected coordinate %q for %v", text, value)
		}
	})
}

func FuzzNewSearchOptions(f *testing.F) {
	for _, seed := range []string{"melk", "", "  ", "mel\xb1k", strings.Repeat("é", 201)} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, query string) {
		options, err := jumbo.NewSearchOptions(query)
		if err != nil {
			return
		}

		if options.Query() == "" || jumbo.Trim(options.Query()) != options.Query() {
			t.Fatalf("query %q is not trimmed", options.Query())
		}
	})
}
