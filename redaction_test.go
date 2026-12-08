package jumbo_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

const secretBody = "SECRET-UPSTREAM-BODY-5f3a"

func TestUpstreamContentNeverReachesMessagesOrDebugOutput(t *testing.T) {
	t.Parallel()

	cases := map[string]jumbotest.Reply{
		"graphql error with message": jumbotest.JSON(200, `{"data":null,"errors":[{"message":"`+secretBody+`","extensions":{"code":"BAD_THING","stacktrace":["`+secretBody+`"]}}]}`),
		"invalid shape":              jumbotest.JSON(200, `{"data":{"product":{"sku":"`+secretBody+`","title":5}}}`),
		"html page":                  jumbotest.Respond(jumbo.NewResponse(503, "<html>"+secretBody+"</html>").WithHeader("Content-Type", "text/html")),
		"challenge":                  jumbotest.Respond(jumbo.NewResponse(403, secretBody).WithHeader("Content-Type", "text/html")),
		"not json":                   jumbotest.JSON(200, secretBody),
		"error in a 400":             jumbotest.JSON(400, `{"errors":[{"message":"`+secretBody+`","extensions":{"code":"lower `+secretBody+`"}}]}`),
		"transport error":            jumbotest.Fail(errors.New(secretBody)),
	}

	for name, reply := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h := newHarness(t, jumbo.WithReadAttempts(1))
			h.Transport.On(jumbotest.OperationProduct, reply)

			_, err := h.Client.Products().Get(context.Background(), "1AB")
			apiErr := expectReason(t, err, expectedReason(name))

			dump := fmt.Sprintf("%v|%+v|%#v|%s|%v|%+v|%#v", err, err, err, err, apiErr, *apiErr, *apiErr)

			notContains(t, dump, secretBody)
			notContains(t, apiErr.Message, secretBody)
		})
	}
}

func expectedReason(name string) jumbo.Reason {
	switch name {
	case "graphql error with message", "error in a 400":
		return jumbo.ReasonGraphQL
	case "invalid shape", "not json":
		return jumbo.ReasonInvalidResponse
	case "html page":
		return jumbo.ReasonUpstream
	case "challenge":
		return jumbo.ReasonAccessDenied
	default:
		return jumbo.ReasonConnection
	}
}

func TestOnlyAWellFormedExtensionCodeIsCarried(t *testing.T) {
	t.Parallel()

	h := newHarness(t, jumbo.WithReadAttempts(1)).SeedGraphQLError(jumbotest.OperationProduct, "lower case with spaces and secrets")

	_, err := h.Client.Products().Get(context.Background(), "1AB")
	apiErr := expectReason(t, err, jumbo.ReasonGraphQL)

	notContains(t, apiErr.Message, "secrets")
	notContains(t, apiErr.Message, "internal detail")
	equal(t, apiErr.Message, "Jumbo rejected the GraphQL operation.")
}

func TestASeededGraphQLErrorSurfacesOnlyTheCode(t *testing.T) {
	t.Parallel()

	h := newHarness(t).SeedGraphQLError(jumbotest.OperationProduct, "UNAUTHENTICATED")

	_, err := h.Client.Products().Get(context.Background(), "1AB")
	apiErr := expectReason(t, err, jumbo.ReasonAuthentication)

	notContains(t, fmt.Sprintf("%v %+v %#v", err, err, apiErr), "internal detail")
}

func TestRequestAndResponseDebugOutputHidesBodiesAndHeaders(t *testing.T) {
	t.Parallel()

	response := jumbo.NewResponse(200, secretBody).WithHeader("Set-Cookie", secretBody)
	request := jumbo.Request{Method: "POST", URL: "https://www.jumbo.com/api/graphql", Body: []byte(secretBody), Headers: []jumbo.Header{{Name: "X-Secret", Value: secretBody}}}

	for _, value := range []any{response, &response, request, &request} {
		for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
			notContains(t, fmt.Sprintf(format, value), secretBody)
		}
	}

	equal(t, request.String(), "jumbo.Request{POST https://www.jumbo.com/api/graphql}")
	equal(t, fmt.Sprintf("%#v", request), "jumbo.Request{POST https://www.jumbo.com/api/graphql}")
}

func TestClientAndConfigDebugOutputShowsOnlyConfigFields(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.Transport.Queue(jumbotest.JSON(200, `{"data":{"secretField":"`+secretBody+`"}}`))

	client := h.Client
	clientValue := *client
	cfg := client.Config()

	for _, value := range []any{client, clientValue, &clientValue, cfg, &cfg} {
		for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
			text := fmt.Sprintf(format, value)

			contains(t, text, "jumbo-go/0.1.0 (read-only)")
			contains(t, text, "RequestInterval")
			notContains(t, text, "transport")
			notContains(t, text, "FakeTransport")
			notContains(t, text, "0x")
		}
	}

	equal(t, strings.HasPrefix(client.String(), "jumbo.Client{jumbo.Config{"), true)

	transportText := fmt.Sprintf("%v %+v %#v", jumbo.NewHTTPTransport(3*time.Second, time.Second), jumbo.NewHTTPTransport(3*time.Second, time.Second), jumbo.NewHTTPTransport(3*time.Second, time.Second))
	notContains(t, transportText, "0x")
}

func TestSearchOptionsDebugOutputShowsOnlySearchFields(t *testing.T) {
	t.Parallel()

	options := searchOptions(t, "melk", jumbo.Limit(10), jumbo.SortBy(jumbo.SortRankA))

	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		text := fmt.Sprintf(format, options)

		contains(t, text, "melk")
		notContains(t, text, "0x")
	}
}

func TestErrorsNeverChainAnythingButAContextError(t *testing.T) {
	t.Parallel()

	h := newHarness(t, jumbo.WithReadAttempts(1))
	h.Transport.Queue(jumbotest.Fail(fmt.Errorf("wrapped: %w", errors.New(secretBody))))

	_, err := jumbo.RawQuery(context.Background(), h.Client, testDocument)

	apiErr := expectReason(t, err, jumbo.ReasonConnection)
	equal(t, apiErr.Cause, nil)
	equal(t, errors.Unwrap(err), nil)
}
