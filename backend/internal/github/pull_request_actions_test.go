// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.

package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/models"
)

type redirectTransport struct {
	target *url.URL
}

func (t redirectTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	cloned := request.Clone(request.Context())
	cloned.URL.Scheme = t.target.Scheme
	cloned.URL.Host = t.target.Host
	return http.DefaultTransport.RoundTrip(cloned)
}

func TestPullRequestMergeMethods(t *testing.T) {
	for _, tc := range []struct {
		name, settings, want string
	}{
		{"merge default", `{"allow_merge_commit":true,"allow_squash_merge":true}`, "merge"},
		{"squash only", `{"allow_squash_merge":true}`, "squash"},
		{"rebase only", `{"allow_rebase_merge":true}`, "rebase"},
		{"none", `{}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					require.Equal(t, http.MethodGet, r.Method)
					require.Equal(t, "/repos/owner/repo", r.URL.Path)
					require.Equal(t, "Bearer test", r.Header.Get("Authorization"))
					_, _ = w.Write([]byte(tc.settings))
				}),
			)
			t.Cleanup(server.Close)
			c := newTestClient(server.URL)
			c.token = "test"
			method, err := c.pullRequestMergeMethod(t.Context(), "owner", "repo")
			if tc.want == "" {
				require.ErrorContains(t, err, "no enabled merge method")
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, method)
			}
		})
	}
}

func TestMergePermissionFailureDoesNotEnableAutoMerge(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /graphql":
			_, _ = w.Write(
				[]byte(
					`{"data":{"repository":{"pullRequest":{"id":"PR_1","headRefOid":"head","state":"OPEN","isMergeQueueEnabled":false,"isInMergeQueue":false}}}}`,
				),
			)
		case "GET /repos/owner/repo":
			_, _ = w.Write([]byte(`{"allow_squash_merge":true}`))
		case "PUT /repos/owner/repo/pulls/1/merge":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"Resource not accessible"}`))
		default:
			t.Errorf("unexpected request after permission failure: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(server.Close)
	c := newTestClient(server.URL)
	target, err := url.Parse(server.URL)
	require.NoError(t, err)
	c.httpClient.Transport = redirectTransport{target: target}
	result, err := c.MergeOrEnableAutoMerge(t.Context(), "owner", "repo", 1)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, http.StatusForbidden, apiErr.StatusCode)
	require.Empty(t, result)
}

func TestMergeQueuePolicy(t *testing.T) {
	for _, tc := range []struct {
		name, metadata, mutation, response, result string
		wantError                                  bool
	}{
		{
			"eligible", `"isMergeQueueEnabled":true,"isInMergeQueue":false,"mergeStateStatus":"CLEAN"`,
			"EnqueuePullRequest", `{"data":{"enqueuePullRequest":{"mergeQueueEntry":{"id":"ENTRY"}}}}`, "queued", false,
		},
		{
			"already queued", `"isMergeQueueEnabled":true,"isInMergeQueue":true,"mergeStateStatus":"CLEAN"`,
			"", "", "already_queued", false,
		},
		{
			"pending requirements", `"isMergeQueueEnabled":true,"isInMergeQueue":false,"mergeStateStatus":"BLOCKED"`,
			"QueueWhenReady", `{"data":{"enablePullRequestAutoMerge":{"pullRequest":{"id":"PR_1"}}}}`, "auto_merge_enabled", false,
		},
		{
			"queue rejection", `"isMergeQueueEnabled":true,"isInMergeQueue":false,"mergeStateStatus":"CLEAN"`,
			"EnqueuePullRequest", `{"errors":[{"message":"Head changed"}]}`, "", true,
		},
		{
			"unconfirmed entry", `"isMergeQueueEnabled":true,"isInMergeQueue":false,"mergeStateStatus":"CLEAN"`,
			"EnqueuePullRequest", `{"data":{"enqueuePullRequest":null}}`, "", true,
		},
		{"unknown policy", `"isInMergeQueue":false`, "", "", "", true},
		{
			"pending rejected", `"isMergeQueueEnabled":true,"isInMergeQueue":false,"mergeStateStatus":"BLOCKED"`,
			"QueueWhenReady", `{"errors":[{"message":"Insufficient permissions"}]}`, "", true,
		},
		{
			"pending unconfirmed", `"isMergeQueueEnabled":true,"isInMergeQueue":false,"mergeStateStatus":"BLOCKED"`,
			"QueueWhenReady", `{"data":{"enablePullRequestAutoMerge":null}}`, "", true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls++
					require.Equal(
						t,
						http.MethodPost,
						r.Method,
						"never use REST merge for a queue branch",
					)
					require.Equal(t, "/graphql", r.URL.Path)
					var request GraphQLRequest
					require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
					if calls == 1 {
						require.Contains(t, request.Query, "isMergeQueueEnabled")
						fmt.Fprintf(
							w,
							`{"data":{"repository":{"pullRequest":{"id":"PR_1","headRefOid":"head","state":"OPEN",%s}}}}`,
							tc.metadata,
						)
						return
					}
					require.Equal(t, 2, calls)
					require.NotEmpty(
						t,
						tc.mutation,
						"idempotent or unknown-policy requests must not mutate",
					)
					require.Contains(t, request.Query, tc.mutation)
					require.Equal(t, "PR_1", request.Variables["id"])
					require.NotContains(t, request.Query, "jump:", "do not jump ahead in the queue")
					if tc.mutation == "EnqueuePullRequest" {
						require.Equal(t, "head", request.Variables["head"])
						require.Contains(t, request.Query, "expectedHeadOid: $head")
					} else {
						require.NotContains(
							t,
							request.Query,
							"mergeMethod",
							"queue controls the merge strategy",
						)
					}
					_, _ = w.Write([]byte(tc.response))
				}),
			)
			t.Cleanup(server.Close)
			target, err := url.Parse(server.URL)
			require.NoError(t, err)
			c := newTestClient(server.URL)
			c.httpClient.Transport = redirectTransport{target: target}
			result, err := c.MergeOrEnableAutoMerge(t.Context(), "owner", "repo", 1)
			if tc.wantError {
				require.Error(t, err)
				require.Empty(t, result)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.result, result.Result())
			}
			if tc.mutation == "" {
				require.Equal(t, 1, calls)
			} else {
				require.Equal(t, 2, calls)
			}
		})
	}
}

