package jumbo

import "time"

type settings struct {
	config    Config
	transport Transport
	clock     Clock
}

// Option configures New.
type Option func(*settings)

// WithConfig replaces the whole Config. Start from DefaultConfig.
func WithConfig(config Config) Option {
	return func(s *settings) { s.config = config }
}

// WithUserAgent sets the User-Agent of every request. Keep it short, say what your application is and
// leave out URLs: Jumbo's edge resets user agents that contain one.
func WithUserAgent(userAgent string) Option {
	return func(s *settings) { s.config.UserAgent = userAgent }
}

// WithClientName sets the apollographql-client-name header.
func WithClientName(name string) Option {
	return func(s *settings) { s.config.ClientName = name }
}

// WithClientVersion sets the apollographql-client-version header.
func WithClientVersion(version string) Option {
	return func(s *settings) { s.config.ClientVersion = version }
}

// WithTimeout sets the total request timeout. It applies to the default transport.
func WithTimeout(timeout time.Duration) Option {
	return func(s *settings) { s.config.Timeout = timeout }
}

// WithConnectTimeout sets the connect timeout. It applies to the default transport.
func WithConnectTimeout(timeout time.Duration) Option {
	return func(s *settings) { s.config.ConnectTimeout = timeout }
}

// WithReadAttempts sets the number of attempts of reads, clamped to 1 to 3.
func WithReadAttempts(attempts int) Option {
	return func(s *settings) { s.config.ReadAttempts = attempts }
}

// WithRequestInterval sets the minimum spacing between two requests of the client. Zero disables it.
func WithRequestInterval(interval time.Duration) Option {
	return func(s *settings) { s.config.RequestInterval = interval }
}

// WithBaseURL sets the origin of the GraphQL endpoint, for tests and proxies.
func WithBaseURL(baseURL string) Option {
	return func(s *settings) { s.config.BaseURL = baseURL }
}

// WithTransport replaces the HTTP transport.
func WithTransport(transport Transport) Option {
	return func(s *settings) { s.transport = transport }
}

// WithClock replaces the clock.
func WithClock(clock Clock) Option {
	return func(s *settings) { s.clock = clock }
}
