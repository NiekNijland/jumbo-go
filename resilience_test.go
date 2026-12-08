package jumbo_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/internal/jsontree"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

const testDocument = "query SdkTest { ok }"

const (
	connectionMessage = "Cannot reach Jumbo. Check connectivity and the user agent: Jumbo resets clients with a generic user agent and may block non-Dutch networks."
	unexpectedShape   = "Jumbo returned an unexpected response shape. The upstream contract may have changed."
	graphqlMessage    = "Jumbo rejected the GraphQL operation."
)

func okReply() jumbotest.Reply {
	return jumbotest.JSON(200, `{"data":{"ok":true}}`)
}

func rawQuery(h *jumbotest.Harness, variables ...[2]any) (*jsontree.Object, error) {
	return jumbo.RawQuery(context.Background(), h.Client, testDocument, variables...)
}

func queueHarness(t *testing.T, opts ...jumbo.Option) *jumbotest.Harness {
	t.Helper()

	return spacedHarness(t, opts...)
}

func TestRequestsAreGraphQLPostsWithHonestHeadersAndNoCookies(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(okReply())

	data, err := rawQuery(h, [2]any{"sku", "x"})
	mustNoError(t, err)
	equal(t, data.Get("ok"), any(true))

	request := h.Transport.Requests()[0]
	equal(t, request.Method, "POST")
	equal(t, request.URL, "https://www.jumbo.com/api/graphql")
	equal(t, string(request.Body), `{"query":"query SdkTest { ok }","variables":{"sku":"x"}}`)

	names := make([]string, 0, len(request.Headers))
	values := make([]string, 0, len(request.Headers))

	for _, header := range request.Headers {
		names = append(names, header.Name)
		values = append(values, header.Value)
	}

	equalSlice(t, names, []string{"Content-Type", "Accept", "User-Agent", "apollographql-client-name", "apollographql-client-version"})
	equalSlice(t, values, []string{"application/json", "application/json", "jumbo-go/0.1.0 (read-only)", "jumbo-go", "0.1.0"})
}

func TestEmptyVariablesSerialiseAsAnObject(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(okReply())

	_, err := rawQuery(h)
	mustNoError(t, err)

	equal(t, string(h.Transport.Requests()[0].Body), `{"query":"query SdkTest { ok }","variables":{}}`)
}

func TestSlashesUnicodeAndHTMLCharactersInVariablesAreNotEscaped(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(okReply())

	_, err := rawQuery(h, [2]any{"q", "crème/brûlée <b>&"})
	mustNoError(t, err)

	contains(t, string(h.Transport.Requests()[0].Body), `"q":"crème/brûlée <b>&"`)
}

func TestConfiguredIdentificationAndBaseURLAreUsed(t *testing.T) {
	t.Parallel()

	h := queueHarness(t,
		jumbo.WithUserAgent("my-app/2 (+https://example.com)"),
		jumbo.WithClientName("my-app"),
		jumbo.WithClientVersion("2.0"),
		jumbo.WithBaseURL("http://localhost:8080/"),
	)
	h.Transport.Queue(okReply())

	_, err := rawQuery(h)
	mustNoError(t, err)

	request := h.Transport.Requests()[0]
	equal(t, request.URL, "http://localhost:8080/api/graphql")
	equal(t, request.Header("User-Agent"), "my-app/2 (+https://example.com)")
	equal(t, request.Header("apollographql-client-name"), "my-app")
	equal(t, request.Header("APOLLOGRAPHQL-CLIENT-VERSION"), "2.0")
	equal(t, request.Header("X-Missing"), "")
}

func TestRequestsAreSpacedWithTheExactSleepSequence(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(okReply(), okReply(), okReply())

	for range 3 {
		_, err := rawQuery(h)
		mustNoError(t, err)
	}

	equalSlice(t, sleepsMillis(h.Clock), []int64{300, 300})
}

func TestSpacingIsMeasuredFromTheEndOfThePreviousExchange(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(okReply(), okReply(), okReply())

	_, err := rawQuery(h)
	mustNoError(t, err)
	h.Clock.Advance(120 * time.Millisecond)

	_, err = rawQuery(h)
	mustNoError(t, err)
	h.Clock.Advance(400 * time.Millisecond)

	_, err = rawQuery(h)
	mustNoError(t, err)

	equalSlice(t, sleepsMillis(h.Clock), []int64{180})
}

