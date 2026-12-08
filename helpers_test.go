package jumbo_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

// fixedNow is 2026-12-08T12:00:00Z, the clock of the golden files.
const fixedNow = 1796731200

func readFixture(t *testing.T, name string) string {
	t.Helper()

	content, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec // test fixture path
	if err != nil {
		t.Fatalf("reading fixture %s: %v", name, err)
	}

	return string(content)
}

func asError(t *testing.T, err error) *jumbo.Error {
	t.Helper()

	var apiErr *jumbo.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *jumbo.Error, got %T: %v", err, err)
	}

	return apiErr
}

// expectReason asserts the reason and returns the error for further assertions.
func expectReason(t *testing.T, err error, reason jumbo.Reason) *jumbo.Error {
	t.Helper()

	if err == nil {
		t.Fatalf("expected reason %s, got no error", reason)
	}

	apiErr := asError(t, err)
	if apiErr.Reason != reason {
		t.Fatalf("expected reason %s, got %s (%s)", reason, apiErr.Reason, apiErr.Message)
	}

	return apiErr
}

// requireReason asserts the reason and discards the error.
func requireReason(t *testing.T, err error, reason jumbo.Reason) {
	t.Helper()

	_ = expectReason(t, err, reason)
}

func mustNoError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func equal[T comparable](t *testing.T, got, want T) {
	t.Helper()

	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func contains(t *testing.T, haystack, needle string) {
	t.Helper()

	if !strings.Contains(haystack, needle) {
		t.Fatalf("expected %q to contain %q", haystack, needle)
	}
}

func notContains(t *testing.T, haystack, needle string) {
	t.Helper()

	if strings.Contains(haystack, needle) {
		t.Fatalf("expected %q not to contain %q", haystack, needle)
	}
}

func deref[T any](t *testing.T, value *T) T {
	t.Helper()

	if value == nil {
		t.Fatal("expected a value, got nil")
	}

	return *value
}

func ptr[T any](value T) *T { return &value }

func sleepsMillis(clock *jumbotest.FakeClock) []int64 {
	sleeps := clock.Sleeps()
	millis := make([]int64, 0, len(sleeps))

	for _, sleep := range sleeps {
		millis = append(millis, sleep.Milliseconds())
	}

	return millis
}

func equalSlice[T comparable](t *testing.T, got, want []T) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

// newHarness builds a harness with the golden clock and no request spacing.
func newHarness(t *testing.T, opts ...jumbo.Option) *jumbotest.Harness {
	t.Helper()

	base := make([]jumbo.Option, 0, 1+len(opts))
	base = append(base, jumbo.WithRequestInterval(0))

	h := jumbotest.NewHarness(t, append(base, opts...)...)
	h.Clock.SetNow(time.Unix(fixedNow, 0).UTC())

	return h
}

// spacedHarness builds a harness with the default request spacing.
func spacedHarness(t *testing.T, opts ...jumbo.Option) *jumbotest.Harness {
	t.Helper()

	h := jumbotest.NewHarness(t, opts...)
	h.Clock.SetNow(time.Unix(fixedNow, 0).UTC())

	return h
}

// fixtureHarness answers one operation with a fixture served as HTTP 200 JSON.
func fixtureHarness(t *testing.T, operation, fixture string) *jumbotest.Harness {
	t.Helper()

	h := newHarness(t)
	h.Transport.On(operation, jumbotest.JSON(200, readFixture(t, fixture)))

	return h
}

// jsonNumber is a number literal for factories that must serialise as written, for example 1.0.
func jsonNumber(literal string) json.Number { return json.Number(literal) }
