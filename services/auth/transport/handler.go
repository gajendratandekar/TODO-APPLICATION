// Package transport connects HTTP requests to the auth service.
package transport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	httptransport "github.com/go-kit/kit/transport/http"
	"github.com/swaggest/swgui/v5emb"

	auth "github.com/gajendratandekar/fde-todo-app/services/auth"
	"github.com/gajendratandekar/fde-todo-app/services/auth/api"
	"github.com/gajendratandekar/fde-todo-app/services/auth/endpoint"
	"github.com/gajendratandekar/fde-todo-app/services/auth/service"
)

// maxBodyBytes is the largest request body that is read.
const maxBodyBytes = 1 << 20

// NewHandler returns the HTTP handler of the auth service.
func NewHandler(endpoints endpoint.Set, logger *log.Logger) http.Handler {
	mux := http.NewServeMux()
	options := []httptransport.ServerOption{
		httptransport.ServerErrorEncoder(encodeError),
		httptransport.ServerFinalizer(logRequest(logger)),
	}
	mux.Handle("POST /v1/auth/register", httptransport.NewServer(
		endpoints.Register, decode[api.RegisterRequest], encode(http.StatusCreated), options...))
	mux.Handle("POST /v1/auth/login", httptransport.NewServer(
		endpoints.Login, decode[api.LoginRequest], encode(http.StatusOK), options...))
	mux.Handle("GET /health", httptransport.NewServer(
		endpoints.Health, httptransport.NopRequestDecoder, encodeHealth, options...))
	mux.HandleFunc("GET /openapi.yaml", serveSpec)
	// A request for /docs is redirected to /docs/ by the mux.
	mux.Handle("/docs/", v5emb.New("Auth Service API", "/openapi.yaml", "/docs/"))
	return observe(mux)
}

// decode reads the JSON request body into a T. Unknown fields are ignored.
func decode[T any](_ context.Context, r *http.Request) (any, error) {
	var request T
	body, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, maxBodyBytes))
	if err == nil {
		err = json.Unmarshal(body, &request)
	}
	if err != nil {
		return nil, service.ValidationError("the body must be a JSON object of at most 1 MB")
	}
	return request, nil
}

// encode writes the response as JSON with the given status.
func encode(status int) httptransport.EncodeResponseFunc {
	return func(_ context.Context, w http.ResponseWriter, response any) error {
		return writeJSON(w, status, response)
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}

func serveSpec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	// A write error means the client has gone away; there is nothing to do.
	_, _ = w.Write(auth.Spec)
}

// encodeError writes err in the error shape of openapi.yaml. An unexpected
// error is not described to the client; the endpoint logging records it.
func encodeError(_ context.Context, err error, w http.ResponseWriter) {
	status, code, message := http.StatusInternalServerError, "internal_error", "something went wrong"
	var invalid service.ValidationError
	switch {
	case errors.As(err, &invalid):
		status, code, message = http.StatusBadRequest, "validation_error", invalid.Error()
	case errors.Is(err, service.ErrInvalidCredentials):
		status, code, message = http.StatusUnauthorized, "invalid_credentials", err.Error()
	case errors.Is(err, service.ErrEmailTaken):
		status, code, message = http.StatusConflict, "email_already_exists", err.Error()
	}

	var body api.Error
	body.Error.Code, body.Error.Message = code, message
	// A write error means the client has gone away; there is nothing to do.
	_ = writeJSON(w, status, body)
}

// encodeHealth answers 503 when a check failed.
func encodeHealth(_ context.Context, w http.ResponseWriter, response any) error {
	health := response.(api.Health)
	status := http.StatusOK
	if health.Status != api.HealthStatusOk {
		status = http.StatusServiceUnavailable
	}
	return writeJSON(w, status, health)
}

// logRequest logs the method, path and status of each API request. Bodies and
// headers are left out because they hold passwords and tokens.
func logRequest(logger *log.Logger) httptransport.ServerFinalizerFunc {
	return func(_ context.Context, code int, r *http.Request) {
		logger.Printf("method=%s path=%s status=%d", r.Method, r.URL.Path, code)
	}
}
