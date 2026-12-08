package jumbo_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	jumbo "github.com/NiekNijland/jumbo-go"
)

func post(ctx context.Context, transport jumbo.Transport, rawURL, body string, headers ...jumbo.Header) (jumbo.Response, error) {
	return transport.Do(ctx, jumbo.Request{Method: "POST", URL: rawURL, Headers: headers, Body: []byte(body)})
}

func TestHTTPTransportSendsHeadersAndTheBodyAndReadsTheAnswer(t *testing.T) {
	t.Parallel()

	var seenBody atomic.Value

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload, _ := io.ReadAll(r.Body)
		seenBody.Store(string(payload))

		w.Header().Set("X-Seen-Method", r.Method)
		w.Header().Set("X-Seen-Agent", r.Header.Get("User-Agent"))
		w.Header().Set("X-Seen-Client", r.Header.Get("Apollographql-Client-Name"))
		w.Header().Add("Set-Cookie", "a=1")
		w.Header().Add("Set-Cookie", "b=2")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	transport := jumbo.NewHTTPTransport(5*time.Second, time.Second)
	response, err := post(context.Background(), transport, server.URL+"/api/graphql", `{"query":"q"}`,
		jumbo.Header{Name: "User-Agent", Value: "test-agent"}, jumbo.Header{Name: "apollographql-client-name", Value: "tool"})

	mustNoError(t, err)
	equal(t, response.Status, 200)
	equal(t, string(response.Body), `{"ok":true}`)
	equal(t, response.Header("x-seen-method"), "POST")
	equal(t, response.Header("x-seen-agent"), "test-agent")
	equal(t, response.Header("x-seen-client"), "tool")
	equal(t, response.Header("Content-Type"), "application/json")
	equal(t, seenBody.Load().(string), `{"query":"q"}`)

	cookies := 0

	for _, header := range response.Headers {
		if header.Name == "Set-Cookie" {
			cookies++
		}
	}

	equal(t, cookies, 2)
	equal(t, transport.String(), "jumbo.HTTPTransport{timeout: 5s}")
}

func TestHTTPTransportDecodesGzip(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			t.Error("gzip must be negotiated")
		}

		var buffer bytes.Buffer

		writer := gzip.NewWriter(&buffer)
		_, _ = writer.Write([]byte("compressed body"))
		_ = writer.Close()

		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(buffer.Bytes())
	}))
	defer server.Close()

	response, err := post(context.Background(), jumbo.NewHTTPTransport(5*time.Second, time.Second), server.URL, "{}")

	mustNoError(t, err)
	equal(t, string(response.Body), "compressed body")
}

func TestHTTPTransportNeverFollowsRedirects(t *testing.T) {
	t.Parallel()

	var hits atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)

		if r.URL.Path == "/start" {
			http.Redirect(w, r, "/target", http.StatusTemporaryRedirect)

			return
		}

		_, _ = w.Write([]byte("target"))
	}))
	defer server.Close()

	response, err := post(context.Background(), jumbo.NewHTTPTransport(5*time.Second, time.Second), server.URL+"/start", "{}")

	mustNoError(t, err)
	equal(t, response.Status, 307)
	equal(t, response.Header("Location"), "/target")
	equal(t, hits.Load(), int32(1))
}

func TestHTTPTransportKeepsNoCookies(t *testing.T) {
	t.Parallel()

	var sawCookie atomic.Bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" {
			sawCookie.Store(true)
		}

		http.SetCookie(w, &http.Cookie{Name: "session", Value: "abc"}) //nolint:gosec // test server cookie
	}))
	defer server.Close()

	transport := jumbo.NewHTTPTransport(5*time.Second, time.Second)

	for range 3 {
		_, err := post(context.Background(), transport, server.URL, "{}")
		mustNoError(t, err)
	}

	equal(t, sawCookie.Load(), false)
}

func TestHTTPTransportStopsAtTheSizeLimit(t *testing.T) {
	t.Parallel()

	var size atomic.Int64

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte("a"), int(size.Load())))
	}))
	defer server.Close()

	transport := jumbo.NewHTTPTransport(10*time.Second, time.Second)

	size.Store(jumbo.MaxResponseBytes)

	response, err := post(context.Background(), transport, server.URL, "{}")
	mustNoError(t, err)
	equal(t, len(response.Body), jumbo.MaxResponseBytes)

	size.Store(jumbo.MaxResponseBytes + 1)

	_, err = post(context.Background(), transport, server.URL, "{}")

	if !errors.Is(err, jumbo.ErrResponseTooLarge) {
		t.Fatalf("expected ErrResponseTooLarge, got %v", err)
	}
}

