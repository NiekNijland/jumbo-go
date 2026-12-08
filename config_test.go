package jumbo_test

import (
	"strings"
	"testing"
	"time"

	jumbo "github.com/NiekNijland/jumbo-go"
)

func TestDefaults(t *testing.T) {
	t.Parallel()

	cfg := jumbo.DefaultConfig()

	equal(t, cfg.UserAgent, "jumbo-go/0.1.0 (read-only)")
	equal(t, cfg.ClientName, "jumbo-go")
	equal(t, cfg.ClientVersion, "0.1.0")
	equal(t, cfg.Timeout, 20*time.Second)
	equal(t, cfg.ConnectTimeout, 5*time.Second)
	equal(t, cfg.ReadAttempts, 2)
	equal(t, cfg.RequestInterval, 300*time.Millisecond)
	equal(t, cfg.BaseURL, "https://www.jumbo.com")
	mustNoError(t, cfg.Validate())
	notContains(t, cfg.UserAgent, "http")
}

func TestReadAttemptsAreClampedAndTheBaseURLLosesTrailingSlashes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		opts     []jumbo.Option
		attempts int
		baseURL  string
		interval time.Duration
	}{
		{"negative attempts", []jumbo.Option{jumbo.WithReadAttempts(-4)}, 1, "https://www.jumbo.com", 300 * time.Millisecond},
		{"too many attempts", []jumbo.Option{jumbo.WithReadAttempts(9)}, 3, "https://www.jumbo.com", 300 * time.Millisecond},
		{"trailing slashes", []jumbo.Option{jumbo.WithBaseURL("http://localhost:8080//")}, 2, "http://localhost:8080", 300 * time.Millisecond},
		{"no spacing", []jumbo.Option{jumbo.WithRequestInterval(0)}, 2, "https://www.jumbo.com", 0},
		{"maximum spacing", []jumbo.Option{jumbo.WithRequestInterval(time.Minute)}, 2, "https://www.jumbo.com", time.Minute},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client, err := jumbo.New(tc.opts...)
			mustNoError(t, err)

			cfg := client.Config()
			equal(t, cfg.ReadAttempts, tc.attempts)
			equal(t, cfg.BaseURL, tc.baseURL)
			equal(t, cfg.RequestInterval, tc.interval)
		})
	}
}

func TestInvalidValuesFailAtConstructionWithAConfigurationError(t *testing.T) {
	t.Parallel()

	cases := map[string]jumbo.Option{
		"empty user agent":         jumbo.WithUserAgent(""),
		"multi-line user agent":    jumbo.WithUserAgent("a\nb"),
		"browser user agent":       jumbo.WithUserAgent("Mozilla/5.0 (Macintosh) AppleWebKit/537.36 Chrome/120.0 Safari/537.36"),
		"firefox user agent":       jumbo.WithUserAgent("Mozilla/5.0 Gecko/20100101 Firefox/120.0"),
		"edge user agent":          jumbo.WithUserAgent("app Edg/120"),
		"empty client name":        jumbo.WithClientName(""),
		"client name with a space": jumbo.WithClientName("my app"),
		"client name too long":     jumbo.WithClientName(strings.Repeat("a", 65)),
		"the website client name":  jumbo.WithClientName("JUMBO_WEB"),
		"another Jumbo client":     jumbo.WithClientName("jumbo_app"),
		"empty client version":     jumbo.WithClientVersion(""),
		"client version space":     jumbo.WithClientVersion("1 0"),
		"timeout zero":             jumbo.WithTimeout(0),
		"connect timeout short":    jumbo.WithConnectTimeout(999 * time.Millisecond),
		"negative interval":        jumbo.WithRequestInterval(-1),
		"huge interval":            jumbo.WithRequestInterval(time.Minute + time.Millisecond),
		"ftp base url":             jumbo.WithBaseURL("ftp://example.test"),
		"no host":                  jumbo.WithBaseURL("https://"),
		"credentials in url":       jumbo.WithBaseURL("https://user:pass@example.test"),
		"password in url":          jumbo.WithBaseURL("https://:pass@example.test"),
		"query in url":             jumbo.WithBaseURL("https://example.test?a=1"),
		"empty query in url":       jumbo.WithBaseURL("https://example.test?"),
		"fragment in url":          jumbo.WithBaseURL("https://example.test#a"),
		"empty fragment in url":    jumbo.WithBaseURL("https://example.test#"),
		"space in url":             jumbo.WithBaseURL("https://example .test"),
		"control character":        jumbo.WithBaseURL("https://example.test/\x01"),
		"not a url":                jumbo.WithBaseURL("not a url"),
		"unparsable url":           jumbo.WithBaseURL("http:///"),
	}

	for name, opt := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client, err := jumbo.New(opt)
			if client != nil {
				t.Fatal("expected no client")
			}

			requireReason(t, err, jumbo.ReasonConfiguration)
		})
	}
}

