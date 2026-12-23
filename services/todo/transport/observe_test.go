package transport_test

import (
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace/noop"
)

// metrics returns the body of /metrics, asked without a token.
func (a app) metrics(t *testing.T) string {
	t.Helper()
	got := a.send(t, "", "GET", "/metrics", "")
	if got.status != 200 {
		t.Fatalf("GET /metrics = %d, want 200", got.status)
	}
	return got.raw
}

// wantLines fails the test for every line that body does not have.
func wantLines(t *testing.T, body string, lines ...string) {
	t.Helper()
	for _, line := range lines {
		if !strings.Contains(body, line+"\n") {
			t.Errorf("/metrics has no line %q:\n%s", line, body)
		}
	}
}

func TestMetricsCountARequestUnderItsRoutePattern(t *testing.T) {
	a := newApp(t)
	const id = "33333333-3333-3333-3333-333333333333"
	a.send(t, bearer(t, alice), "GET", "/v1/todos/"+id, "")

	body := a.metrics(t)

	wantLines(t, body,
		`http_requests_total{method="GET",route="/v1/todos/{id}",status="404"} 1`,
		`http_request_duration_seconds_count{method="GET",route="/v1/todos/{id}",status="404"} 1`)
	if strings.Contains(body, id) || strings.Contains(body, alice) {
		t.Errorf("/metrics holds an id:\n%s", body)
	}
}

func TestMetricsCountRefusedRequests(t *testing.T) {
	a := newApp(t)
	a.send(t, "", "DELETE", "/v1/todos/1", "")
	for range 61 {
		a.send(t, bearer(t, alice), "GET", "/v1/todos", "")
	}

	wantLines(t, a.metrics(t),
		`http_requests_total{method="DELETE",route="/v1/todos/{id}",status="401"} 1`,
		`http_requests_total{method="GET",route="/v1/todos",status="200"} 60`,
		`http_requests_total{method="GET",route="/v1/todos",status="429"} 1`)
}

func TestMetricsHoldNoRawPathsOrMethods(t *testing.T) {
	a := newApp(t)
	a.send(t, "", "GET", "/secret-path", "")
	a.send(t, "", "PUT", "/v1/todos", "") // known address, wrong method
	a.send(t, "", "MADEUP", "/secret-path", "")

	body := a.metrics(t)

	wantLines(t, body,
		`http_requests_total{method="GET",route="other",status="404"} 1`,
		`http_requests_total{method="PUT",route="other",status="405"} 1`,
		`http_requests_total{method="other",route="other",status="404"} 1`)
	if strings.Contains(body, "secret-path") || strings.Contains(body, "MADEUP") {
		t.Errorf("/metrics holds text chosen by the client:\n%s", body)
	}
}

func TestMetricsDoNotCountThemselvesAndAreNotLimited(t *testing.T) {
	a := newApp(t)
	for range 70 {
		a.metrics(t) // fails unless the answer is 200
	}

	if body := a.metrics(t); strings.Contains(body, "/metrics") || strings.Contains(body, `route="other"`) {
		t.Errorf("/metrics counted itself:\n%s", body)
	}
}

// recordSpans keeps the spans of this test in memory.
func recordSpans(t *testing.T) *tracetest.InMemoryExporter {
	t.Helper()
	spans := tracetest.NewInMemoryExporter()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSyncer(spans)))
	t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })
	return spans
}

func TestARequestIsASpanWithTheRateLimitCheckInside(t *testing.T) {
	spans := recordSpans(t)
	a := newApp(t)

	a.send(t, bearer(t, alice), "GET", "/v1/todos/33333333-3333-3333-3333-333333333333", "")

	got := spans.GetSpans()
	if len(got) != 2 {
		t.Fatalf("%d spans, want 2: %+v", len(got), got)
	}
	// A child ends before its parent, so it comes first.
	child, request := got[0], got[1]
	if request.Name != "GET /v1/todos/{id}" || child.Name != "rate limit check" {
		t.Errorf("span names = %q and %q", request.Name, child.Name)
	}
	if child.Parent.SpanID() != request.SpanContext.SpanID() {
		t.Error("the rate limit check is not a child of the request span")
	}
}

func TestSpansHoldNoHeadersBodiesOrTokens(t *testing.T) {
	spans := recordSpans(t)
	a := newApp(t)

	a.send(t, bearer(t, alice), "POST", "/v1/todos", `{"title":"private title"}`)
	a.send(t, "Bearer private-token", "GET", "/private-path?q=private-query", "")

	got := spans.GetSpans()
	for _, span := range got {
		// Everything that a span can carry text in.
		if len(span.Attributes) != 0 || len(span.Events) != 0 || len(span.Links) != 0 ||
			span.Status.Description != "" || strings.Contains(span.Name, "private") {
			t.Errorf("span %q carries request data: %+v", span.Name, span)
		}
	}
	if len(got) == 0 || got[len(got)-1].Name != "GET other" {
		t.Errorf("an unknown address is not a span named %q: %+v", "GET other", got)
	}
}
