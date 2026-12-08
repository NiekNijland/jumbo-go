package jumbo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	// MaxResponseBytes is the largest response body the client accepts.
	MaxResponseBytes = 8_000_000

	maxIdleConns        = 10
	idleConnTimeout     = 90 * time.Second
	tlsHandshakeTimeout = 10 * time.Second
)

// Header is one HTTP header.
type Header struct {
	Name  string
	Value string
}

// String shows the header.
func (h Header) String() string {
	return h.Name + ": " + h.Value
}

// GoString is the same as String.
func (h Header) GoString() string {
	return h.String()
}

// Request is a single POST request handed to a Transport. Request and Response are plain values with value
// receivers, so printing a copy never shows more than a pointer would.
type Request struct {
	// Method is the HTTP method, always POST.
	Method string
	// URL is the absolute request URL, always the GraphQL endpoint.
	URL string
	// Headers are the request headers in order.
	Headers []Header
	// Body is the JSON body with the query document and its variables.
	Body []byte
}

// String shows the method and the URL only. It has a value receiver, so printing a copy of a Request
// is safe too.
func (r Request) String() string {
	return "jumbo.Request{" + r.Method + " " + r.URL + "}"
}

// GoString is the same as String.
func (r Request) GoString() string {
	return r.String()
}

// Header returns the first header value with the given name (case insensitive), or "".
func (r Request) Header(name string) string {
	return findHeader(r.Headers, name)
}

// Response is a response returned by a Transport.
type Response struct {
	// Status is the HTTP status code.
	Status int
	// Headers are the response headers; repeated headers appear multiple times.
	Headers []Header
	// Body is the response body.
	Body []byte
}

// NewResponse creates a response with the given status and body and no headers.
func NewResponse(status int, body string) Response {
	return Response{Status: status, Body: []byte(body)}
}

// WithHeader returns a copy of the response with one more header.
func (r Response) WithHeader(name, value string) Response {
	r.Headers = append(append([]Header(nil), r.Headers...), Header{Name: name, Value: value})

	return r
}

// String shows the status and the body length, never the body or the headers. It has a value receiver,
// so printing a copy of a Response is safe too.
func (r Response) String() string {
	return fmt.Sprintf("jumbo.Response{%d body: %d bytes}", r.Status, len(r.Body))
}

// GoString is the same as String.
func (r Response) GoString() string {
	return r.String()
}

// Header returns the first header value with the given name (case insensitive), or "".
func (r Response) Header(name string) string {
	return findHeader(r.Headers, name)
}

func findHeader(headers []Header, name string) string {
	for _, header := range headers {
		if strings.EqualFold(header.Name, name) {
			return header.Value
		}
	}

	return ""
}

// Transport performs a single HTTP request without following redirects.
//
// The client handles retries and spacing itself and never follows a redirect, so implementations must
// return 3xx and error statuses as they are, and must not keep cookies. A failure to obtain any response
// (connection, reset, timeout, TLS) is returned as an error whose text carries no URL or upstream text.
// A transport that stops reading a body after MaxResponseBytes returns ErrResponseTooLarge.
type Transport interface {
	// Do sends the request.
	Do(ctx context.Context, req Request) (Response, error)
}

// HTTPTransport is the default Transport backed by net/http. It does not follow redirects, keeps no
// cookies and lets net/http negotiate gzip.
type HTTPTransport struct {
	client  *http.Client
	timeout time.Duration
}

// NewHTTPTransport creates a transport with a total request timeout and a connect timeout.
func NewHTTPTransport(timeout, connectTimeout time.Duration) *HTTPTransport {
	dialer := &net.Dialer{Timeout: connectTimeout, KeepAlive: idleConnTimeout}

	return &HTTPTransport{
		client: &http.Client{
			Transport: &http.Transport{
				Proxy:               http.ProxyFromEnvironment,
				DialContext:         dialer.DialContext,
				ForceAttemptHTTP2:   true,
				MaxIdleConns:        maxIdleConns,
				IdleConnTimeout:     idleConnTimeout,
				TLSHandshakeTimeout: tlsHandshakeTimeout,
			},
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		timeout: timeout,
	}
}

// String describes the transport.
func (t *HTTPTransport) String() string {
	return "jumbo.HTTPTransport{timeout: " + t.timeout.String() + "}"
}

// GoString is the same as String.
func (t *HTTPTransport) GoString() string {
	return t.String()
}

// Do sends the request.
func (t *HTTPTransport) Do(ctx context.Context, req Request) (Response, error) {
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()

	httpRequest, err := http.NewRequestWithContext(ctx, req.Method, req.URL, bytes.NewReader(req.Body))
	if err != nil {
		return Response{}, fmt.Errorf("building request: %w", urlCause(err))
	}

	for _, header := range req.Headers {
		httpRequest.Header.Add(header.Name, header.Value)
	}

	httpResponse, err := t.client.Do(httpRequest)
	if err != nil {
		return Response{}, fmt.Errorf("sending request: %w", urlCause(err))
	}

	defer func() { _ = httpResponse.Body.Close() }()

	payload, err := io.ReadAll(io.LimitReader(httpResponse.Body, MaxResponseBytes+1))
	if err != nil {
		return Response{}, fmt.Errorf("reading response: %w", urlCause(err))
	}

	if len(payload) > MaxResponseBytes {
		return Response{}, ErrResponseTooLarge
	}

	return Response{Status: httpResponse.StatusCode, Body: payload, Headers: sortedHeaders(httpResponse.Header)}, nil
}

func sortedHeaders(headers http.Header) []Header {
	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}

	sort.Strings(names)

	result := make([]Header, 0, len(names))

	for _, name := range names {
		for _, value := range headers[name] {
			result = append(result, Header{Name: name, Value: value})
		}
	}

	return result
}

// urlCause drops the URL that net/http puts in its errors.
func urlCause(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}

	return err
}
