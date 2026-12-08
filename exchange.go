package jumbo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/NiekNijland/jumbo-go/internal/jsontree"
	"github.com/NiekNijland/jumbo-go/internal/retryafter"
)

const (
	// The path below is the only one the client ever requests.
	graphQLPath       = "/api/graphql"
	maxRetryAfter     = 2 * time.Second
	defaultRetryAfter = time.Second
	connectionBackoff = 250 * time.Millisecond

	keyInput       = "input"
	keySearchTerms = "searchTerms"
	keyOffSet      = "offSet"
	keyLimit       = "limit"
)

var extensionCodePattern = regexp.MustCompile(`^[A-Z_]{1,64}$`)

// member is one entry of an ordered JSON object.
type member struct {
	key   string
	value any
}

// object is a JSON object that keeps the order of its members, which the variables of a document need.
type object []member

// MarshalJSON writes the members in order, {} when there are none.
func (o object) MarshalJSON() ([]byte, error) {
	var buffer bytes.Buffer

	buffer.WriteByte('{')

	for index, entry := range o {
		if index > 0 {
			buffer.WriteByte(',')
		}

		key, err := marshalPlain(entry.key)
		if err != nil {
			return nil, err
		}

		value, err := marshalPlain(entry.value)
		if err != nil {
			return nil, err
		}

		buffer.Write(key)
		buffer.WriteByte(':')
		buffer.Write(value)
	}

	buffer.WriteByte('}')

	return buffer.Bytes(), nil
}

// marshalPlain encodes a value without escaping HTML characters.
func marshalPlain(value any) ([]byte, error) {
	var buffer bytes.Buffer

	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)

	if err := encoder.Encode(value); err != nil {
		return nil, fmt.Errorf("encoding JSON: %w", err)
	}

	return bytes.TrimRight(buffer.Bytes(), "\n"), nil
}

// exchanger is the resilience layer around one Transport and the only place that talks GraphQL.
// Everything is a read: the single endpoint is POST {BaseURL}/api/graphql, requests are spaced across
// the client, retries are bounded, redirects are never followed, statuses and GraphQL errors are mapped
// to fixed messages, and a block is reported, never bypassed.
type exchanger struct {
	transport Transport
	clock     Clock
	cfg       Config
	gate      chan struct{}
	lastEnd   time.Time
	hasLast   bool
}

func newExchanger(transport Transport, clock Clock, cfg Config) *exchanger {
	return &exchanger{transport: transport, clock: clock, cfg: cfg, gate: make(chan struct{}, 1)}
}

type attemptResult struct {
	response     Response
	transportErr error
	stop         *Error
}

// once performs one transport call, spaced from the end of the previous exchange. Calls of one client
// are serialised so the spacing holds for concurrent callers too.
func (e *exchanger) once(ctx context.Context, request Request) attemptResult {
	if ctx.Err() != nil {
		return attemptResult{stop: cancelled(ctx)}
	}

	select {
	case e.gate <- struct{}{}:
	case <-ctx.Done():
		return attemptResult{stop: cancelled(ctx)}
	}

	defer func() { <-e.gate }()

	if err := e.pace(ctx); err != nil {
		return attemptResult{stop: err}
	}

	response, err := e.transport.Do(ctx, request)
	e.lastEnd = e.clock.Now()
	e.hasLast = true

	return attemptResult{response: response, transportErr: err}
}

func (e *exchanger) pace(ctx context.Context) *Error {
	interval := e.cfg.RequestInterval
	if interval <= 0 || !e.hasLast {
		return nil
	}

	if wait := interval - e.clock.Now().Sub(e.lastEnd); wait > 0 {
		return e.sleep(ctx, wait)
	}

	return nil
}

func (e *exchanger) sleep(ctx context.Context, wait time.Duration) *Error {
	if err := e.clock.Sleep(ctx, wait); err != nil {
		return connectionFailure(errors.Join(ctx.Err(), err))
	}

	return nil
}

// query runs one document and returns the data object. A non-empty errors array fails the whole call.
func (e *exchanger) query(ctx context.Context, document string, variables object) (*jsontree.Object, error) {
	body, err := marshalPlain(object{{"query", document}, {"variables", variables}})
	if err != nil {
		return nil, err
	}

	response, err := e.exchange(ctx, body)
	if err != nil {
		return nil, err
	}

	return e.data(response)
}

// exchange performs one read with spacing and retries. It returns the final response of any status;
// only a failure to get a response is an error.
func (e *exchanger) exchange(ctx context.Context, body []byte) (Response, error) {
	request := Request{
		Method: http.MethodPost,
		URL:    e.cfg.BaseURL + graphQLPath,
		Headers: []Header{
			{Name: "Content-Type", Value: "application/json"},
			{Name: "Accept", Value: "application/json"},
			{Name: "User-Agent", Value: e.cfg.UserAgent},
			{Name: "apollographql-client-name", Value: e.cfg.ClientName},
			{Name: "apollographql-client-version", Value: e.cfg.ClientVersion},
		},
		Body: body,
	}
	attempts := e.cfg.attempts()

	for attempt := 1; ; attempt++ {
		result := e.once(ctx, request)

		switch {
		case result.stop != nil:
			return Response{}, result.stop
		case result.transportErr != nil:
			if failure := e.transportFailure(ctx, result.transportErr, attempt, attempts); failure != nil {
				return Response{}, failure
			}
		default:
			wait, retry := e.retryWait(result.response, attempt, attempts)
			if !retry {
				return result.response, nil
			}

			if err := e.sleep(ctx, wait); err != nil {
				return Response{}, err
			}
		}
	}
}

