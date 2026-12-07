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

package api_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/api"
	"github.com/octobud-hq/octobud/backend/internal/api/contract"
	"github.com/octobud-hq/octobud/backend/internal/app"
	"github.com/octobud-hq/octobud/backend/internal/changes"
	"github.com/octobud-hq/octobud/backend/internal/core/change"
	"github.com/octobud-hq/octobud/backend/internal/core/change/changetest"
	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/db/sqlite"
	"github.com/octobud-hq/octobud/backend/internal/db/sqlite/jobqueue"
	githubmocks "github.com/octobud-hq/octobud/backend/internal/github/mocks"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/models"
	"github.com/octobud-hq/octobud/backend/internal/server"

	_ "modernc.org/sqlite" // SQLite driver.
)

// These tests run the real router, the services as app.NewCore builds them,
// and the SQLite store with the real change notifier. Each write must
// publish exactly once and reach the stream as one event; reads and writes
// that change nothing publish nothing.

const (
	publishUser  = "publish-user"
	prThread     = "thread-pr"
	issueThread  = "thread-issue"
	oldThread    = "thread-old"
	issueAPIURL  = "https://api.github.com/repos/octo/hello/issues/8"
	publishDelay = 10 * time.Millisecond
)

var helloPR = types.PullRequestRef{Owner: "octo", Repo: "hello", Number: 7}

// publishGitHub is the GitHub client: a mock for reads plus scripted pull
// request actions.
type publishGitHub struct {
	*githubmocks.MockClient
	merge models.PullRequestMergeResult
}

func (g *publishGitHub) ApprovePullRequest(context.Context, string, string, int) error {
	return nil
}

func (g *publishGitHub) MergeOrEnableAutoMerge(
	context.Context, string, string, int,
) (models.PullRequestMergeResult, error) {
	return g.merge, nil
}

func (g *publishGitHub) SetPullRequestDraft(context.Context, string, string, int, bool) error {
	return nil
}

// countingPublisher counts the changes the services publish and passes them
// on to the notifier.
type countingPublisher struct {
	calls changetest.Recorder
	next  change.Publisher
}

func (p *countingPublisher) Changed() {
	p.calls.Changed()
	p.next.Changed()
}

// routeLog records the write routes the tests requested, as "METHOD
// /pattern".
type routeLog struct {
	mu   sync.Mutex
	seen map[string]bool
}

func (l *routeLog) record(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		if r.Method == http.MethodGet {
			return
		}
		pattern := strings.TrimSuffix(chi.RouteContext(r.Context()).RoutePattern(), "/")
		l.mu.Lock()
		defer l.mu.Unlock()
		l.seen[r.Method+" "+pattern] = true
	})
}

type publishServer struct {
	url     string
	gh      *publishGitHub
	calls   *countingPublisher
	updates <-chan uint64
}

func newPublishServer(t *testing.T, routes *routeLog) *publishServer {
	t.Helper()
	ctx := t.Context()
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "octobud.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	_, err = conn.ExecContext(ctx, "PRAGMA foreign_keys = ON")
	require.NoError(t, err)
	require.NoError(t, goose.SetDialect("sqlite3"))
	goose.SetBaseFS(sqlite.MigrationsFS)
	goose.SetLogger(goose.NopLogger())
	require.NoError(t, goose.Up(conn, "migrations"))
	store := db.NewStore(conn)

	notifier := changes.New(publishDelay)
	updates, cancel := notifier.Subscribe()
	t.Cleanup(cancel)
	calls := &countingPublisher{next: notifier}
	gh := &publishGitHub{MockClient: githubmocks.NewMockClient(gomock.NewController(t))}
	// Wired as cmd/octobud wires them, with a scripted GitHub client.
	core := app.NewCore(store, gh, zap.NewNop(), calls)
	require.NoError(t, core.Auth.EnsureUser(ctx))
	require.NoError(t, core.Auth.UpdateGitHubIdentity(ctx, publishUser, "octocat"))
	seedPublish(t, store)
	// Not started: jobs run only when a test calls them. The storage routes
	// run its cleanup job.
	scheduler := core.NewScheduler(app.SchedulerConfig{JobQueue: jobqueue.New(conn)})
	services := core.API()
	services.Scheduler = scheduler
	services.StorageCleanup = scheduler.StorageCleanup()
	handler := api.NewHandler(services, api.WithChangeNotifier(notifier))
	router := server.NewRouter(server.DefaultConfig())
	router.Route("/api", func(r chi.Router) {
		r.Use(routes.record)
		handler.RegisterAllRoutes(r)
	})
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	require.Zero(t, calls.calls.Take(), "setup publishes nothing")
	return &publishServer{url: srv.URL, gh: gh, calls: calls, updates: updates}
}