func TestSpacingCanBeDisabled(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.Transport.Queue(okReply(), okReply())

	for range 2 {
		_, err := rawQuery(h)
		mustNoError(t, err)
	}

	equal(t, len(h.Clock.Sleeps()), 0)
}

func TestAConnectionErrorIsRetriedAfter250MsTimesTheAttemptThenSpacing(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.Fail(jumbotest.ErrConnection), okReply())

	_, err := rawQuery(h)
	mustNoError(t, err)

	equalSlice(t, sleepsMillis(h.Clock), []int64{250, 50})
	equal(t, len(h.Transport.Requests()), 2)
}

func TestConnectionErrorsExhaustTheAttemptsWithAFixedMessage(t *testing.T) {
	t.Parallel()

	h := queueHarness(t, jumbo.WithReadAttempts(3))
	h.Transport.Queue(
		jumbotest.Fail(errors.New("secret detail")),
		jumbotest.Fail(jumbotest.ErrConnection),
		jumbotest.Fail(jumbotest.ErrConnection),
	)

	_, err := rawQuery(h)
	apiErr := expectReason(t, err, jumbo.ReasonConnection)

	equal(t, apiErr.Message, connectionMessage)
	equal(t, apiErr.Status, 0)
	equal(t, apiErr.Cause, nil)
	equalSlice(t, sleepsMillis(h.Clock), []int64{250, 50, 500})
	equal(t, len(h.Transport.Requests()), 3)
	notContains(t, fmt.Sprintf("%v %+v %#v", err, err, apiErr), "secret detail")
}

func TestAnUnscriptedRequestIsAConnectionError(t *testing.T) {
	t.Parallel()

	h := newHarness(t, jumbo.WithReadAttempts(1))

	_, err := rawQuery(h)

	requireReason(t, err, jumbo.ReasonConnection)
	equal(t, len(h.Transport.Requests()), 1)
}

func TestServerErrorsAreRetriedOnceByDefaultSleepingOneSecond(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.Respond(jumbo.NewResponse(503, "")), okReply())

	_, err := rawQuery(h)
	mustNoError(t, err)

	equalSlice(t, sleepsMillis(h.Clock), []int64{1000})
}

func TestAShortRetryAfterIsSleptAndALongOneIsReturnedNotSlept(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.Respond(jumbo.NewResponse(429, "").WithHeader("Retry-After", "2")), okReply())

	_, err := rawQuery(h)
	mustNoError(t, err)
	equalSlice(t, sleepsMillis(h.Clock), []int64{2000})

	h = queueHarness(t)
	h.Transport.Queue(jumbotest.Respond(jumbo.NewResponse(429, "").WithHeader("Retry-After", "3")))

	_, err = rawQuery(h)
	apiErr := expectReason(t, err, jumbo.ReasonRateLimited)

	equal(t, apiErr.RetryAfter, 3*time.Second)
	equal(t, apiErr.HasRetryAfter, true)
	equal(t, apiErr.Status, 429)
	equal(t, apiErr.Message, "Jumbo request failed (HTTP 429).")
	equal(t, len(h.Clock.Sleeps()), 0)
	equal(t, len(h.Transport.Requests()), 1)
}

func TestAnHTTPDateRetryAfterIsMeasuredAgainstTheClock(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	date := h.Clock.Now().Add(2 * time.Second).UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
	h.Transport.Queue(jumbotest.Respond(jumbo.NewResponse(503, "").WithHeader("Retry-After", date)), okReply())

	_, err := rawQuery(h)
	mustNoError(t, err)

	equalSlice(t, sleepsMillis(h.Clock), []int64{2000})
}

func TestServerErrorsAfterTheLastAttemptAreUpstreamErrors(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.Respond(jumbo.NewResponse(502, "")), jumbotest.Respond(jumbo.NewResponse(502, "")))

	_, err := rawQuery(h)
	apiErr := expectReason(t, err, jumbo.ReasonUpstream)

	equal(t, apiErr.Message, "Jumbo request failed (HTTP 502).")
	equal(t, apiErr.Status, 502)
	equal(t, apiErr.HasRetryAfter, false)
	equal(t, len(h.Transport.Requests()), 2)
}