// transportFailure decides after a failed transport call: nil means "retry", after sleeping.
func (e *exchanger) transportFailure(ctx context.Context, cause error, attempt, attempts int) *Error {
	switch {
	case errors.Is(cause, ErrResponseTooLarge):
		return tooLarge(0)
	case ctx.Err() != nil:
		return cancelled(ctx)
	case attempt >= attempts:
		return connectionFailure(nil)
	}

	return e.sleep(ctx, connectionBackoff*time.Duration(attempt))
}

func (e *exchanger) retryWait(response Response, attempt, attempts int) (time.Duration, bool) {
	transient := response.Status >= http.StatusInternalServerError || response.Status == http.StatusTooManyRequests
	if !transient || attempt >= attempts {
		return 0, false
	}

	after, has := e.retryAfter(response)
	if has && after > maxRetryAfter {
		return 0, false
	}

	if !has {
		return defaultRetryAfter, true
	}

	return after, true
}

func (e *exchanger) retryAfter(response Response) (time.Duration, bool) {
	seconds, ok := retryafter.Parse(response.Header("retry-after"), e.clock.Now())
	if !ok {
		return 0, false
	}

	return time.Duration(seconds) * time.Second, true
}

// failure maps a non-success response to an Error.
func (e *exchanger) failure(response Response) *Error {
	after, has := e.retryAfter(response)

	return httpFailure(response.Status, after, has)
}

func successful(response Response) bool {
	return response.Status >= http.StatusOK && response.Status < http.StatusMultipleChoices
}

// data maps a final response to the data object of the answer.
func (e *exchanger) data(response Response) (*jsontree.Object, error) {
	isJSON := strings.Contains(strings.ToLower(response.Header("content-type")), "json")

	if response.Status == http.StatusBadRequest && isJSON {
		if len(response.Body) > MaxResponseBytes {
			return nil, tooLarge(response.Status)
		}

		if err := failOnErrors(decode(response.Body), response.Status); err != nil {
			return nil, err
		}
	}

	if !successful(response) {
		return nil, e.failure(response)
	}

	if !isJSON {
		return nil, accessDenied(response.Status)
	}

	if len(response.Body) > MaxResponseBytes {
		return nil, tooLarge(response.Status)
	}

	decoded := decode(response.Body)
	if decoded == nil {
		return nil, notJSON(response.Status)
	}

	if err := failOnErrors(decoded, response.Status); err != nil {
		return nil, err
	}

	root, err := asObject(decoded)
	if err != nil {
		return nil, err
	}

	return asObject(root.Get("data"))
}

// decode parses a body, nil when it is not valid JSON (or the literal null).
func decode(body []byte) any {
	value, err := jsontree.Parse(string(body), jsontree.MaxDepth)
	if err != nil {
		return nil
	}

	return value
}

// failOnErrors returns the mapped error when the decoded body carries a non-empty errors array. Upstream
// messages, paths and stack traces are dropped; only an extension code of capital letters and underscores
// is carried over, and an authentication code wins over any other code.
func failOnErrors(decoded any, status int) error {
	root, ok := decoded.(*jsontree.Object)
	if !ok {
		return nil
	}

	var codes []string

	switch errs := root.Get("errors").(type) {
	case []any:
		if len(errs) == 0 {
			return nil
		}

		codes = errorCodes(errs)
	case *jsontree.Object:
		if errs.Len() == 0 {
			return nil
		}

		codes = errorCodes(objectValues(errs))
	default:
		return nil
	}

	for _, code := range codes {
		if isAuthenticationCode(code) {
			return graphQLFailure(code, true, status)
		}
	}

	if len(codes) > 0 {
		return graphQLFailure(codes[0], false, status)
	}

	return graphQLFailure("", false, status)
}

func objectValues(object *jsontree.Object) []any {
	values := make([]any, 0, object.Len())

	for _, key := range object.Keys() {
		values = append(values, object.Get(key))
	}

	return values
}

// errorCodes returns the valid top-level extension codes in order. Nested codes are never read.
func errorCodes(errs []any) []string {
	codes := make([]string, 0, len(errs))

	for _, item := range errs {
		entry, ok := item.(*jsontree.Object)
		if !ok {
			continue
		}

		extensions, ok := entry.Get("extensions").(*jsontree.Object)
		if !ok {
			continue
		}

		if code, ok := extensions.Get("code").(string); ok && extensionCodePattern.MatchString(code) {
			codes = append(codes, code)
		}
	}

	return codes
}

func isAuthenticationCode(code string) bool {
	return code == "UNAUTHENTICATED" || code == "UNAUTHORIZED" || code == "FORBIDDEN"
}
