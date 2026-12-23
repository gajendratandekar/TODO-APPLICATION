package transport

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

var methods = []string{
	http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch,
	http.MethodDelete, http.MethodConnect, http.MethodOptions, http.MethodTrace,
}

// observe counts, times and traces every request to mux, and serves the numbers
// at GET /metrics. Calls to /metrics itself are not counted or traced.
func observe(mux *http.ServeMux) http.Handler {
	labels := []string{"method", "route", "status"}
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total", Help: "Number of HTTP requests.",
	}, labels)
	durations := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "http_request_duration_seconds", Help: "Time taken by HTTP requests.",
	}, labels)
	registry := prometheus.NewRegistry()
	registry.MustRegister(requests, durations)
	mux.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	// Without a tracer provider this does nothing, so tracing is off.
	tracer := otel.GetTracerProvider().Tracer("auth")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" {
			mux.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		// The span holds only its name and times: no headers, bodies or emails.
		ctx, span := tracer.Start(r.Context(), "request", trace.WithSpanKind(trace.SpanKindServer))
		r = r.WithContext(ctx)
		mux.ServeHTTP(recorder, r)

		method, route := labelsOf(r)
		span.SetName(method + " " + route)
		span.End()
		values := []string{method, route, strconv.Itoa(recorder.status)}
		requests.WithLabelValues(values...).Inc()
		durations.WithLabelValues(values...).Observe(time.Since(start).Seconds())
	})
}

// labelsOf describes a request the mux has handled. A client can put anything
// into a path or a method, so only known values are returned.
func labelsOf(r *http.Request) (method, route string) {
	method = r.Method
	if !slices.Contains(methods, method) {
		method = "other"
	}
	// The mux has put the matched pattern, such as "POST /v1/auth/login",
	// into r.Pattern. It is empty for an unknown address or a wrong method.
	route = r.Pattern[strings.Index(r.Pattern, " ")+1:]
	if route == "" {
		route = "other"
	}
	return method, route
}

// statusRecorder remembers the status that was sent.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	s.status = status
	s.ResponseWriter.WriteHeader(status)
}
