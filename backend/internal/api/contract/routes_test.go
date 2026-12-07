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
package contract_test

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/api"
	"github.com/octobud-hq/octobud/backend/internal/api/contract"
	"github.com/octobud-hq/octobud/backend/internal/api/navigation"
	apiuser "github.com/octobud-hq/octobud/backend/internal/api/user"
	"github.com/octobud-hq/octobud/backend/internal/changes"
	coregithub "github.com/octobud-hq/octobud/backend/internal/core/github"
)

// specPath is the committed contract at the repository root.
var specPath = filepath.Join("..", "..", "..", "..", "api", "openapi.json")

func TestSpecIsUpToDate(t *testing.T) {
	want, err := contract.OpenAPI()
	require.NoError(t, err)
	got, err := os.ReadFile(specPath)
	require.NoError(t, err)
	require.Equal(t, string(want), string(got),
		"api/openapi.json is stale; run `make generate-api` (or `go generate ./internal/api/contract`)")
}

func TestOperationIDsAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range contract.Routes() {
		require.NotEmpty(t, r.OperationID, r.Path)
		require.False(t, seen[r.OperationID], "duplicate operation ID %s", r.OperationID)
		seen[r.OperationID] = true
		require.NotEmpty(t, r.Responses, r.OperationID)
	}
}

// fullHandler registers every optional route group.
func fullHandler(t *testing.T) *api.Handler {
	t.Helper()
	type tokens struct{ apiuser.TokenManagerInterface } // Never called while walking.
	return api.NewHandler(api.Services{},
		api.WithChangeNotifier(changes.New(time.Millisecond)),
		api.WithTokenManager(tokens{}),
		api.WithOAuthClient(coregithub.NewOAuthClient(nil)), // Never called while walking.
		api.WithNavigationBroadcaster(navigation.NewBroadcaster(zap.NewNop())),
		api.WithDiagnostics("test", t.TempDir(), t.TempDir(), "octobud.log"),
	)
}

func TestRoutesMatchRouter(t *testing.T) {
	router := chi.NewRouter()
	router.Route("/api", fullHandler(t).RegisterAllRoutes)

	var registered []string
	err := chi.Walk(router, func(method, route string, _ http.Handler,
		_ ...func(http.Handler) http.Handler,
	) error {
		// Subrouter roots are registered as "/x/"; clients call "/x".
		if len(route) > 1 {
			route = strings.TrimSuffix(route, "/")
		}
		registered = append(registered, method+" "+route)
		return nil
	})
	require.NoError(t, err)

	var documented []string
	for _, r := range contract.Routes() {
		documented = append(documented, r.Method+" "+r.Path)
	}
	slices.Sort(registered)
	slices.Sort(documented)
	require.Equal(t, registered, documented,
		"the route table in internal/api/contract must list exactly the routes RegisterAllRoutes serves")
}
