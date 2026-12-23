package todo_test

import (
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	todo "github.com/gajendratandekar/fde-todo-app/services/todo"
)

// The expected list comes from US-03 to US-09 and docs/decisions.md.
func TestSpecListsEveryRequestAndStatusCode(t *testing.T) {
	want := map[string][]string{
		"POST /v1/todos":        {"201", "400", "401", "429", "500"},
		"GET /v1/todos":         {"200", "400", "401", "429", "500"},
		"GET /v1/todos/{id}":    {"200", "401", "404", "429", "500"},
		"PATCH /v1/todos/{id}":  {"200", "400", "401", "404", "429", "500"},
		"DELETE /v1/todos/{id}": {"204", "401", "404", "429", "500"},
		"GET /health":           {"200", "503"},
	}

	doc, err := openapi3.NewLoader().LoadFromData(todo.OpenAPI)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	got := map[string][]string{}
	for path, item := range doc.Paths.Map() {
		for method, op := range item.Operations() {
			codes := []string{}
			for code := range op.Responses.Map() {
				codes = append(codes, code)
			}
			slices.Sort(codes)
			got[method+" "+path] = codes
		}
	}

	for request, codes := range want {
		if !slices.Equal(got[request], codes) {
			t.Errorf("%s: status codes = %v, want %v", request, got[request], codes)
		}
	}
	for request := range got {
		if _, ok := want[request]; !ok {
			t.Errorf("%s is not in the user stories", request)
		}
	}
}
