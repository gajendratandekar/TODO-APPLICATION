package auth_test

import (
	"context"
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	auth "github.com/gajendratandekar/fde-todo-app/services/auth"
)

func loadSpec(t *testing.T) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData(auth.Spec)
	if err != nil {
		t.Fatalf("load openapi.yaml: %v", err)
	}
	return doc
}

// The expected list comes from US-01, US-02, US-09 and D28.
func TestSpecListsEveryRequestAndStatus(t *testing.T) {
	want := []string{
		"GET /health 200",
		"GET /health 503",
		"POST /v1/auth/login 200",
		"POST /v1/auth/login 400",
		"POST /v1/auth/login 401",
		"POST /v1/auth/login 500",
		"POST /v1/auth/register 201",
		"POST /v1/auth/register 400",
		"POST /v1/auth/register 409",
		"POST /v1/auth/register 500",
	}

	var got []string
	for path, item := range loadSpec(t).Paths.Map() {
		for method, operation := range item.Operations() {
			for status := range operation.Responses.Map() {
				got = append(got, method+" "+path+" "+status)
			}
		}
	}
	slices.Sort(got)

	if !slices.Equal(got, want) {
		t.Errorf("openapi.yaml lists\n%q\nwant\n%q", got, want)
	}
}

func TestSpecIsValid(t *testing.T) {
	if err := loadSpec(t).Validate(context.Background()); err != nil {
		t.Fatalf("openapi.yaml is not valid: %v", err)
	}
}
