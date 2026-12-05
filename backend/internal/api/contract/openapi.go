// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

// Package api provides the API handling logic for the service.
package contract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/swaggest/jsonschema-go"
	"github.com/swaggest/openapi-go"
	"github.com/swaggest/openapi-go/openapi3"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
)

// Version is the contract's info.version. Bump it on breaking changes.
const Version = "1.0.0"

const componentsSchemas = "#/components/schemas/"

var placeholder = regexp.MustCompile(`\{([^}]+)\}`)

// OpenAPI renders the contract as an OpenAPI 3.0 document (indented JSON with
// sorted keys, so the output is stable).
//
// Schemas follow encoding/json: json tags name properties, pointers, slices and
// maps are nullable, json.RawMessage and interface{} accept any value, and
// time.Time is a date-time string. Properties without omitempty are required
// in types that only appear in responses (the encoder always writes them);
// request bodies never require properties because the decoder doesn't.
func OpenAPI() ([]byte, error) {
	routes := Routes()
	requestTypes, responseTypes := map[reflect.Type]bool{}, map[reflect.Type]bool{}
	for _, route := range routes {
		collectTypes(reflect.TypeOf(route.Request), requestTypes)
		for _, resp := range route.Responses {
			collectTypes(reflect.TypeOf(resp.Body), responseTypes)
			for _, event := range resp.Events {
				collectTypes(reflect.TypeOf(event.Data), responseTypes)
			}
		}
	}
	collectTypes(reflect.TypeFor[helpers.ErrorResponse](), responseTypes)

	r := openapi3.NewReflector()
	r.DefaultOptions = append(r.DefaultOptions, jsonschema.InterceptSchema(
		func(params jsonschema.InterceptSchemaParams) (bool, error) {
			if !params.Processed || !params.Value.IsValid() {
				return false, nil
			}
			t := params.Value.Type()
			if t.Kind() != reflect.Pointer {
				if t.Kind() == reflect.Struct && responseTypes[t] && !requestTypes[t] {
					params.Schema.Required = requiredFields(t)
				}
				return false, nil
			}
			for t.Kind() == reflect.Pointer {
				t = t.Elem()
			}
			// The reflector only formats non-pointer integers.
			switch t.Kind() {
			case reflect.Int64:
				params.Schema.WithFormat("int64")
			case reflect.Int32:
				params.Schema.WithFormat("int32")
			case reflect.Struct:
				if responseTypes[t] && !requestTypes[t] {
					params.Schema.Required = requiredFields(t)
				}
			default:
			}
			return false, nil
		},
	))
	r.Spec.Info.
		WithTitle("Octobud API").
		WithVersion(Version).
		WithDescription("HTTP/SSE API of the Octobud backend, used by the GUI and the TUI. " +
			"Generated from backend/internal/api/contract; do not edit.")

	events := map[string]map[string]any{} // "METHOD path" -> event name -> schema
	for _, route := range routes {
		if err := addOperation(r, route, events); err != nil {
			return nil, fmt.Errorf("%s %s: %w", route.Method, route.Path, err)
		}
	}

	raw, err := json.Marshal(r.Spec)
	if err != nil {
		return nil, err
	}
	var doc map[string]any
	if err = json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	// Document event payloads as x-events on the text/event-stream content.
	for key, byName := range events {
		method, path, _ := strings.Cut(key, " ")
		op := doc["paths"].(map[string]any)[path].(map[string]any)[strings.ToLower(method)]
		resp := op.(map[string]any)["responses"].(map[string]any)["200"].(map[string]any)
		media := resp["content"].(map[string]any)["text/event-stream"].(map[string]any)
		media["x-events"] = byName
	}

	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err = enc.Encode(doc); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func addOperation(r *openapi3.Reflector, route Route, events map[string]map[string]any) error {
	oc, err := r.NewOperationContext(route.Method, route.Path)
	if err != nil {
		return err
	}
	oc.SetID(route.OperationID)
	oc.SetSummary(route.Summary)
	oc.SetTags(route.Tag)

	if params := pathParams(route.Path); params != nil {
		oc.AddReqStructure(params)
	}
	if route.Query != nil {
		oc.AddReqStructure(route.Query)
	}
	if route.Request != nil {
		oc.AddReqStructure(route.Request)
	}

	for _, resp := range route.Responses {
		options := []openapi.ContentOption{openapi.WithHTTPStatus(resp.Status)}
		if resp.Description != "" {
			options = append(options, func(cu *openapi.ContentUnit) {
				cu.Description = resp.Description
			})
		}
		switch {
		case resp.Events != nil:
			byName := map[string]any{}
			for _, event := range resp.Events {
				ref, refErr := schemaRef(r, event.Data)
				if refErr != nil {
					return refErr
				}
				byName[event.Name] = map[string]any{
					"description": event.Description,
					"schema":      ref,
				}
			}
			events[route.Method+" "+route.Path] = byName
			oc.AddRespStructure(nil, append(options, openapi.WithContentType(resp.ContentType))...)
		case resp.Body == nil && resp.ContentType != "":
			options = append(options, openapi.WithContentType(resp.ContentType),
				func(cu *openapi.ContentUnit) { cu.Format = "binary" })
			oc.AddRespStructure(nil, options...)
		default:
			oc.AddRespStructure(resp.Body, options...)
		}
	}
	oc.AddRespStructure(helpers.ErrorResponse{}, func(cu *openapi.ContentUnit) {
		cu.IsDefault = true
		cu.Description = "Error"
	})
	return r.AddOperation(oc)
}

// pathParams builds a struct type whose `path` tags declare the placeholders
// in path, because the reflector reads parameters from struct tags.
func pathParams(path string) any {
	var fields []reflect.StructField
	for i, m := range placeholder.FindAllStringSubmatch(path, -1) {
		description, ok := PathParams[m[1]]
		if !ok {
			panic("contract: undocumented path parameter " + m[1])
		}
		fields = append(fields, reflect.StructField{
			Name: fmt.Sprintf("P%d", i),
			Type: reflect.TypeFor[string](),
			Tag:  reflect.StructTag(fmt.Sprintf(`path:%q description:%q`, m[1], description)),
		})
	}
	if fields == nil {
		return nil
	}
	return reflect.New(reflect.StructOf(fields)).Interface()
}

// schemaRef adds v's type to the components and returns a reference to it.
func schemaRef(r *openapi3.Reflector, v any) (map[string]any, error) {
	schema, err := r.Reflect(v,
		jsonschema.RootRef,
		jsonschema.InterceptDefName(func(_ reflect.Type, name string) string {
			return defName.ReplaceAllString(name, "")
		}),
		jsonschema.DefinitionsPrefix(componentsSchemas),
		jsonschema.CollectDefinitions(func(name string, schema jsonschema.Schema) {
			schemas := r.SpecEns().ComponentsEns().SchemasEns()
			if _, exists := schemas.MapOfSchemaOrRefValues[name]; !exists {
				s := openapi3.SchemaOrRef{}
				s.FromJSONSchema(schema.ToSchemaOrBool())
				schemas.WithMapOfSchemaOrRefValuesItem(name, s)
			}
		}),
	)
	if err != nil {
		return nil, err
	}
	if schema.Ref == nil {
		return nil, fmt.Errorf("event data %T must be a named struct", v)
	}
	return map[string]any{"$ref": *schema.Ref}, nil
}

// defName matches the reflector's own definition name sanitizing.
var defName = regexp.MustCompile(`[^a-zA-Z0-9.\-_]+`)

// requiredFields lists the JSON properties encoding/json always writes.
func requiredFields(t reflect.Type) []string {
	var required []string
	for i := range t.NumField() {
		f := t.Field(i)
		name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		if !f.IsExported() || name == "-" || f.Anonymous {
			continue
		}
		if name == "" {
			name = f.Name
		}
		if !hasOption(opts, "omitempty") && !hasOption(opts, "omitzero") {
			required = append(required, name)
		}
	}
	return required
}

func hasOption(opts, want string) bool {
	for opt := range strings.SplitSeq(opts, ",") {
		if opt == want {
			return true
		}
	}
	return false
}

// collectTypes records the struct types reachable from t.
func collectTypes(t reflect.Type, seen map[reflect.Type]bool) {
	if t == nil {
		return
	}
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
		collectTypes(t.Elem(), seen)
	case reflect.Struct:
		if seen[t] {
			return
		}
		seen[t] = true
		for i := range t.NumField() {
			if f := t.Field(i); f.IsExported() && f.Tag.Get("json") != "-" {
				collectTypes(f.Type, seen)
			}
		}
	default:
	}
}