func seedPublish(t *testing.T, store db.Store) {
	t.Helper()
	ctx := t.Context()
	repo, err := store.UpsertRepository(ctx, publishUser, db.UpsertRepositoryParams{
		GithubID:   db.NullInt64{Int64: 42, Valid: true},
		Name:       "hello",
		FullName:   "octo/hello",
		OwnerLogin: db.NullString{String: "octo", Valid: true},
		Raw:        db.NullRawMessage{RawMessage: []byte(`{"id":42}`), Valid: true},
	})
	require.NoError(t, err)
	now := time.Now().UTC()
	for _, params := range []db.UpsertNotificationParams{{
		GithubID:     prThread,
		SubjectType:  "PullRequest",
		SubjectTitle: "Add a feature",
		SubjectURL: db.NullString{
			String: "https://api.github.com/repos/octo/hello/pulls/7", Valid: true,
		},
		GithubUpdatedAt: db.NullTime{Time: now, Valid: true},
		SubjectRaw: db.NullRawMessage{
			RawMessage: []byte(`{"html_url":"https://github.com/octo/hello/pull/7"}`),
			Valid:      true,
		},
		SubjectFetchedAt: db.NullTime{Time: now, Valid: true},
		AuthorLogin:      db.NullString{String: "hubot", Valid: true},
		SubjectNumber:    db.NullInt32{Int32: 7, Valid: true},
		SubjectState:     db.NullString{String: "open", Valid: true},
		SubjectMerged:    db.NullBool{Valid: true},
		SubjectDraft:     db.NullBool{Valid: true},
	}, {
		GithubID:        issueThread,
		SubjectType:     "Issue",
		SubjectTitle:    "A bug",
		SubjectURL:      db.NullString{String: issueAPIURL, Valid: true},
		GithubUpdatedAt: db.NullTime{Time: now.Add(-time.Hour), Valid: true},
	}, {
		GithubID:        oldThread,
		SubjectType:     "Issue",
		SubjectTitle:    "Long gone",
		GithubUpdatedAt: db.NullTime{Time: now.AddDate(-1, 0, 0), Valid: true},
	}} {
		params.RepositoryID = repo.ID
		_, err = store.UpsertNotification(ctx, publishUser, params)
		require.NoError(t, err)
	}
}

// do sends a request and returns the response body, failing on a status
// other than want.
func (s *publishServer) do(t *testing.T, method, path string, body any, want int) []byte {
	t.Helper()
	reqBody := io.Reader(http.NoBody)
	if body != nil {
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		reqBody = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, s.url+path, reqBody)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, want, resp.StatusCode, "%s %s: %s", method, path, data)
	return data
}

// published fails unless the request published exactly one change and the
// stream delivered exactly one event for it.
func (s *publishServer) published(t *testing.T, what string) {
	t.Helper()
	// Requests publish before they respond, so the count is final.
	require.Equal(t, 1, s.calls.calls.Take(), "%s: publishes exactly once", what)
	select {
	case <-s.updates:
	case <-time.After(2 * time.Second):
		t.Fatalf("%s: no change event", what)
	}
	s.noEvent(t, what)
}

// quiet fails if the request published a change.
func (s *publishServer) quiet(t *testing.T, what string) {
	t.Helper()
	require.Zero(t, s.calls.calls.Take(), "%s: publishes nothing", what)
	s.noEvent(t, what)
}

func (s *publishServer) noEvent(t *testing.T, what string) {
	t.Helper()
	select {
	case v := <-s.updates:
		t.Fatalf("%s: unexpected change event %d", what, v)
	case <-time.After(5 * publishDelay):
	}
}

// id extracts envelope.id from a create response such as {"tag":{"id":..}}.
func id(t *testing.T, body []byte, envelope string) string {
	t.Helper()
	var resp map[string]struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(body, &resp), string(body))
	require.NotEmpty(t, resp[envelope].ID, string(body))
	return resp[envelope].ID
}

type step struct {
	method, path string
	body         any
	status       int
}

