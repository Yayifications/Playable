package api

import _ "embed"

// OpenAPISpec is the API contract served by the documentation endpoints.
//
//go:embed openapi.yaml
var OpenAPISpec []byte
