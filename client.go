package jumbo

// Client is the entry point to the Jumbo data. It is anonymous, read-only and safe for concurrent use.
// Requests of one client are serialised and spaced by Config.RequestInterval, so share one client and
// cache what you fetch.
type Client struct {
	cfg   *Config
	clock Clock
	http  *exchanger
}

// New validates the options and creates a Client.
func New(opts ...Option) (*Client, error) {
	chosen := settings{config: DefaultConfig()}

	for _, opt := range opts {
		opt(&chosen)
	}

	if err := chosen.config.Validate(); err != nil {
		return nil, err
	}

	cfg := chosen.config.normalized()

	if chosen.transport == nil {
		chosen.transport = NewHTTPTransport(cfg.Timeout, cfg.ConnectTimeout)
	}

	if chosen.clock == nil {
		chosen.clock = SystemClock{}
	}

	return &Client{cfg: &cfg, clock: chosen.clock, http: newExchanger(chosen.transport, chosen.clock, cfg)}, nil
}

// Config returns the configuration of the client with the read attempts clamped and trailing slashes
// removed from the base URL.
func (c Client) Config() Config {
	return *c.cfg
}

// Products returns product search, detail, batch lookups and suggestions.
func (c Client) Products() Products {
	return Products{http: c.http}
}

// Categories returns the category tree and category products.
func (c Client) Categories() Categories {
	return Categories{http: c.http}
}

// Promotions returns the curated promotion tab and promotion detail.
func (c Client) Promotions() Promotions {
	return Promotions{http: c.http}
}

// Stores returns the store finder.
func (c Client) Stores() Stores {
	return Stores{http: c.http, clock: c.clock}
}

// Recipes returns recipe search and detail.
func (c Client) Recipes() Recipes {
	return Recipes{http: c.http}
}

// String describes the client by its configuration.
func (c Client) String() string {
	return "jumbo.Client{" + c.cfg.String() + "}"
}

// GoString is the same as String.
func (c Client) GoString() string {
	return c.String()
}