func TestPullRequestActions(t *testing.T) {
	var enableAutoMerge bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /repos/octobud/octobud/pulls/12/reviews":
			var approval struct {
				Event string `json:"event"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&approval))
			require.Equal(t, "APPROVE", approval.Event)
			w.WriteHeader(http.StatusCreated)
		case "GET /repos/octobud/octobud":
			_, _ = w.Write(
				[]byte(
					`{"allow_merge_commit":false,"allow_squash_merge":true,"allow_rebase_merge":false}`,
				),
			)
		case "PUT /repos/octobud/octobud/pulls/12/merge",
			"PUT /repos/octobud/octobud/pulls/13/merge":
			var payload struct {
				Method string `json:"merge_method"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
			require.Equal(
				t,
				"squash",
				payload.Method,
				"squash-only repositories must not use the merge default",
			)
			if strings.Contains(r.URL.Path, "/13/") {
				w.WriteHeader(http.StatusMethodNotAllowed)
			} else {
				w.WriteHeader(http.StatusOK)
			}
		case "POST /graphql":
			var payload GraphQLRequest
			require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
			switch {
			case strings.Contains(payload.Query, "PullRequestMergeMetadata"):
				_, _ = w.Write(
					[]byte(
						`{"data":{"repository":{"pullRequest":{"id":"PR_13","headRefOid":"head","state":"OPEN","isMergeQueueEnabled":false,"isInMergeQueue":false}}}}`,
					),
				)
			case strings.Contains(payload.Query, "PullRequestForAutoMerge"):
				_, _ = w.Write(
					[]byte(
						`{"data":{"repository":{"pullRequest":{"id":"PR_13","autoMergeRequest":null}}}}`,
					),
				)
			case strings.Contains(payload.Query, "EnablePullRequestAutoMerge"):
				enableAutoMerge = true
				require.Equal(t, "PR_13", payload.Variables["id"])
				require.Equal(t, "SQUASH", payload.Variables["method"])
				require.Contains(t, payload.Query, "mergeMethod: $method")
				_, _ = w.Write(
					[]byte(
						`{"data":{"enablePullRequestAutoMerge":{"pullRequest":{"id":"PR_13"}}}}`,
					),
				)
			default:
				t.Errorf("unexpected GraphQL request: %s", payload.Query)
				w.WriteHeader(http.StatusBadRequest)
			}
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	require.NoError(t, err)
	client := newTestClient(server.URL)
	client.token = testToken
	client.httpClient = &http.Client{Transport: redirectTransport{target: target}}

	require.NoError(t, client.ApprovePullRequest(t.Context(), "octobud", "octobud", 12))
	merged, err := client.MergeOrEnableAutoMerge(t.Context(), "octobud", "octobud", 12)
	require.NoError(t, err)
	require.True(t, merged.Merged)

	autoMerged, err := client.MergeOrEnableAutoMerge(t.Context(), "octobud", "octobud", 13)
	require.NoError(t, err)
	require.True(t, autoMerged.AutoMergeEnabled)
	require.True(t, enableAutoMerge)
}

func TestSetPullRequestDraft(t *testing.T) {
	for _, tc := range []struct {
		name, state      string
		isDraft, toDraft bool
		mutation         string
		wantErr          error
	}{
		{"ready a draft", "OPEN", true, false, "markPullRequestReadyForReview", nil},
		{"draft a ready PR", "OPEN", false, true, "convertPullRequestToDraft", nil},
		{"already ready", "OPEN", false, false, "", models.ErrDraftStateUnchanged},
		{"already a draft", "OPEN", true, true, "", models.ErrDraftStateUnchanged},
		{"merged", "MERGED", true, false, "", models.ErrDraftStateUnchanged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls++
					var request GraphQLRequest
					require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
					if calls == 1 {
						require.Contains(t, request.Query, "PullRequestDraftState")
						fmt.Fprintf(
							w,
							`{"data":{"repository":{"pullRequest":{"id":"PR_1","state":%q,"isDraft":%t}}}}`,
							tc.state,
							tc.isDraft,
						)
						return
					}
					require.NotEmpty(t, tc.mutation, "no mutation when the state doesn't apply")
					require.Contains(t, request.Query, tc.mutation)
					require.Equal(t, "PR_1", request.Variables["id"])
					fmt.Fprintf(
						w,
						`{"data":{%q:{"pullRequest":{"isDraft":%t}}}}`,
						tc.mutation,
						tc.toDraft,
					)
				}),
			)
			t.Cleanup(server.Close)
			target, err := url.Parse(server.URL)
			require.NoError(t, err)
			c := newTestClient(server.URL)
			c.httpClient.Transport = redirectTransport{target: target}

			err = c.SetPullRequestDraft(t.Context(), "owner", "repo", 1, tc.toDraft)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Equal(t, 1, calls)
				return
			}
			require.NoError(t, err)
			require.Equal(t, 2, calls)
		})
	}
}
