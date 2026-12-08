// Package jumbo is an unofficial, anonymous, read-only client for the GraphQL API behind jumbo.com. It is
// not affiliated with Jumbo Supermarkten.
//
// It is meant for personal, low-volume use only. Jumbo's terms restrict automated access to its website
// and apps, the API is internal and can change or block clients at any time, and the data (images,
// descriptions) is Jumbo's. The client is built for small, occasional lookups: pages are small, requests
// are spaced (300 ms by default), Products.Iterate is capped and there is no bulk helper.
//
// It reads products (search, detail, batch, suggestions), the category tree, the curated promotion tab and
// promotion detail, stores with opening hours and recipes. There is no login, no basket, no list, no
// checkout, no mobile app API, no arbitrary GraphQL execution and no way to fetch another URL: the only
// request the client can make is a POST of one of its fixed documents to /api/graphql.
//
// The client does not evade anything. It sends an honest User-Agent and its own Apollo client name,
// reports a 403, a challenge page or a connection reset as an error and never retries or works around it.
// Upstream error messages and stack traces are never surfaced.
//
// Everything that touches the outside world (Transport, Clock) is injectable, and the jumbotest package
// ships fakes and factories so tests never need the network. Every method takes a context first. All
// results encode to JSON with camelCase keys in declaration order; CanonicalJSON writes the form used by
// the golden files.
package jumbo
