package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

func TestTracingIsOffWithoutAnEndpoint(t *testing.T) {
	inTempProject(t)
	t.Setenv("JWT_SECRET", secretA)

	url, _ := start(t)

	if !accepts(t, url, secretA) {
		t.Error("requests are refused while tracing is off")
	}
	if _, on := otel.GetTracerProvider().(*sdktrace.TracerProvider); on {
		t.Error("tracing is on")
	}
}

func TestSpansAreSentToTheEndpoint(t *testing.T) {
	inTempProject(t)
	t.Setenv("JWT_SECRET", secretA)
	var sent strings.Builder
	collector := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sent.WriteString(r.URL.Path + " " + string(body))
	}))
	defer collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
	t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })

	url, stop := start(t)
	accepts(t, url, secretA)
	stop() // sends the spans that are still waiting

	// The body is binary (protobuf), with the names in it as plain text.
	for _, want := range []string{"/v1/traces ", "service.name", "todo", "GET /v1/todos", "rate limit check"} {
		if !strings.Contains(sent.String(), want) {
			t.Errorf("the collector did not get %q", want)
		}
	}
	if strings.Contains(sent.String(), "Bearer") || strings.Contains(sent.String(), "eyJ") {
		t.Error("a token was sent")
	}
}

func TestAnUnreachableEndpointDoesNotFailRequests(t *testing.T) {
	inTempProject(t)
	t.Setenv("JWT_SECRET", secretA)
	collector := httptest.NewServer(http.NotFoundHandler())
	collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
	t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })

	url, _ := start(t)

	if !accepts(t, url, secretA) {
		t.Error("requests are refused while the collector is down")
	}
}
