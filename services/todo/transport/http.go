// Package transport is the HTTP layer of the todo service.
package transport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"

	httptransport "github.com/go-kit/kit/transport/http"
	"github.com/swaggest/swgui/v5emb"

	todo "github.com/gajendratandekar/fde-todo-app/services/todo"
	"github.com/gajendratandekar/fde-todo-app/services/todo/api"
	"github.com/gajendratandekar/fde-todo-app/services/todo/endpoint"
	"github.com/gajendratandekar/fde-todo-app/services/todo/service"
)

// NewHandler returns every HTTP route of the todo service.
func NewHandler(endpoints endpoint.Set, logger *log.Logger) http.Handler {
	mux := http.NewServeMux()
	options := []httptransport.ServerOption{
		httptransport.ServerBefore(httptransport.PopulateRequestContext),
		httptransport.ServerErrorEncoder(encodeError),
		httptransport.ServerFinalizer(logRequest(logger)),
	}
	mux.Handle("POST /v1/todos", httptransport.NewServer(
		endpoints.Create, decodeJSON[api.CreateTodoRequest], encode(http.StatusCreated), options...))
	mux.Handle("GET /v1/todos/{id}", httptransport.NewServer(
		endpoints.Get, decodeID, encode(http.StatusOK), options...))
	mux.Handle("GET /v1/todos", httptransport.NewServer(
		endpoints.List, decodeList, encode(http.StatusOK), options...))
	mux.Handle("PATCH /v1/todos/{id}", httptransport.NewServer(
		endpoints.Update, decodeUpdate, encode(http.StatusOK), options...))
	mux.Handle("DELETE /v1/todos/{id}", httptransport.NewServer(
		endpoints.Delete, decodeID, encodeNoContent, options...))
	mux.Handle("GET /health", httptransport.NewServer(
		endpoints.Health, httptransport.NopRequestDecoder, encodeHealth, options...))
	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.Write(todo.OpenAPI)
	})
	// The mux redirects /docs to /docs/.
	mux.Handle("/docs/", v5emb.New("Todo service", "/openapi.yaml", "/docs/"))
	return observe(mux)
}

// maxBodyBytes is the largest request body that is read.
const maxBodyBytes = 1 << 20

// decodeJSON reads the JSON request body into a T. Unknown fields are ignored.
// A bad body is passed on as the request: see endpoint.New.
func decodeJSON[T any](_ context.Context, r *http.Request) (any, error) {
	var request T
	body, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, maxBodyBytes))
	if err == nil {
		err = json.Unmarshal(body, &request)
	}
	if err != nil {
		return service.ValidationError("the body must be a JSON object of at most 1 MB"), nil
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

// encodeError writes err in the error shape of openapi.yaml. An unexpected
// error is not described to the client; the endpoint logging records it.
func encodeError(_ context.Context, err error, w http.ResponseWriter) {
	status, code, message := http.StatusInternalServerError, "internal_error", "something went wrong"
	var invalid service.ValidationError
	var limited endpoint.RateLimitedError
	switch {
	case errors.As(err, &limited):
		status, code, message = http.StatusTooManyRequests, "rate_limited", limited.Error()
		// Whole seconds, rounded up, and never "try again now".
		seconds := max(1, int(math.Ceil(limited.RetryAfter.Seconds())))
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
	case errors.As(err, &invalid):
		status, code, message = http.StatusBadRequest, "validation_error", invalid.Error()
	case errors.Is(err, service.ErrNotFound):
		status, code, message = http.StatusNotFound, "todo_not_found", err.Error()
	case errors.Is(err, endpoint.ErrUnauthorized):
		status, code, message = http.StatusUnauthorized, "unauthorized", err.Error()
	}

	var body api.Error
	body.Error.Code, body.Error.Message = code, message
	// A write error means the client has gone away; there is nothing to do.
	_ = writeJSON(w, status, body)
}

// decodeID takes the todo id from the path.
func decodeID(_ context.Context, r *http.Request) (any, error) {
	return r.PathValue("id"), nil
}

// decodeList reads the query of a list request. A bad value is passed on as the
// request: see endpoint.New.
func decodeList(_ context.Context, r *http.Request) (any, error) {
	query := r.URL.Query()
	var params api.ListTodosParams
	if query.Has("status") {
		status := api.Status(query.Get("status"))
		params.Status = &status
	}
	for name, field := range map[string]**int{"limit": &params.Limit, "offset": &params.Offset} {
		if !query.Has(name) {
			continue
		}
		n, err := strconv.Atoi(query.Get(name))
		if err != nil {
			return service.ValidationError(name + " must be a whole number"), nil
		}
		*field = &n
	}
	return params, nil
}

// decodeUpdate reads the todo id from the path and the body.
func decodeUpdate(ctx context.Context, r *http.Request) (any, error) {
	body, err := decodeJSON[api.UpdateTodoRequest](ctx, r)
	if request, ok := body.(api.UpdateTodoRequest); ok {
		return endpoint.UpdateRequest{ID: r.PathValue("id"), Body: request}, err
	}
	// The body could not be read; body says why.
	return body, err
}

// encodeNoContent answers 204 with no body.
func encodeNoContent(_ context.Context, w http.ResponseWriter, _ any) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// encodeHealth answers 503 when a check failed.
func encodeHealth(_ context.Context, w http.ResponseWriter, response any) error {
	health := response.(api.Health)
	status := http.StatusOK
	if health.Status != api.Ok {
		status = http.StatusServiceUnavailable
	}
	return writeJSON(w, status, health)
}

// logRequest logs the method, path and status of each API request. Bodies and
// headers are left out because they hold todos and tokens.
func logRequest(logger *log.Logger) httptransport.ServerFinalizerFunc {
	return func(_ context.Context, code int, r *http.Request) {
		logger.Printf("method=%s path=%s status=%d", r.Method, r.URL.EscapedPath(), code)
	}
}