func notificationWritesPublish(t *testing.T, routes *routeLog) {
	s := newPublishServer(t, routes)
	soon := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	both := map[string]any{"githubIDs": []string{prThread, issueThread}}
	n := "/api/notifications/" + issueThread

	tag := id(t, s.do(t, http.MethodPost, "/api/tags", map[string]any{"name": "Urgent"},
		http.StatusCreated), "tag")
	s.published(t, "create tag")

	for _, w := range []step{
		{http.MethodPost, n + "/mark-read", nil, http.StatusOK},
		{http.MethodPost, n + "/mark-unread", nil, http.StatusOK},
		{http.MethodPost, n + "/archive", nil, http.StatusOK},
		{http.MethodPost, n + "/unarchive", nil, http.StatusOK},
		{http.MethodPost, n + "/mute", nil, http.StatusOK},
		{http.MethodPost, n + "/unmute", nil, http.StatusOK},
		{http.MethodPost, n + "/snooze", map[string]string{"snoozedUntil": soon}, http.StatusOK},
		{http.MethodPost, n + "/unsnooze", nil, http.StatusOK},
		{http.MethodPost, n + "/star", nil, http.StatusOK},
		{http.MethodPost, n + "/unstar", nil, http.StatusOK},
		{http.MethodPost, n + "/unfilter", nil, http.StatusOK},
		{http.MethodPost, n + "/tags", map[string]string{"tagId": tag}, http.StatusOK},
		{http.MethodDelete, n + "/tags/" + tag, nil, http.StatusOK},
		{http.MethodPost, n + "/tags-by-name", map[string]string{"tagName": "New tag"}, http.StatusOK},
		{
			http.MethodPost, n + "/timeline-seen",
			map[string]string{"timestamp": time.Now().UTC().Format(time.RFC3339)},
			http.StatusOK,
		},
		{http.MethodPost, "/api/notifications/bulk/mark-read", both, http.StatusOK},
		{
			http.MethodPost, "/api/notifications/bulk/mark-unread",
			map[string]any{"query": "in:anywhere"},
			http.StatusOK,
		},
		{http.MethodPost, "/api/notifications/bulk/archive", both, http.StatusOK},
		{http.MethodPost, "/api/notifications/bulk/unarchive", both, http.StatusOK},
		{http.MethodPost, "/api/notifications/bulk/mute", both, http.StatusOK},
		{http.MethodPost, "/api/notifications/bulk/unmute", both, http.StatusOK},
		{
			http.MethodPost, "/api/notifications/bulk/snooze",
			map[string]any{"githubIDs": []string{issueThread}, "snoozedUntil": soon},
			http.StatusOK,
		},
		{http.MethodPost, "/api/notifications/bulk/unsnooze", both, http.StatusOK},
		{http.MethodPost, "/api/notifications/bulk/star", both, http.StatusOK},
		{http.MethodPost, "/api/notifications/bulk/unstar", both, http.StatusOK},
		{http.MethodPost, "/api/notifications/bulk/unfilter", both, http.StatusOK},
		{
			http.MethodPost, "/api/notifications/bulk/assign-tag",
			map[string]any{"githubIDs": []string{prThread, issueThread}, "tagId": tag},
			http.StatusOK,
		},
		{
			http.MethodPost, "/api/notifications/bulk/remove-tag",
			map[string]any{"query": "in:anywhere", "tagId": tag},
			http.StatusOK,
		},
	} {
		s.do(t, w.method, w.path, w.body, w.status)
		s.published(t, w.method+" "+w.path)
	}

	// Bulk changes that match nothing change nothing.
	s.do(t, http.MethodPost, "/api/notifications/bulk/archive",
		map[string]any{"githubIDs": []string{"missing"}}, http.StatusOK)
	s.quiet(t, "bulk archive of nothing")
}

