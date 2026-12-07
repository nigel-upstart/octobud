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

func TestFetchPullRequestCheckRollup(t *testing.T) {
	for _, tc := range []struct {
		name, commits, want string
	}{
		{"failed", `{"nodes":[{"commit":{"statusCheckRollup":{"state":"FAILURE"}}}]}`, "FAILURE"},
		{"pending", `{"nodes":[{"commit":{"statusCheckRollup":{"state":"PENDING"}}}]}`, "PENDING"},
		{"passed", `{"nodes":[{"commit":{"statusCheckRollup":{"state":"SUCCESS"}}}]}`, "SUCCESS"},
		{"unavailable", `{"nodes":[{"commit":{"statusCheckRollup":null}}]}`, ""},
		{"no commits", `{"nodes":[]}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &clientImpl{
				httpClient: &http.Client{
					Transport: lifecycleTransport(func(r *http.Request) (*http.Response, error) {
						var query GraphQLRequest
						require.NoError(t, json.NewDecoder(r.Body).Decode(&query))
						assertLifecycleQueryNesting(t, query.Query)
						require.Contains(t, query.Query, "commits(last:1)")
						require.Contains(
							t,
							strings.Join(strings.Fields(query.Query), " "),
							"statusCheckRollup { state",
						)
						require.Contains(t, query.Query, "contexts(first:100)")
						require.Contains(t, query.Query, "comments { totalCount }")
						require.Contains(t, query.Query, "reviewThreads(first:100)")
						payload := `{"data":{"r0":{"p0":{"state":"OPEN","isDraft":false,"commits":` + tc.commits + `,"comments":{"totalCount":3},"reviewThreads":{"totalCount":2,"nodes":[{"isResolved":false},{"isResolved":false}]}}}}}`
						return &http.Response{
							StatusCode: 200,
							Body:       io.NopCloser(strings.NewReader(payload)),
						}, nil
					}),
				},
			}
			ref := types.PullRequestRef{Owner: "owner", Repo: "repo", Number: 1}
			result, err := c.FetchPullRequestLifecycles(t.Context(), []types.PullRequestRef{ref})
			require.NoError(t, err)
			require.Equal(t, tc.want, result[ref].ChecksState)
			require.Equal(t, "open", result[ref].State)
			require.Equal(t, &types.CommentSummary{Total: 3, Unresolved: 2}, result[ref].Comments)
		})
	}
}

func TestFetchPullRequestMergeConflicts(t *testing.T) {
	for _, tc := range []struct {
		name, state, mergeable string
		want                   bool
	}{
		{"conflicting", "OPEN", `"CONFLICTING"`, true},
		{"mergeable", "OPEN", `"MERGEABLE"`, false},
		{"unknown", "OPEN", `"UNKNOWN"`, false},
		{"unavailable", "OPEN", "null", false},
		{"closed", "CLOSED", `"CONFLICTING"`, false},
		{"merged", "MERGED", `"CONFLICTING"`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &clientImpl{httpClient: &http.Client{
				Transport: lifecycleTransport(func(r *http.Request) (*http.Response, error) {
					payload := `{"data":{"r0":{"p0":{"state":"` + tc.state +
						`","isDraft":false,"mergeable":` + tc.mergeable + `}}}}`
					return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(payload))}, nil
				}),
			}}
			ref := types.PullRequestRef{Owner: "owner", Repo: "repo", Number: 1}
			result, err := c.FetchPullRequestLifecycles(t.Context(), []types.PullRequestRef{ref})
			require.NoError(t, err)
			require.Contains(t, result, ref)
			require.Equal(t, tc.want, result[ref].HasMergeConflicts)
		})
	}
}

// Verify the generated batch's nesting, not just the response from a mock that
// would accept malformed GraphQL. These fields must be PR siblings, not commits fields.
func assertLifecycleQueryNesting(t *testing.T, query string) {
	t.Helper()
	depth, fields := 0, 0
	for i, char := range query {
		for _, field := range []string{"mergeable", "commits(last:1)", "comments {", "reviewThreads(first:100)"} {
			if strings.HasPrefix(query[i:], field) {
				require.Equal(t, 3, depth, "%s must be directly inside pullRequest", field)
				fields++
			}
		}
		switch char {
		case '{':
			depth++
		case '}':
			depth--
			require.GreaterOrEqual(t, depth, 0, "unexpected closing brace")
		}
	}
	require.Zero(t, depth, "GraphQL query has unclosed selections")
	require.Equal(t, 4*strings.Count(query, ": pullRequest("), fields)
}

func TestFetchPullRequestLifecyclesKeepsPartialResults(t *testing.T) {
	const payload = `{"data":{"r0":{"p0":{"state":"MERGED","isDraft":false},"p1":{"state":"OPEN","isDraft":true}},"r2":null},
	"errors":[{"type":"FORBIDDEN","path":["r2"]}]}`
	calls := 0
	c := &clientImpl{
		token: "test",
		httpClient: &http.Client{
			Transport: lifecycleTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				require.Equal(t, githubGraphQLBase, r.URL.String())
				var query GraphQLRequest
				require.NoError(t, json.NewDecoder(r.Body).Decode(&query))
				require.Equal(t, 2, strings.Count(query.Query, ": repository("))
				require.Equal(t, 3, strings.Count(query.Query, ": pullRequest("))
				assertLifecycleQueryNesting(t, query.Query)
				require.Equal(t, "owner", query.Variables["owner0"])
				require.Equal(t, float64(2), query.Variables["number1"])
				return &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader(payload)),
				}, nil
			}),
		},
	}
	refs := []types.PullRequestRef{
		{Owner: "owner", Repo: "name", Number: 1},
		{Owner: "owner", Repo: "name", Number: 2},
		{Owner: "private", Repo: "other", Number: 3},
	}
	statuses, err := c.FetchPullRequestLifecycles(context.Background(), refs)
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.Equal(t, types.PullRequestLifecycle{State: "closed", Merged: true}, statuses[refs[0]])
	require.Equal(t, types.PullRequestLifecycle{State: "open", Draft: true}, statuses[refs[1]])
	require.NotContains(t, statuses, refs[2])
}
