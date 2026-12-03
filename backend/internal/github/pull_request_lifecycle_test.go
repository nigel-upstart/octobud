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

package github

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/stretchr/testify/require"
)

type lifecycleTransport func(*http.Request) (*http.Response, error)

func (f lifecycleTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFetchPullRequestLifecyclesKeepsPartialResults(t *testing.T) {
	const payload = `{"data":{"r0":{"p0":{"state":"MERGED","isDraft":false},"p1":{"state":"OPEN","isDraft":true}},"r2":null},
	"errors":[{"type":"FORBIDDEN","path":["r2"]}]}`
	calls := 0
	c := &clientImpl{token: "test", httpClient: &http.Client{Transport: lifecycleTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		require.Equal(t, githubGraphQLBase, r.URL.String())
		var query GraphQLRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&query))
		require.Equal(t, 2, strings.Count(query.Query, ": repository("))
		require.Equal(t, 3, strings.Count(query.Query, ": pullRequest("))
		require.Equal(t, "owner", query.Variables["owner0"])
		require.Equal(t, float64(2), query.Variables["number1"])
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(payload))}, nil
	})}}
	refs := []types.PullRequestRef{{Owner: "owner", Repo: "name", Number: 1}, {Owner: "owner", Repo: "name", Number: 2}, {Owner: "private", Repo: "other", Number: 3}}
	statuses, err := c.FetchPullRequestLifecycles(context.Background(), refs)
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.Equal(t, types.PullRequestLifecycle{State: "closed", Merged: true}, statuses[refs[0]])
	require.Equal(t, types.PullRequestLifecycle{State: "open", Draft: true}, statuses[refs[1]])
	require.NotContains(t, statuses, refs[2])
}
