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

// startTracing turns tracing on when OTEL_EXPORTER_OTLP_ENDPOINT is set. Spans
// are sent in the background, so requests never wait for the collector. stop
// sends the spans that are still waiting.
func startTracing(logger *log.Logger) (stop func()) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return func() {}
	}
	// The exporter reads the endpoint from the environment itself.
	exporter, err := otlptracehttp.New(context.Background())
	if err != nil {
		logger.Printf("warning=%q error=%q", "tracing is off", err)
		return func() {}
	}
	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewSchemaless(attribute.String("service.name", "todo"))),
	)
	otel.SetTracerProvider(provider)
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := provider.Shutdown(ctx); err != nil {
			logger.Printf("warning=%q error=%q", "some spans were not sent", err)
		}
	}
}
