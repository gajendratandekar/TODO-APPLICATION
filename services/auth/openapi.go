// Package auth holds the API description of the auth service.
package auth

import _ "embed"

// Spec is the content of openapi.yaml, stored inside the compiled program.
//
//go:embed openapi.yaml
var Spec []byte
