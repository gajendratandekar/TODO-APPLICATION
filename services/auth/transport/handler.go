// Package transport connects HTTP requests to the auth service.
package transport

import (
	"net/http"

	"github.com/swaggest/swgui/v5emb"

	auth "github.com/gajendratandekar/fde-todo-app/services/auth"
)

// NewHandler returns the HTTP handler of the auth service.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openapi.yaml", serveSpec)
	// A request for /docs is redirected to /docs/ by the mux.
	mux.Handle("/docs/", v5emb.New("Auth Service API", "/openapi.yaml", "/docs/"))
	return mux
}

func serveSpec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	// A write error means the client has gone away; there is nothing to do.
	_, _ = w.Write(auth.Spec)
}
