# Changelog

All notable changes to this project are documented in this file. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-12-08

### Added

- Unofficial, anonymous, read-only client for the GraphQL endpoint behind jumbo.com, for personal use: `Products()` (search, lazy paging, detail, batch, suggestions), `Categories()` (tree, products of a category), `Promotions()` (the curated tab, detail), `Stores()` (nearby search, detail, opening hours with Europe/Amsterdam local times) and `Recipes()` (search, detail with purchasable ingredient products).
- Honest identification: a `User-Agent` (`jumbo-go/0.1.0 (read-only)`) and Apollo client name that name this package; browser-like user agents and Jumbo's own client names are refused.
- Resilience: bounded read retries, `Retry-After` handling (seconds and HTTP dates), request spacing (`WithRequestInterval`), no redirects, blocks and challenges are reported and never retried or bypassed.
- A single error type, `*Error`, with a `Reason`, optional HTTP status and `RetryAfter`, and one sentinel per reason for `errors.Is`; upstream messages and stack traces never reach callers.
- Pluggable `Transport` (`net/http` by default) and `Clock`.
- `jumbotest` package with a fake transport, clock, harness and raw factories.
- Canonical JSON encoding (`CanonicalJSON`) and `golden/` files shared byte for byte with the other language ports, fuzz targets and opt-in live tests behind the `live` build tag.
