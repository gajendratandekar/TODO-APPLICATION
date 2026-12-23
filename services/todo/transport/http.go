// Package transport is the HTTP layer of the todo service.
package transport

import (
	"net/http"

	"github.com/swaggest/swgui/v5emb"

	todo "github.com/gajendratandekar/fde-todo-app/services/todo"
)

// NewHandler returns every HTTP route of the todo service.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.Write(todo.OpenAPI)
	})
	// The mux redirects /docs to /docs/.
	mux.Handle("/docs/", v5emb.New("Todo service", "/openapi.yaml", "/docs/"))
	return mux
}
