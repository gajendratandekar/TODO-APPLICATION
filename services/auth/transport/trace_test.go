package transport_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace/noop"
)

// recordSpans keeps the spans of apps made after this call in memory.
func recordSpans(t *testing.T) *tracetest.InMemoryExporter {
	t.Helper()
	exporter := tracetest.NewInMemoryExporter()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter)))
	t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })
	return exporter
}

func TestEachRequestIsOneSpanNamedByRoute(t *testing.T) {
	spans := recordSpans(t)
	a := newApp(t)

	a.post(t, "/v1/auth/login", `{"email":"bob@example.com","password":"password123"}`)

	got := spans.GetSpans()
	if len(got) != 1 || got[0].Name != "POST /v1/auth/login" {
		t.Fatalf("spans = %v, want one named POST /v1/auth/login", fmt.Sprintf("%+v", got))
	}
}

func TestSpansHoldNoHeadersBodiesOrEmails(t *testing.T) {
	spans := recordSpans(t)
	a := newApp(t)

	request, err := http.NewRequest(http.MethodPost, a.url+"/v1/auth/register",
		strings.NewReader(`{"email":"bob@example.com","password":"password123"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer header-secret")
	request.Header.Set("User-Agent", "header-secret")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	response, err = http.Get(a.url + "/nothing/bob@example.com")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	a.metrics(t)

	got := spans.GetSpans()
	if len(got) != 2 || got[1].Name != "GET other" {
		t.Fatalf("got %d spans, want register and GET other: %+v", len(got), got)
	}
	all := fmt.Sprintf("%+v", got)
	for _, span := range got {
		if len(span.Attributes) != 0 || len(span.Events) != 0 {
			t.Errorf("span %q has attributes or events: %+v", span.Name, span)
		}
	}
	for _, secret := range []string{"bob@", "password123", "header-secret", "/nothing"} {
		if strings.Contains(all, secret) {
			t.Errorf("the spans hold %q: %s", secret, all)
		}
	}
}