func TestASingleAttemptIsMadeWhenReadAttemptsIsOne(t *testing.T) {
	t.Parallel()

	h := queueHarness(t, jumbo.WithReadAttempts(1))
	h.Transport.Queue(jumbotest.Respond(jumbo.NewResponse(500, "")))

	_, err := rawQuery(h)

	requireReason(t, err, jumbo.ReasonUpstream)
	equal(t, len(h.Clock.Sleeps()), 0)
}

func TestA403IsAccessDeniedAndNeverRetried(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.Respond(jumbo.NewResponse(403, "Access Denied")), okReply())

	_, err := rawQuery(h)
	apiErr := expectReason(t, err, jumbo.ReasonAccessDenied)

	equal(t, apiErr.Message, "Jumbo denied the request (HTTP 403). Bypassing bot protection is not supported.")
	equal(t, apiErr.Status, 403)
	equal(t, len(h.Transport.Requests()), 1)
	equal(t, len(h.Clock.Sleeps()), 0)
}

func TestStatusMappingNeverRetriesOrFollows(t *testing.T) {
	t.Parallel()

	cases := []struct {
		status  int
		reason  jumbo.Reason
		message string
	}{
		{401, jumbo.ReasonAuthentication, "Jumbo rejected the request as unauthenticated (HTTP 401)."},
		{404, jumbo.ReasonNotFound, "Jumbo request failed (HTTP 404)."},
		{400, jumbo.ReasonUpstream, "Jumbo request failed (HTTP 400)."},
		{418, jumbo.ReasonUpstream, "Jumbo request failed (HTTP 418)."},
		{301, jumbo.ReasonUpstream, "Jumbo redirected the request. Redirects are not followed."},
		{307, jumbo.ReasonUpstream, "Jumbo redirected the request. Redirects are not followed."},
	}

	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.status), func(t *testing.T) {
			t.Parallel()

			h := queueHarness(t)
			failing := jumbo.NewResponse(tc.status, "upstream body text").WithHeader("Location", "https://elsewhere.example/").WithHeader("Content-Type", "text/html")
			h.Transport.Queue(jumbotest.Respond(failing), okReply())

			_, err := rawQuery(h)
			apiErr := expectReason(t, err, tc.reason)

			equal(t, apiErr.Message, tc.message)
			equal(t, apiErr.Status, tc.status)
			equal(t, len(h.Transport.Requests()), 1)
			notContains(t, fmt.Sprintf("%v %+v %#v", err, err, apiErr), "upstream body text")
		})
	}
}

func TestASuccessThatIsNotJSONIsAChallengeOrUnexpectedContent(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.HTML(200, "<html><title>Just a moment...</title></html>"), okReply())

	_, err := rawQuery(h)
	apiErr := expectReason(t, err, jumbo.ReasonAccessDenied)

	equal(t, apiErr.Message, "Jumbo returned a challenge or unexpected content (HTTP 200). Bypassing bot protection is not supported.")
	equal(t, apiErr.Status, 200)
	equal(t, len(h.Transport.Requests()), 1)
}

func TestAMissingContentTypeIsUnexpectedContent(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.Respond(jumbo.NewResponse(200, `{"data":{}}`)))

	_, err := rawQuery(h)

	requireReason(t, err, jumbo.ReasonAccessDenied)
}

func TestJSONThatDoesNotParseIsInvalidResponse(t *testing.T) {
	t.Parallel()

	for _, body := range []string{"{broken", "", "null"} {
		h := queueHarness(t)
		h.Transport.Queue(jumbotest.JSON(200, body))

		_, err := rawQuery(h)
		apiErr := expectReason(t, err, jumbo.ReasonInvalidResponse)

		equal(t, apiErr.Message, "Jumbo returned a non-JSON response.")
		equal(t, apiErr.Status, 200)
	}
}

func TestABodyWithoutADataObjectIsInvalidResponse(t *testing.T) {
	t.Parallel()

	for _, body := range []string{"[]", "5", "{}", `{"data":null}`, `{"data":[1]}`, `{"data":"x"}`, `"x"`} {
		h := queueHarness(t)
		h.Transport.Queue(jumbotest.JSON(200, body))

		_, err := rawQuery(h)

		equal(t, expectReason(t, err, jumbo.ReasonInvalidResponse).Message, unexpectedShape)
	}
}

