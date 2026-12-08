package jumbo

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Version is the version of this package.
const Version = "0.1.0"

// Defaults of the configuration.
const (
	// DefaultUserAgent is honest and descriptive and contains no URL: Jumbo's edge resets user agents
	// that contain one.
	DefaultUserAgent       = "jumbo-go/" + Version + " (read-only)"
	DefaultClientName      = "jumbo-go"
	DefaultBaseURL         = "https://www.jumbo.com"
	DefaultTimeout         = 20 * time.Second
	DefaultConnectTimeout  = 5 * time.Second
	DefaultReadAttempts    = 2
	DefaultRequestInterval = 300 * time.Millisecond

	minReadAttempts    = 1
	maxReadAttempts    = 3
	maxRequestInterval = 60 * time.Second
	maxNameLength      = 64
)

var (
	browserUserAgentPattern = regexp.MustCompile(`(?i)AppleWebKit|Chrome/|Safari/|Firefox/|Gecko/|Edg/`)
	clientNamePattern       = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	ownClientNamePattern    = regexp.MustCompile(`(?i)^jumbo_`)
	clientVersionPattern    = regexp.MustCompile(`^[A-Za-z0-9._+-]{1,64}$`)
)

// Config holds the options of a Client. Override the defaults with the With options of New.
type Config struct {
	// UserAgent is the User-Agent of every request. It must identify your application: Jumbo's edge resets
	// generic ones and ones that contain a URL, and browser-like values are refused.
	UserAgent string
	// ClientName is sent as apollographql-client-name. It must be your own: names that start with jumbo_
	// (Jumbo's own clients) are refused.
	ClientName string
	// ClientVersion is sent as apollographql-client-version.
	ClientVersion string
	// Timeout is the total timeout of one request, at least one second.
	Timeout time.Duration
	// ConnectTimeout is the connect timeout of one request, at least one second.
	ConnectTimeout time.Duration
	// ReadAttempts is the number of attempts of a read, clamped to 1 to 3.
	ReadAttempts int
	// RequestInterval is the minimum spacing between two requests of one client, 0 disables it, at most
	// one minute.
	RequestInterval time.Duration
	// BaseURL is the origin of the GraphQL endpoint; only /api/graphql is ever requested. Override it for
	// tests and proxies.
	BaseURL string
}

// DefaultConfig returns the default options.
func DefaultConfig() Config {
	return Config{
		UserAgent:       DefaultUserAgent,
		ClientName:      DefaultClientName,
		ClientVersion:   Version,
		Timeout:         DefaultTimeout,
		ConnectTimeout:  DefaultConnectTimeout,
		ReadAttempts:    DefaultReadAttempts,
		RequestInterval: DefaultRequestInterval,
		BaseURL:         DefaultBaseURL,
	}
}

// String shows the configuration fields.
func (c Config) String() string {
	return "jumbo.Config{UserAgent: " + c.UserAgent +
		", ClientName: " + c.ClientName +
		", ClientVersion: " + c.ClientVersion +
		", Timeout: " + c.Timeout.String() +
		", ConnectTimeout: " + c.ConnectTimeout.String() +
		", ReadAttempts: " + strconv.Itoa(c.ReadAttempts) +
		", RequestInterval: " + c.RequestInterval.String() +
		", BaseURL: " + c.BaseURL + "}"
}

// GoString is the same as String.
func (c Config) GoString() string {
	return c.String()
}

// attempts returns the clamped number of read attempts.
func (c Config) attempts() int {
	return max(minReadAttempts, min(maxReadAttempts, c.ReadAttempts))
}

// Validate checks the options and returns an Error with ReasonConfiguration when one is invalid.
func (c Config) Validate() error {
	checks := []struct {
		invalid bool
		message string
	}{
		{c.UserAgent == "" || controlCharacters(c.UserAgent), "The user agent must be a non-empty single line."},
		{browserUserAgentPattern.MatchString(c.UserAgent), "The user agent must identify your application; impersonating a browser is not supported."},
		{!clientNamePattern.MatchString(c.ClientName), "The client name must be 1 to 64 letters, digits, dots, underscores or hyphens."},
		{ownClientNamePattern.MatchString(c.ClientName), "The client name must be your own; impersonating Jumbo clients is not supported."},
		{!clientVersionPattern.MatchString(c.ClientVersion), "The client version must be 1 to 64 letters, digits, dots, underscores, plus signs or hyphens."},
		{c.Timeout < time.Second || c.ConnectTimeout < time.Second, "Timeouts must be at least one second."},
		{c.RequestInterval < 0 || c.RequestInterval > maxRequestInterval, "The request interval must be between 0 and 60000 milliseconds."},
		{!validBaseURL(c.BaseURL), "The base URL must be an http(s) URL without credentials, query or fragment."},
	}

	for _, check := range checks {
		if check.invalid {
			return configurationError(check.message)
		}
	}

	return nil
}

func controlCharacters(value string) bool {
	for _, char := range value {
		if char < ' ' || char == 0x7f {
			return true
		}
	}

	return false
}

func validBaseURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || controlCharacters(raw) || strings.Contains(raw, " ") {
		return false
	}

	return (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Hostname() != "" &&
		parsed.User == nil && parsed.RawQuery == "" && !parsed.ForceQuery && parsed.Fragment == "" && !strings.Contains(raw, "#")
}

// normalized returns the config with trailing slashes removed from the base URL and the read attempts clamped.
func (c Config) normalized() Config {
	c.BaseURL = strings.TrimRight(c.BaseURL, "/")
	c.ReadAttempts = c.attempts()

	return c
}
