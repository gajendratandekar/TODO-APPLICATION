// Package todo holds the files that belong to the whole todo service.
package todo

import _ "embed"

// OpenAPI is the API description of the todo service.
//
//go:embed openapi.yaml
var OpenAPI []byte