func TestAnEmptyDataObjectIsReturned(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.JSON(200, `{"data":{}}`))

	data, err := rawQuery(h)
	mustNoError(t, err)

	equal(t, data.Len(), 0)
}

func TestAnOversizedBodyIsInvalidResponse(t *testing.T) {
	t.Parallel()

	huge := strings.Repeat("a", jumbo.MaxResponseBytes+1)

	for _, status := range []int{200, 400} {
		h := queueHarness(t)
		h.Transport.Queue(jumbotest.JSON(status, huge))

		_, err := rawQuery(h)
		apiErr := expectReason(t, err, jumbo.ReasonInvalidResponse)

		equal(t, apiErr.Message, "The Jumbo response is too large.")
		equal(t, apiErr.Status, status)
	}
}

func TestATransferStoppedByTheTransportIsTooLargeAndNotRetried(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.Fail(jumbo.ErrResponseTooLarge), okReply())

	_, err := rawQuery(h)
	apiErr := expectReason(t, err, jumbo.ReasonInvalidResponse)

	equal(t, apiErr.Message, "The Jumbo response is too large.")
	equal(t, len(h.Transport.Requests()), 1)
}

func TestGraphQLErrorsFailTheWholeCallEvenWithPartialData(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.JSON(200, `{"data":{"ok":true},"errors":[{"message":"boom","extensions":{"code":"INTERNAL_SERVER_ERROR"}}]}`))

	_, err := rawQuery(h)
	apiErr := expectReason(t, err, jumbo.ReasonGraphQL)

	equal(t, apiErr.Message, "Jumbo rejected the GraphQL operation (code INTERNAL_SERVER_ERROR).")
	equal(t, apiErr.Status, 200)
}

func TestAnEmptyErrorsArrayIsNotAnError(t *testing.T) {
	t.Parallel()

	for _, errs := range []string{"[]", "{}", "null", `"x"`, "5"} {
		h := queueHarness(t)
		h.Transport.Queue(jumbotest.JSON(200, `{"data":{"ok":true},"errors":`+errs+`}`))

		data, err := rawQuery(h)
		mustNoError(t, err)
		equal(t, data.Get("ok"), any(true))
	}
}

func TestGraphQLErrorMappingUsesFixedMessages(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		errors  string
		reason  jumbo.Reason
		message string
	}{
		{"no code", `[{"message":"x"}]`, jumbo.ReasonGraphQL, graphqlMessage},
		{"extensions without code", `[{"message":"x","extensions":{"response":{}}}]`, jumbo.ReasonGraphQL, graphqlMessage},
		{"empty extensions object", `[{"extensions":{}}]`, jumbo.ReasonGraphQL, graphqlMessage},
		{"extensions is a list", `[{"extensions":[]}]`, jumbo.ReasonGraphQL, graphqlMessage},
		{"code is a number", `[{"extensions":{"code":42}}]`, jumbo.ReasonGraphQL, graphqlMessage},
		{"lower case code", `[{"extensions":{"code":"secret-service-name"}}]`, jumbo.ReasonGraphQL, graphqlMessage},
		{"code with a message", `[{"extensions":{"code":"FAILED: checkout-service at /opt/app"}}]`, jumbo.ReasonGraphQL, graphqlMessage},
		{"code too long", `[{"extensions":{"code":"` + strings.Repeat("A", 65) + `"}}]`, jumbo.ReasonGraphQL, graphqlMessage},
		{"nested code is never read", `[{"extensions":{"response":{"code":"NESTED_CODE"}}}]`, jumbo.ReasonGraphQL, graphqlMessage},
		{"errors are strings", `["boom","bang"]`, jumbo.ReasonGraphQL, graphqlMessage},
		{"errors is an object", `{"0":{"extensions":{"code":"AS_OBJECT"}}}`, jumbo.ReasonGraphQL, "Jumbo rejected the GraphQL operation (code AS_OBJECT)."},
		{"plain code", `[{"extensions":{"code":"DOWNSTREAM_SERVICE_ERROR"}}]`, jumbo.ReasonGraphQL, "Jumbo rejected the GraphQL operation (code DOWNSTREAM_SERVICE_ERROR)."},
		{"first valid code wins", `[{"extensions":{"code":"bad"}},{"extensions":{"code":"FIRST"}},{"extensions":{"code":"SECOND"}}]`, jumbo.ReasonGraphQL, "Jumbo rejected the GraphQL operation (code FIRST)."},
		{"unauthenticated", `[{"extensions":{"code":"UNAUTHENTICATED"}}]`, jumbo.ReasonAuthentication, "Jumbo requires authentication for this operation (code UNAUTHENTICATED)."},
		{"unauthorized", `[{"extensions":{"code":"UNAUTHORIZED"}}]`, jumbo.ReasonAuthentication, "Jumbo requires authentication for this operation (code UNAUTHORIZED)."},
		{"forbidden", `[{"extensions":{"code":"FORBIDDEN"}}]`, jumbo.ReasonAuthentication, "Jumbo requires authentication for this operation (code FORBIDDEN)."},
		{"authentication wins", `[{"extensions":{"code":"OTHER"}},{"extensions":{"code":"FORBIDDEN"}}]`, jumbo.ReasonAuthentication, "Jumbo requires authentication for this operation (code FORBIDDEN)."},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			h := queueHarness(t)
			h.Transport.Queue(jumbotest.JSON(200, `{"data":null,"errors":`+tc.errors+`}`))

			_, err := rawQuery(h)

			equal(t, expectReason(t, err, tc.reason).Message, tc.message)
			equal(t, len(h.Transport.Requests()), 1)
		})
	}
}

