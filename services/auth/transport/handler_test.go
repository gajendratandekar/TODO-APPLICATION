package transport_test

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gajendratandekar/fde-todo-app/services/auth/endpoint"
	"github.com/gajendratandekar/fde-todo-app/services/auth/transport"
)

// get sends a GET request and follows redirects, as a browser does.
func get(t *testing.T, path string) (*http.Response, string) {
	t.Helper()
	server := httptest.NewServer(transport.NewHandler(endpoint.Set{}, log.Default()))
	t.Cleanup(server.Close)

	response, err := server.Client().Get(server.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return response, string(body)
}

func TestDocsShowsSwaggerUI(t *testing.T) {
	response, body := get(t, "/docs")

	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", got)
	}
	if !strings.Contains(body, "/openapi.yaml") {
		t.Error("the page does not load /openapi.yaml")
	}
}

func TestOpenAPIFileIsServed(t *testing.T) {
	want, err := os.ReadFile("../openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}

	response, body := get(t, "/openapi.yaml")

	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	if body != string(want) {
		t.Errorf("body is not openapi.yaml:\n%s", body)
	}
}
