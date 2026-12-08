---
title: Installation and setup
weight: 2
---

```bash
go get github.com/NiekNijland/jumbo-go
```

Go 1.24 or newer. No dependencies outside the standard library. For personal use only, see the notice in the [introduction](introduction.md).

## Building a client

```go
client, err := jumbo.New(
	jumbo.WithUserAgent("my-app/1.0 (read-only)"),
	jumbo.WithClientName("my-app"),
	jumbo.WithRequestInterval(time.Second),
)
```

`New` validates the options and fails with reason `configuration` before any I/O. A client is safe for concurrent use; its requests are serialised and spaced.

| Option | Default | Meaning |
|---|---|---|
| `WithUserAgent` | `jumbo-go/0.1.0 (read-only)` | `User-Agent` of every request. Keep it honest and descriptive and do not put a URL in it (Jumbo's edge resets those). Browser-like values are refused |
| `WithClientName` | `jumbo-go` | Sent as `apollographql-client-name`. Names starting with `jumbo_` (Jumbo's own apps) are refused |
| `WithClientVersion` | the package version | Sent as `apollographql-client-version` |
| `WithTimeout` | 20s | Total timeout of a request, at least one second. Applies to the default transport |
| `WithConnectTimeout` | 5s | Connect timeout, at least one second. Applies to the default transport |
| `WithReadAttempts` | 2 | Attempts for reads, clamped to 1 to 3, never an error |
| `WithRequestInterval` | 300ms | Minimum time between two requests of one client, 0 disables, at most 60 seconds |
| `WithBaseURL` | `https://www.jumbo.com` | Origin of the endpoint, for tests and proxies; http or https, no credentials, query or fragment, no spaces; trailing slashes are removed. Only `/api/graphql` is ever requested |
| `WithConfig` | | Replaces all of the above; start from `DefaultConfig()` |
| `WithTransport`, `WithClock` | | Injectables, see below and [Testing](testing.md) |

Validation runs in this order: user agent, client name, client version, timeouts, request interval, base URL. `Client.Config()` returns the effective configuration; its `String` output shows only the configuration fields.

Jumbo's edge resets connections that use a default or generic user agent and may refuse non-Dutch networks. A `connection` error that persists is most often one of those two.

## HTTP transport

The default `HTTPTransport` is built on `net/http`: it never follows redirects, keeps no cookies, negotiates gzip, honours the proxy environment variables, stops reading after 8,000,000 bytes and strips URLs from its errors.

Implement `Transport` (`Do(ctx, Request) (Response, error)`) to use another client. It must perform exactly one request, not follow redirects or retry, return error statuses as responses, and return an error without URLs or secrets in its text when no response arrived. A transport that stops reading a body at `MaxResponseBytes` returns `ErrResponseTooLarge`.

```go
client, err := jumbo.New(jumbo.WithTransport(myTransport))
```

## Clock

`Clock` (`Sleep(ctx, d)` and `Now()`) is the only way the client waits or reads the time. Replace it with `WithClock` in tests.
