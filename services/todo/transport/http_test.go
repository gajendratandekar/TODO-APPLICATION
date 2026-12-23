package transport_test

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	todo "github.com/gajendratandekar/fde-todo-app/services/todo"
	"github.com/gajendratandekar/fde-todo-app/services/todo/endpoint"
	"github.com/gajendratandekar/fde-todo-app/services/todo/transport"
)

func TestServesDocsAndSpec(t *testing.T) {
	server := httptest.NewServer(transport.NewHandler(endpoint.Set{}, log.New(io.Discard, "", 0)))
	defer server.Close()

	// get follows redirects, as a browser does.
	get := func(path string) (string, string) {
		t.Helper()
		resp, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want 200", path, resp.StatusCode)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		return resp.Header.Get("Content-Type"), string(body)
	}

	contentType, page := get("/docs")
	if !strings.HasPrefix(contentType, "text/html") {
		t.Errorf("/docs Content-Type = %q, want text/html", contentType)
	}
	if !strings.Contains(page, "/openapi.yaml") {
		t.Error("/docs does not point to /openapi.yaml")
	}

	assets := regexp.MustCompile(`(?:src|href)="(/docs/[^"]+)"`).FindAllStringSubmatch(page, -1)
	if len(assets) == 0 {
		t.Error("/docs page has no assets")
	}
	for _, asset := range assets {
		get(asset[1])
	}

	if _, spec := get("/openapi.yaml"); spec != string(todo.OpenAPI) {
		t.Error("/openapi.yaml does not return the API file")
	}
}