func TestConfigurationMessagesAreFixed(t *testing.T) {
	t.Parallel()

	cases := []struct {
		opt     jumbo.Option
		message string
	}{
		{jumbo.WithUserAgent(""), "The user agent must be a non-empty single line."},
		{jumbo.WithUserAgent("x Chrome/1"), "The user agent must identify your application; impersonating a browser is not supported."},
		{jumbo.WithClientName("a b"), "The client name must be 1 to 64 letters, digits, dots, underscores or hyphens."},
		{jumbo.WithClientName("jumbo_x"), "The client name must be your own; impersonating Jumbo clients is not supported."},
		{jumbo.WithClientVersion("a b"), "The client version must be 1 to 64 letters, digits, dots, underscores, plus signs or hyphens."},
		{jumbo.WithTimeout(time.Millisecond), "Timeouts must be at least one second."},
		{jumbo.WithRequestInterval(-time.Second), "The request interval must be between 0 and 60000 milliseconds."},
		{jumbo.WithBaseURL("ftp://x"), "The base URL must be an http(s) URL without credentials, query or fragment."},
	}

	for _, tc := range cases {
		_, err := jumbo.New(tc.opt)

		equal(t, expectReason(t, err, jumbo.ReasonConfiguration).Message, tc.message)
	}
}

func TestConfigurationIsCheckedInTheDocumentedOrder(t *testing.T) {
	t.Parallel()

	cfg := jumbo.DefaultConfig()
	cfg.UserAgent = ""
	cfg.BaseURL = "ftp://x"

	_, err := jumbo.New(jumbo.WithConfig(cfg))

	equal(t, expectReason(t, err, jumbo.ReasonConfiguration).Message, "The user agent must be a non-empty single line.")
}

func TestHonestCustomIdentificationIsAccepted(t *testing.T) {
	t.Parallel()

	client, err := jumbo.New(
		jumbo.WithUserAgent("my-app/1.0 (+https://example.com/contact)"),
		jumbo.WithClientName("my-app"),
		jumbo.WithClientVersion("2026.12+build.7"),
	)
	mustNoError(t, err)

	equal(t, client.Config().ClientName, "my-app")
	equal(t, client.Config().ClientVersion, "2026.12+build.7")
}

func TestWithConfigReplacesTheWholeConfig(t *testing.T) {
	t.Parallel()

	cfg := jumbo.DefaultConfig()
	cfg.UserAgent = "tool/1"
	cfg.ReadAttempts = 3

	client, err := jumbo.New(jumbo.WithConfig(cfg), jumbo.WithClientName("tool"))
	mustNoError(t, err)

	equal(t, client.Config().UserAgent, "tool/1")
	equal(t, client.Config().ReadAttempts, 3)
	equal(t, client.Config().ClientName, "tool")
}

func TestTheClientIsBuiltFromTheDefaultConfig(t *testing.T) {
	t.Parallel()

	client, err := jumbo.New()
	mustNoError(t, err)

	equal(t, client.Config().BaseURL, jumbo.DefaultBaseURL)
	equal(t, client.Config().UserAgent, jumbo.DefaultUserAgent)
}

func TestTimeoutOptionsApplyToTheDefaultTransport(t *testing.T) {
	t.Parallel()

	client, err := jumbo.New(jumbo.WithTimeout(9*time.Second), jumbo.WithConnectTimeout(2*time.Second))
	mustNoError(t, err)

	equal(t, client.Config().Timeout, 9*time.Second)
	equal(t, client.Config().ConnectTimeout, 2*time.Second)
}
