package tui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestClientErrors(t *testing.T) {
	for _, raw := range []string{
		"https://github.com", "file:///tmp/octobud", "http://localhost.example.com",
		"http://user@localhost", "http://localhost/api", "http://localhost?q=test",
	} {
		_, err := newClient(raw)
		require.Error(t, err, raw)
	}
	_, err := newClient("http://[::1]:8808")
	require.NoError(t, err)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/views":
			http.Redirect(w, r, "/wrong", http.StatusFound)
		case "/api/notifications":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"not connected","code":"not_connected"}`))
		default:
			t.Errorf("unexpected request: %s", r.URL)
		}
	}))
	t.Cleanup(server.Close)
	c, err := newClient(server.URL)
	require.NoError(t, err)
	_, err = c.views(t.Context())
	require.ErrorContains(t, err, "HTTP 302")
	_, err = c.list(t.Context(), "", nil, 1)
	require.ErrorContains(t, err, "connect GitHub in the Octobud desktop app")
}

func TestClientPullRequestAndSnoozeActions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /api/notifications/id/snooze":
			var payload struct {
				SnoozedUntil string `json:"snoozedUntil"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
			until, err := time.Parse(time.RFC3339, payload.SnoozedUntil)
			require.NoError(t, err)
			require.True(t, until.After(time.Now()))
		case "POST /api/notifications/id/pull-request/approve":
			_, _ = w.Write([]byte(`{"result":"approved"}`))
		case "POST /api/notifications/id/pull-request/merge":
			_, _ = w.Write([]byte(`{"result":"queued"}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	c, err := newClient(server.URL)
	require.NoError(t, err)
	require.NoError(t, c.snooze(t.Context(), "id", time.Now().Add(time.Hour)))
	label, err := c.pullRequestAction(t.Context(), "id", "approve")
	require.NoError(t, err)
	require.Equal(t, "Approved pull request", label)
	label, err = c.pullRequestAction(t.Context(), "id", "merge")
	require.NoError(t, err)
	require.Equal(t, "Added to merge queue", label)
}

func TestStatusEnrichment(t *testing.T) {
	for _, available := range []bool{false, true} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, "/api/notifications/pull-request-lifecycle", r.URL.Path)
			require.Equal(t, http.MethodPost, r.Method)
			var payload struct {
				IDs []string `json:"githubIds"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
			require.Equal(t, []string{"1"}, payload.IDs)
			if !available {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write(
				[]byte(
					`{"statuses":{"1":{"state":"open","draft":false,"merged":false,"checksState":"FAILURE","hasMergeConflicts":true,"checks":{"passed":2,"running":2,"failed":3,"waiting":1,"total":8},"comments":{"total":4,"unresolved":2}}}}`,
				),
			)
		}))
		t.Cleanup(server.Close)
		c, err := newClient(server.URL)
		require.NoError(t, err)
		items := []notification{
			{GitHubID: "1", Type: typePullRequest, State: "open"},
			{GitHubID: "2", Type: "Issue"},
		}
		c.enrichStatuses(t.Context(), items)
		if available {
			require.Equal(t, statusFailed, items[0].statusKind())
			require.NotNil(t, items[0].Checks)
			require.Equal(t, 8, items[0].Checks.Total)
			require.Equal(t, 2, items[0].Comments.Unresolved)
		} else {
			require.Empty(t, items[0].ChecksState)
			require.Nil(t, items[0].Checks, "unavailable checks stay unknown")
		}
		require.Equal(t, available, items[0].MergeConflict)
		require.Equal(t, statusUnknown, items[1].statusKind())
	}
}

func TestNotificationWebURL(t *testing.T) {
	n := notification{Type: "PullRequest", Number: 42}
	n.Repository.FullName = "octobud/octobud"
	n.Subject.HTMLURL = "https://github.com.attacker.invalid/octobud/octobud/pull/42"
	require.Equal(t, "https://github.com/octobud/octobud/pull/42", n.webURL())
	n.Subject.HTMLURL = "https://github.com/octobud/octobud/pull/42#discussion"
	require.Equal(t, n.Subject.HTMLURL, n.webURL())
	n.Subject.HTMLURL = "https://github.com@attacker.invalid/example"
	n.Repository.FullName = "../octobud"
	require.Empty(t, n.webURL())
}