func TestA400WithAGraphQLErrorsBodyIsAGraphQLError(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.JSON(400, readFixture(t, "error-validation-400.json")))

	_, err := rawQuery(h)
	apiErr := expectReason(t, err, jumbo.ReasonGraphQL)

	equal(t, apiErr.Message, "Jumbo rejected the GraphQL operation (code VALIDATION_INVALID_TYPE_VARIABLE).")
	equal(t, apiErr.Status, 400)
	notContains(t, apiErr.Message, "limit")
}

func TestTheRealErrorFixturesNeverLeakUpstreamText(t *testing.T) {
	t.Parallel()

	cases := []struct {
		fixture string
		status  int
		reason  jumbo.Reason
		message string
	}{
		{"error-unauthenticated.json", 200, jumbo.ReasonAuthentication, "Jumbo requires authentication for this operation (code UNAUTHENTICATED)."},
		{"error-downstream-200.json", 200, jumbo.ReasonGraphQL, graphqlMessage},
		{"error-no-client-headers.json", 400, jumbo.ReasonGraphQL, graphqlMessage},
		{"error-validation-400.json", 400, jumbo.ReasonGraphQL, "Jumbo rejected the GraphQL operation (code VALIDATION_INVALID_TYPE_VARIABLE)."},
	}

	leaks := []string{"checkout-service", "stacktrace", "/opt/app", "node_modules", "product-search", "Subgraph", "must not be blank", "client headers", "found JSON string"}

	for _, tc := range cases {
		h := queueHarness(t)
		h.Transport.Queue(jumbotest.JSON(tc.status, readFixture(t, tc.fixture)))

		_, err := rawQuery(h)
		apiErr := expectReason(t, err, tc.reason)

		equal(t, apiErr.Message, tc.message)

		dump := fmt.Sprintf("%v %+v %#v %v", err, err, apiErr, *apiErr)

		for _, leak := range leaks {
			notContains(t, dump, leak)
		}
	}
}

func TestThe401ClientHeadersShapeIsAnAuthenticationError(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.JSON(401, `{"errors":[{"message":"No client headers set"}]}`))

	_, err := rawQuery(h)
	apiErr := expectReason(t, err, jumbo.ReasonAuthentication)

	equal(t, apiErr.Message, "Jumbo rejected the request as unauthenticated (HTTP 401).")
	notContains(t, apiErr.Message, "client headers")
}

func TestAServerErrorWithAnErrorsBodyIsAnUpstreamError(t *testing.T) {
	t.Parallel()

	h := queueHarness(t, jumbo.WithReadAttempts(1))
	h.Transport.Queue(jumbotest.JSON(500, `{"errors":[{"extensions":{"code":"INTERNAL_SERVER_ERROR"}}]}`))

	_, err := rawQuery(h)

	equal(t, expectReason(t, err, jumbo.ReasonUpstream).Message, "Jumbo request failed (HTTP 500).")
}

