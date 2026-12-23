package todo_test

import (
	"context"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	todo "github.com/gajendratandekar/fde-todo-app/services/todo"
)

func TestSpecIsValid(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromData(todo.OpenAPI)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatalf("validate: %v", err)
	}
}
