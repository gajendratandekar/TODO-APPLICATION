package main

import (
	"context"
	"log"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// startTracing sends spans to OTEL_EXPORTER_OTLP_ENDPOINT, or leaves tracing
// off when it is not set. Spans are sent in the background, so a collector that
// is down fails no request. stop sends the spans that are still waiting.
func startTracing(logger *log.Logger) (stop func()) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return func() {}
	}
	// The exporter reads the endpoint from the environment itself.
	exporter, err := otlptracehttp.New(context.Background())
	if err != nil {
		logger.Printf("tracing is off: %v", err)
		return func() {}
	}
	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewSchemaless(attribute.String("service.name", "auth"))),
	)
	otel.SetTracerProvider(provider)
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := provider.Shutdown(ctx); err != nil {
			logger.Printf("send the last spans: %v", err)
		}
	}
}
