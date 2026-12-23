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

func TestWithoutAnEndpointTracingIsOff(t *testing.T) {
	inTempProject(t)
	t.Setenv("JWT_SECRET", secretA)

	url, _ := start(t)

	if status, body := post(t, url, "/v1/auth/register"); status != http.StatusCreated {
		t.Fatalf("register: %d %s", status, body)
	}
	if _, on := otel.GetTracerProvider().(*sdktrace.TracerProvider); on {
		t.Error("a tracer provider was set up without an endpoint")
	}
}

func TestWithAnEndpointSpansAreSentAsServiceAuth(t *testing.T) {
	inTempProject(t)
	t.Setenv("JWT_SECRET", secretA)
	var sent strings.Builder
	collector := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sent.WriteString(r.URL.Path + " " + string(body))
	}))
	t.Cleanup(collector.Close)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
	t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })

	url, stop := start(t)
	post(t, url, "/v1/auth/register")
	stop() // sends the spans that are still waiting

	for _, want := range []string{"/v1/traces", "service.name", "auth", "POST /v1/auth/register"} {
		if !strings.Contains(sent.String(), want) {
			t.Errorf("the collector did not get %q: %q", want, sent.String())
		}
	}
	if strings.Contains(sent.String(), "bob@") {
		t.Error("an email was sent to the collector")
	}
}

func TestAnUnreachableCollectorFailsNoRequest(t *testing.T) {
	inTempProject(t)
	t.Setenv("JWT_SECRET", secretA)
	collector := httptest.NewServer(http.NotFoundHandler())
	collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
	t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })

	url, _ := start(t)

	if status, body := post(t, url, "/v1/auth/register"); status != http.StatusCreated {
		t.Fatalf("register: %d %s", status, body)
	}
}