func viewTagAndRuleWritesPublish(t *testing.T, routes *routeLog) {
	s := newPublishServer(t, routes)

	tag := id(t, s.do(t, http.MethodPost, "/api/tags", map[string]any{"name": "Later"},
		http.StatusCreated), "tag")
	s.published(t, "create tag")
	view := id(t, s.do(t, http.MethodPost, "/api/views",
		map[string]any{"name": "Reviews", "query": "reason:review_requested"},
		http.StatusCreated), "view")
	s.published(t, "create view")
	rule := id(t, s.do(t, http.MethodPost, "/api/rules",
		map[string]any{"name": "Star bugs", "query": "type:Issue", "actions": map[string]any{"star": true}},
		http.StatusCreated), "rule")
	s.published(t, "create rule")

	for _, w := range []step{
		{http.MethodPut, "/api/tags/" + tag, map[string]any{"name": "Much later"}, http.StatusOK},
		{http.MethodPost, "/api/tags/reorder", map[string]any{"tagIDs": []string{tag}}, http.StatusOK},
		{http.MethodPut, "/api/views/" + view, map[string]any{"name": "My reviews"}, http.StatusOK},
		{http.MethodPost, "/api/views/reorder", map[string]any{"viewIDs": []string{view}}, http.StatusOK},
		{
			http.MethodPut, "/api/views/inbox/repository-defaults",
			map[string]any{"repositoryIds": []int64{}},
			http.StatusOK,
		},
		{http.MethodPut, "/api/rules/" + rule, map[string]any{"name": "Star issues"}, http.StatusOK},
		{http.MethodPost, "/api/rules/reorder", map[string]any{"ruleIDs": []string{rule}}, http.StatusOK},
		{http.MethodDelete, "/api/rules/" + rule, nil, http.StatusNoContent},
		{http.MethodDelete, "/api/views/" + view, nil, http.StatusNoContent},
		{http.MethodDelete, "/api/tags/" + tag, nil, http.StatusNoContent},
	} {
		s.do(t, w.method, w.path, w.body, w.status)
		s.published(t, w.method+" "+w.path)
	}

	// Rejected writes change nothing.
	s.do(t, http.MethodPost, "/api/views", map[string]any{"name": ""}, http.StatusBadRequest)
	s.quiet(t, "invalid view")
}

func userWritesPublish(t *testing.T, routes *routeLog) {
	s := newPublishServer(t, routes)

	s.do(t, http.MethodPut, "/api/user/mute", map[string]string{"duration": "1h"}, http.StatusOK)
	s.published(t, "mute")
	s.do(t, http.MethodDelete, "/api/user/mute", nil, http.StatusOK)
	s.published(t, "unmute")

	// Settings clients don't display, and requests that only queue a job
	// (which publishes when it runs), don't publish.
	s.do(t, http.MethodPut, "/api/user/sync-settings",
		map[string]any{"initialSyncDays": 30, "setupCompleted": true}, http.StatusOK)
	s.quiet(t, "sync settings")
	s.do(t, http.MethodPut, "/api/user/retention-settings",
		map[string]any{"enabled": true, "retentionDays": 30}, http.StatusOK)
	s.quiet(t, "retention settings")
	s.do(t, http.MethodPut, "/api/user/update-settings", map[string]any{"enabled": false},
		http.StatusOK)
	s.quiet(t, "update settings")
	s.do(t, http.MethodPost, "/api/user/sync-older", map[string]any{
		"days": 7, "beforeDate": time.Now().UTC().Format(time.RFC3339),
	}, http.StatusAccepted)
	s.quiet(t, "sync older (queued)")

	// Cleanup publishes only when it deleted something.
	s.do(t, http.MethodPost, "/api/notifications/"+oldThread+"/archive", nil, http.StatusOK)
	s.published(t, "archive old")
	s.do(t, http.MethodPost, "/api/user/cleanup", map[string]any{"retentionDays": 30}, http.StatusOK)
	s.published(t, "cleanup")
	s.do(t, http.MethodPost, "/api/user/cleanup", map[string]any{"retentionDays": 30}, http.StatusOK)
	s.quiet(t, "cleanup with nothing to delete")

	s.do(t, http.MethodDelete, "/api/user/github-data", nil, http.StatusOK)
	s.published(t, "delete GitHub data")
}

func pullRequestWritesPublish(t *testing.T, routes *routeLog) {
	s := newPublishServer(t, routes)
	pr := "/api/notifications/" + prThread + "/pull-request/"

	// Outcomes GitHub confirmed are saved and published.
	s.do(t, http.MethodPost, pr+"draft", nil, http.StatusOK)
	s.published(t, "convert to draft")
	s.do(t, http.MethodPost, pr+"ready", nil, http.StatusOK)
	s.published(t, "mark ready")
	s.gh.merge = models.PullRequestMergeResult{Merged: true}
	s.do(t, http.MethodPost, pr+"merge", nil, http.StatusOK)
	s.published(t, "merge")

	// Nothing is saved for these.
	s.do(t, http.MethodPost, pr+"approve", nil, http.StatusOK)
	s.quiet(t, "approve")
	s.gh.merge = models.PullRequestMergeResult{Queued: true}
	s.do(t, http.MethodPost, pr+"merge", nil, http.StatusOK)
	s.quiet(t, "queued merge")

	s.gh.EXPECT().FetchSubjectRaw(gomock.Any(), issueAPIURL).
		Return([]byte(`{"title":"A bug","number":8,"state":"open","user":{"login":"hubot","id":1}}`), nil)
	s.do(t, http.MethodPost, "/api/notifications/"+issueThread+"/refresh-subject", nil, http.StatusOK)
	s.published(t, "refresh subject")
	// No subject URL: nothing to refresh.
	s.do(t, http.MethodPost, "/api/notifications/"+oldThread+"/refresh-subject", nil, http.StatusOK)
	s.quiet(t, "refresh subject without a URL")
}