func TestA400WithoutErrorsOrAnEmptyListIsUpstream(t *testing.T) {
	t.Parallel()

	for _, body := range []string{`{"errors":[]}`, `{}`, `[]`, `broken`} {
		h := queueHarness(t)
		h.Transport.Queue(jumbotest.JSON(400, body))

		_, err := rawQuery(h)

		equal(t, expectReason(t, err, jumbo.ReasonUpstream).Message, "Jumbo request failed (HTTP 400).")
	}
}

func TestTheFakeClientKeepsOneClockForSpacingAndRetries(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.Transport.On(jumbotest.OperationSearchSuggestions, jumbotest.Fail(jumbotest.ErrConnection), jumbotest.Data("searchSuggestions", map[string]any{"keywords": []any{}}))

	suggestions, err := h.Client.Products().Suggest(context.Background(), "mel")
	mustNoError(t, err)

	equal(t, len(suggestions), 0)
	equalSlice(t, sleepsMillis(h.Clock), []int64{250})
}

func TestAReplyFunctionSeesTheRequest(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)

	var seen map[string]any

	h.Transport.Queue(jumbotest.ReplyFunc(func(req jumbo.Request) (jumbo.Response, error) {
		seen = jumbotest.Variables(req)

		return jumbo.NewResponse(200, `{"data":{"ok":true}}`).WithHeader("content-type", "application/json"), nil
	}))

	_, err := rawQuery(h, [2]any{"a", 1})
	mustNoError(t, err)

	equal(t, seen["a"], any(float64(1)))
}

func TestACancelledContextStopsTheCallWithTheContextError(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(jumbotest.ReplyFunc(func(_ jumbo.Request) (jumbo.Response, error) {
		return jumbo.Response{}, context.Canceled
	}))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := jumbo.RawQuery(ctx, h.Client, testDocument)
	apiErr := expectReason(t, err, jumbo.ReasonConnection)

	equal(t, apiErr.Message, connectionMessage)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected the context error in the chain: %v", err)
	}

	if !errors.Is(err, jumbo.ErrConnection) {
		t.Fatalf("expected ErrConnection in the chain: %v", err)
	}
}

func TestACancelledContextDuringSpacingStopsTheCall(t *testing.T) {
	t.Parallel()

	h := queueHarness(t)
	h.Transport.Queue(okReply(), okReply())

	_, err := rawQuery(h)
	mustNoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = jumbo.RawQuery(ctx, h.Client, testDocument)

	requireReason(t, err, jumbo.ReasonConnection)
	equal(t, len(h.Transport.Requests()), 1)
}

func TestSentinelsAndReasonOf(t *testing.T) {
	t.Parallel()

	sentinels := map[jumbo.Reason]error{
		jumbo.ReasonAuthentication:  jumbo.ErrAuthentication,
		jumbo.ReasonAccessDenied:    jumbo.ErrAccessDenied,
		jumbo.ReasonNotFound:        jumbo.ErrNotFound,
		jumbo.ReasonRateLimited:     jumbo.ErrRateLimited,
		jumbo.ReasonUpstream:        jumbo.ErrUpstream,
		jumbo.ReasonConnection:      jumbo.ErrConnection,
		jumbo.ReasonTransport:       jumbo.ErrTransport,
		jumbo.ReasonInvalidResponse: jumbo.ErrInvalidResponse,
		jumbo.ReasonGraphQL:         jumbo.ErrGraphQL,
		jumbo.ReasonInvalidArgument: jumbo.ErrInvalidArgument,
		jumbo.ReasonConfiguration:   jumbo.ErrConfiguration,
	}

	for reason, sentinel := range sentinels {
		err := fmt.Errorf("wrapped: %w", &jumbo.Error{Reason: reason, Message: "x"})

		if !errors.Is(err, sentinel) {
			t.Fatalf("expected %s to match its sentinel", reason)
		}

		got, ok := jumbo.ReasonOf(err)
		equal(t, ok, true)
		equal(t, got, reason)
		equal(t, sentinel.Error(), string(reason))

		for other, otherSentinel := range sentinels {
			if other != reason && errors.Is(err, otherSentinel) {
				t.Fatalf("%s must not match %s", reason, other)
			}
		}
	}

	_, ok := jumbo.ReasonOf(errors.New("plain"))
	equal(t, ok, false)

	if errors.Is(&jumbo.Error{Reason: jumbo.ReasonNotFound, Message: "x"}, errors.New("plain")) {
		t.Fatal("a plain error must not match")
	}
}
