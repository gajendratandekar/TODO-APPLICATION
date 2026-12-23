package transport

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

// observe adds GET /metrics to mux. It counts and traces every request to the
// other routes.
func observe(mux *http.ServeMux) http.Handler {
	labels := []string{"method", "route", "status"}
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Number of HTTP requests.",
	}, labels)
	durations := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "http_request_duration_seconds",
		Help: "Time taken to answer HTTP requests.",
	}, labels)
	// A registry of its own, so that two handlers do not share their counts.
	registry := prometheus.NewRegistry()
	registry.MustRegister(requests, durations)
	mux.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" {
			mux.ServeHTTP(w, r)
			return
		}
		// The pattern, such as "GET /v1/todos/{id}", never holds a real id.
		_, pattern := mux.Handler(r)
		route := "other"
		if pattern != "" {
			route = pattern[strings.Index(pattern, " ")+1:]
		}

		method := knownMethod(r.Method)
		// The span gets a name and nothing else, so that it cannot hold headers,
		// bodies or tokens. It does nothing while tracing is off.
		ctx, span := otel.Tracer("todo").Start(r.Context(), method+" "+route,
			trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()

		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		mux.ServeHTTP(recorder, r.WithContext(ctx))

		values := []string{method, route, strconv.Itoa(recorder.status)}
		requests.WithLabelValues(values...).Inc()
		durations.WithLabelValues(values...).Observe(time.Since(start).Seconds())
	})
}

// statusRecorder remembers the status of a response.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	s.status = status
	s.ResponseWriter.WriteHeader(status)
}

// knownMethod keeps a client from filling /metrics with made-up method names.
func knownMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodOptions:
		return method
	}
	return "other"
}