func TestHTTPTransportErrorsCarryNoURL(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	address := server.URL
	server.Close()

	_, err := post(context.Background(), jumbo.NewHTTPTransport(2*time.Second, time.Second), address+"/secret/path?q=1012JS", "{}")

	if err == nil {
		t.Fatal("expected a connection error")
	}

	notContains(t, err.Error(), "secret")
	notContains(t, err.Error(), "1012JS")
	notContains(t, err.Error(), address)

	_, err = post(context.Background(), jumbo.NewHTTPTransport(2*time.Second, time.Second), "http://bad host/secret", "{}")

	if err == nil {
		t.Fatal("expected a request error")
	}

	notContains(t, err.Error(), "secret")
}

func TestHTTPTransportHonoursContextAndTimeout(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))

	defer server.Close()
	defer close(release)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := post(ctx, jumbo.NewHTTPTransport(5*time.Second, time.Second), server.URL, "{}")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	started := time.Now()
	_, err = post(context.Background(), jumbo.NewHTTPTransport(100*time.Millisecond, time.Second), server.URL, "{}")

	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected a deadline error, got %v", err)
	}

	if time.Since(started) > 3*time.Second {
		t.Fatal("the timeout did not apply")
	}
}

func TestHTTPTransportFailsWhenTheBodyBreaks(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = w.Write([]byte("short"))
	}))
	defer server.Close()

	_, err := post(context.Background(), jumbo.NewHTTPTransport(2*time.Second, time.Second), server.URL, "{}")

	if err == nil {
		t.Fatal("expected a read error")
	}
}

func TestTheClientWorksAgainstARealHTTPServer(t *testing.T) {
	t.Parallel()

	var (
		agent  atomic.Value
		client atomic.Value
		path   atomic.Value
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent.Store(r.Header.Get("User-Agent"))
		client.Store(r.Header.Get("Apollographql-Client-Name"))
		path.Store(r.Method + " " + r.URL.Path)

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"data":{"searchSuggestions":{"keywords":[{"query":"melk","displayText":"melk"}]}}}`))
	}))
	defer server.Close()

	jumboClient, err := jumbo.New(jumbo.WithBaseURL(server.URL), jumbo.WithRequestInterval(0), jumbo.WithUserAgent("it-test/1"), jumbo.WithClientName("it-test"))
	mustNoError(t, err)

	suggestions, err := jumboClient.Products().Suggest(context.Background(), "mel")
	mustNoError(t, err)

	equal(t, len(suggestions), 1)
	equal(t, suggestions[0].Query, "melk")
	equal(t, agent.Load().(string), "it-test/1")
	equal(t, client.Load().(string), "it-test")
	equal(t, path.Load().(string), "POST /api/graphql")
}

func TestTheClientReportsAnHTTPServerThatRedirectsOrBlocks(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Mode") == "" && strings.HasSuffix(r.URL.Path, "/graphql") {
			http.Redirect(w, r, "https://elsewhere.example/", http.StatusFound)

			return
		}

		http.Error(w, "no", http.StatusForbidden)
	}))
	defer server.Close()

	client, err := jumbo.New(jumbo.WithBaseURL(server.URL), jumbo.WithRequestInterval(0))
	mustNoError(t, err)

	_, err = client.Products().Suggest(context.Background(), "mel")

	equal(t, expectReason(t, err, jumbo.ReasonUpstream).Status, 302)
}

func TestSystemClockSleepsAndHonoursCancellation(t *testing.T) {
	t.Parallel()

	var clock jumbo.SystemClock

	before := time.Now()
	mustNoError(t, clock.Sleep(context.Background(), 10*time.Millisecond))

	if time.Since(before) < 10*time.Millisecond {
		t.Fatal("slept too short")
	}

	if clock.Now().Before(before) {
		t.Fatal("Now went backwards")
	}

	mustNoError(t, clock.Sleep(context.Background(), 0))
	mustNoError(t, clock.Sleep(context.Background(), -time.Second))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := clock.Sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestResponseHelpers(t *testing.T) {
	t.Parallel()

	response := jumbo.NewResponse(204, "").WithHeader("A", "1").WithHeader("a", "2")

	equal(t, response.Header("A"), "1")
	equal(t, response.Header("missing"), "")
	equal(t, response.String(), "jumbo.Response{204 body: 0 bytes}")
}