// untestedWrites are write routes these tests don't request, and why.
var untestedWrites = map[string]string{
	"PUT /api/user/github-token":    "needs a token manager; stores a credential, not displayed data",
	"DELETE /api/user/github-token": "needs a token manager; stores a credential, not displayed data",
	"POST /api/user/restart":        "restarts the process",
	"POST /api/oauth/device":        "needs GitHub's device flow; stores a credential",
	"POST /api/oauth/poll":          "needs GitHub's device flow; stores a credential",
}

// TestWritesPublish requests every write route the API serves (see
// contract.Routes) through the real router, services, store and notifier.
// Each must publish exactly once when it changes data, and nothing when it
// doesn't.
func TestWritesPublish(t *testing.T) {
	routes := &routeLog{seen: map[string]bool{}}
	for _, tc := range []struct {
		name string
		run  func(*testing.T, *routeLog)
	}{
		{"notifications", notificationWritesPublish},
		{"views, tags and rules", viewTagAndRuleWritesPublish},
		{"user", userWritesPublish},
		{"pull requests", pullRequestWritesPublish},
		{"pull request status", lifecycleRefreshPublishesOnlyChanges},
		{"reads", readsDontPublish},
	} {
		t.Run(tc.name, func(t *testing.T) { tc.run(t, routes) })
	}
	if t.Failed() {
		return
	}
	for _, route := range contract.Routes() {
		if route.Method == http.MethodGet {
			continue
		}
		key := route.Method + " " + route.Path
		if reason, ok := untestedWrites[key]; ok {
			require.False(t, routes.seen[key], "%s is requested; drop it from untestedWrites", key)
			require.NotEmpty(t, reason)
			continue
		}
		require.True(t, routes.seen[key], "%s isn't requested: test that it publishes", key)
	}
}

// Clients refresh pull request statuses after every reload, so a refresh
// that saves nothing must not publish, or they would reload forever.
func lifecycleRefreshPublishesOnlyChanges(t *testing.T, routes *routeLog) {
	body := map[string]any{"githubIds": []string{prThread, issueThread}}

	s := newPublishServer(t, routes)
	s.gh.EXPECT().FetchPullRequestLifecycles(gomock.Any(), []types.PullRequestRef{helloPR}).
		Return(map[types.PullRequestRef]types.PullRequestLifecycle{
			helloPR: {State: "open", ChecksState: "success"},
		}, nil)
	s.do(t, http.MethodPost, "/api/notifications/pull-request-lifecycle", body, http.StatusOK)
	s.quiet(t, "unchanged lifecycle")
	// Fresh statuses come from the cache without asking GitHub.
	s.do(t, http.MethodPost, "/api/notifications/pull-request-lifecycle", body, http.StatusOK)
	s.quiet(t, "cached lifecycle")

	s = newPublishServer(t, routes)
	s.gh.EXPECT().FetchPullRequestLifecycles(gomock.Any(), []types.PullRequestRef{helloPR}).
		Return(map[types.PullRequestRef]types.PullRequestLifecycle{
			helloPR: {State: "closed", Merged: true},
		}, nil)
	s.do(t, http.MethodPost, "/api/notifications/pull-request-lifecycle", body, http.StatusOK)
	s.published(t, "merged lifecycle")
	s.do(t, http.MethodPost, "/api/notifications/pull-request-lifecycle", body, http.StatusOK)
	s.quiet(t, "cached lifecycle after a change")
}

func readsDontPublish(t *testing.T, routes *routeLog) {
	s := newPublishServer(t, routes)
	for _, path := range []string{
		"/api/notifications?query=in:anywhere",
		"/api/notifications/" + prThread,
		"/api/notifications/poll",
		"/api/notifications/repositories",
		"/api/views",
		"/api/tags",
		"/api/rules",
		"/api/repositories",
		"/api/user/me",
		"/api/user/sync-settings",
		"/api/user/sync-state",
		"/api/user/mute-status",
		"/api/user/storage-stats",
		"/api/user/retention-settings",
		"/api/user/cleanup-preview",
	} {
		s.do(t, http.MethodGet, path, nil, http.StatusOK)
		s.quiet(t, "GET "+path)
	}
}
