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
// Command openapi writes the API contract (internal/api/contract) as an
// OpenAPI document. Run it with `go generate ./internal/api/contract` or
// `make generate-api`.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/octobud-hq/octobud/backend/internal/api/contract"
)

func main() {
	out := flag.String("o", "", "output file (default: stdout)")
	flag.Parse()
	spec, err := contract.OpenAPI()
	if err == nil {
		if *out == "" {
			_, err = os.Stdout.Write(spec)
		} else {
			err = os.WriteFile(*out, spec, 0o644) //nolint:gosec // A committed, public spec.
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "openapi:", err)
		os.Exit(1)
	}
}
