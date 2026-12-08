package jumbotest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"sync"

	jumbo "github.com/NiekNijland/jumbo-go"
)

var operationPattern = regexp.MustCompile(`^query (\w+)`)

// ErrNoReply is returned by a FakeTransport that has no reply for a request. The client reports it as a
// connection error, like any failure to obtain a response.
var ErrNoReply = errors.New("no fake reply for the request")

// ErrConnection is a ready-made transport failure for Fail.
var ErrConnection = errors.New("fake connection failure")

// Responder builds the reply of a FakeTransport from the request.
type Responder func(req jumbo.Request) (jumbo.Response, error)

// Reply is one scripted answer of a FakeTransport: a response, a failure or a function.
type Reply struct {
	response  jumbo.Response
	err       error
	responder Responder
}

// Respond answers with a response.
func Respond(response jumbo.Response) Reply {
	return Reply{response: response}
}

// Fail answers with a transport failure such as ErrConnection or jumbo.ErrResponseTooLarge.
func Fail(err error) Reply {
	return Reply{err: err}
}

// ReplyFunc answers with the result of a function.
func ReplyFunc(responder Responder) Reply {
	return Reply{responder: responder}
}

// JSON answers with a status and a JSON body.
func JSON(status int, body string) Reply {
	return Respond(jumbo.NewResponse(status, body).WithHeader("Content-Type", "application/json; charset=utf-8"))
}

// HTML answers with a status and an HTML body, like a challenge page.
func HTML(status int, body string) Reply {
	return Respond(jumbo.NewResponse(status, body).WithHeader("Content-Type", "text/html; charset=utf-8"))
}

// Data answers HTTP 200 with the GraphQL answer {"data": {field: value}}.
func Data(field string, value any) Reply {
	return JSON(http.StatusOK, jsonText(map[string]any{"data": map[string]any{field: value}}))
}

// GraphQLError answers HTTP 200 with data null and one error that carries an extension code such as
// UNAUTHENTICATED, the way Jumbo reports resolver failures.
func GraphQLError(code string) Reply {
	errorBody := map[string]any{"message": "internal detail that never reaches callers", "extensions": map[string]any{"code": code}}

	return JSON(http.StatusOK, jsonText(map[string]any{"data": nil, "errors": []any{errorBody}}))
}

// FakeTransport is a jumbo.Transport that replays scripted replies and records every request, so the real
// client can be tested without the network. All requests go to one endpoint, so replies are routed by the
// operation name of the document (for example SdkProduct). A reply for an operation is preferred over the
// shared queue. A request without any reply fails with ErrNoReply. It is safe for concurrent use.
type FakeTransport struct {
	mu       sync.Mutex
	queue    []Reply
	routes   map[string][]Reply
	requests []jumbo.Request
}

// NewFakeTransport creates an empty transport.
func NewFakeTransport() *FakeTransport {
	return &FakeTransport{routes: map[string][]Reply{}}
}

// Queue adds replies for any operation, consumed in order.
func (t *FakeTransport) Queue(replies ...Reply) *FakeTransport {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.queue = append(t.queue, replies...)

	return t
}

// On adds replies for one operation (for example OperationProduct), consumed in order and preferred over
// Queue.
func (t *FakeTransport) On(operation string, replies ...Reply) *FakeTransport {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.routes[operation] = append(t.routes[operation], replies...)

	return t
}

// Requests returns the requests received so far.
func (t *FakeTransport) Requests() []jumbo.Request {
	t.mu.Lock()
	defer t.mu.Unlock()

	return append([]jumbo.Request(nil), t.requests...)
}

// RequestsFor returns the requests received for an operation.
func (t *FakeTransport) RequestsFor(operation string) []jumbo.Request {
	var matching []jumbo.Request

	for _, request := range t.Requests() {
		if Operation(request) == operation {
			matching = append(matching, request)
		}
	}

	return matching
}

// Do replays the next scripted reply and records the request.
func (t *FakeTransport) Do(_ context.Context, req jumbo.Request) (jumbo.Response, error) {
	next, ok := t.next(req)
	if !ok {
		return jumbo.Response{}, ErrNoReply
	}

	switch {
	case next.responder != nil:
		return next.responder(req)
	case next.err != nil:
		return jumbo.Response{}, next.err
	default:
		return next.response, nil
	}
}

func (t *FakeTransport) next(req jumbo.Request) (Reply, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.requests = append(t.requests, req)
	operation := Operation(req)

	if replies := t.routes[operation]; len(replies) > 0 {
		t.routes[operation] = replies[1:]

		return replies[0], true
	}

	if len(t.queue) > 0 {
		reply := t.queue[0]
		t.queue = t.queue[1:]

		return reply, true
	}

	return Reply{}, false
}

// Payload returns the decoded JSON body of a request, nil when it is not a JSON object.
func Payload(req jumbo.Request) map[string]any {
	var payload map[string]any
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		return nil
	}

	return payload
}

// Operation returns the operation name of a request, for example SdkProduct ("" when there is none).
func Operation(req jumbo.Request) string {
	query, _ := Payload(req)["query"].(string)

	match := operationPattern.FindStringSubmatch(query)
	if match == nil {
		return ""
	}

	return match[1]
}

// Variables returns the variables a request carried. Numbers are float64.
func Variables(req jumbo.Request) map[string]any {
	variables, _ := Payload(req)["variables"].(map[string]any)

	return variables
}

func jsonText(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "null"
	}

	return string(encoded)
}
