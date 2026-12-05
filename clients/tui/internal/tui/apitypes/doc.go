// Package apitypes holds the API contract types the TUI uses, generated from
// api/openapi.json by oapi-codegen. Don't edit apitypes.gen.go; change the
// backend contract and run `make generate-api` instead.
package apitypes

//go:generate go tool -modfile=../../../tools/go.mod oapi-codegen -config oapi-codegen.yaml ../../../../../api/openapi.json
