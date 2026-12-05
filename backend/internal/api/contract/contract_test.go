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
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/api"
	"github.com/octobud-hq/octobud/backend/internal/api/contract"
	"github.com/octobud-hq/octobud/backend/internal/changes"
	authsvc "github.com/octobud-hq/octobud/backend/internal/core/auth"
	"github.com/octobud-hq/octobud/backend/internal/core/notification"
	"github.com/octobud-hq/octobud/backend/internal/core/pullrequest"
	"github.com/octobud-hq/octobud/backend/internal/core/repository"
	"github.com/octobud-hq/octobud/backend/internal/core/rules"
	"github.com/octobud-hq/octobud/backend/internal/core/syncstate"
	"github.com/octobud-hq/octobud/backend/internal/core/tag"
	"github.com/octobud-hq/octobud/backend/internal/core/timeline"
	"github.com/octobud-hq/octobud/backend/internal/core/view"
	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/db/sqlite"
	githubmocks "github.com/octobud-hq/octobud/backend/internal/github/mocks"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/models"
	"github.com/octobud-hq/octobud/backend/internal/server"
	"github.com/octobud-hq/octobud/backend/internal/sync"

	_ "modernc.org/sqlite" // SQLite driver.
)

const (
	userID   = "contract-user"
	prID     = "thread-1"
	issueID  = "thread-2"
	prAPIURL = "https://api.github.com/repos/octo/hello/pulls/7"
)

// gitHub is the GitHub client the handlers use: a mock for reads plus
// scripted pull request actions.
type gitHub struct {
	*githubmocks.MockClient
	mergeErr error
}

func (g *gitHub) ApprovePullRequest(context.Context, string, string, int) error { return nil }

func (g *gitHub) MergeOrEnableAutoMerge(
	context.Context, string, string, int,
) (models.PullRequestMergeResult, error) {
	return models.PullRequestMergeResult{Queued: true}, g.mergeErr
}

func (g *gitHub) SetPullRequestDraft(context.Context, string, string, int, bool) error {
	return nil
}

type contractServer struct {
	url    string
	gh     *gitHub
	schema *specSchemas
}

func newContractServer(t *testing.T) *contractServer {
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
	auth := authsvc.NewService(store)
	require.NoError(t, auth.EnsureUser(ctx))
	require.NoError(t, auth.UpdateGitHubIdentity(ctx, userID, "octocat"))
	seed(t, store)

	gh := &gitHub{MockClient: githubmocks.NewMockClient(gomock.NewController(t))}
	handler := api.NewHandler(newServices(store, gh),
		api.WithChangeNotifier(changes.New(time.Millisecond)),
	)
	router := server.NewRouter(server.DefaultConfig())
	router.Route("/api", handler.RegisterAllRoutes)
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	return &contractServer{url: srv.URL, gh: gh, schema: loadSpec(t)}
}

// newServices wires the application services to the SQLite store and the
// scripted GitHub client, as cmd/octobud does with the real adapters.
func newServices(store db.Store, gh *gitHub) api.Services {
	logger := zap.NewNop()
	notifications := notification.NewService(store)
	repositories := repository.NewService(store)
	syncState := syncstate.NewSyncStateService(store)
	return api.Services{
		Auth:          authsvc.NewService(store),
		Notifications: notifications,
		Repositories:  repositories,
		Tags:          tag.NewService(store),
		Views:         view.NewService(store),
		Rules:         rules.NewService(store),
		SyncState:     syncState,
		Timeline:      timeline.NewService(logger, store, gh),
		PRLifecycle:   pullrequest.NewLifecycleService(store, gh, logger),
		PRActions:     pullrequest.NewActionService(store, gh, logger),
		Sync: sync.NewService(logger, time.Now, gh, syncState, repositories,
			pullrequest.NewService(store), notifications, store),
		RateLimits: gh,
	}
}

func seed(t *testing.T, store db.Store) {
	t.Helper()
	ctx := t.Context()
	repo, err := store.UpsertRepository(ctx, userID, db.UpsertRepositoryParams{
		GithubID:   db.NullInt64{Int64: 42, Valid: true},
		Name:       "hello",
		FullName:   "octo/hello",
		OwnerLogin: db.NullString{String: "octo", Valid: true},
		Private:    db.NullBool{Valid: true},
		Raw:        db.NullRawMessage{RawMessage: []byte(`{"id":42}`), Valid: true},
	})
	require.NoError(t, err)
	now := time.Now().UTC()
	_, err = store.UpsertNotification(ctx, userID, db.UpsertNotificationParams{
		GithubID:        prID,
		RepositoryID:    repo.ID,
		SubjectType:     "PullRequest",
		SubjectTitle:    "Add a feature",
		SubjectURL:      db.NullString{String: prAPIURL, Valid: true},
		Reason:          db.NullString{String: "review_requested", Valid: true},
		GithubUnread:    db.NullBool{Bool: true, Valid: true},
		GithubUpdatedAt: db.NullTime{Time: now, Valid: true},
		Payload:         db.NullRawMessage{RawMessage: []byte(`{"id":"thread-1"}`), Valid: true},
		SubjectRaw: db.NullRawMessage{
			RawMessage: []byte(`{"body":"Hi","html_url":"https://github.com/octo/hello/pull/7"}`),
			Valid:      true,
		},
		SubjectFetchedAt: db.NullTime{Time: now, Valid: true},
		AuthorLogin:      db.NullString{String: "hubot", Valid: true},
		SubjectNumber:    db.NullInt32{Int32: 7, Valid: true},
		SubjectState:     db.NullString{String: "open", Valid: true},
		SubjectMerged:    db.NullBool{Valid: true},
		SubjectDraft:     db.NullBool{Valid: true},
	})
	require.NoError(t, err)
	_, err = store.UpsertNotification(ctx, userID, db.UpsertNotificationParams{
		GithubID:        issueID,
		RepositoryID:    repo.ID,
		SubjectType:     "Issue",
		SubjectTitle:    "A bug",
		GithubUpdatedAt: db.NullTime{Time: now.Add(-time.Hour), Valid: true},
	})
	require.NoError(t, err)
}

// specSchemas validates JSON against schemas in the committed spec. OpenAPI
// 3.0's "nullable" becomes a JSON Schema "null" type.
type specSchemas struct {
	doc      map[string]any
	compiler *jsonschema.Compiler
}

const specURL = "file:///openapi.json"

func loadSpec(t *testing.T) *specSchemas {
	t.Helper()
	raw, err := os.ReadFile(specPath)
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, json.Unmarshal(raw, &doc))
	converted, err := json.Marshal(nullableToJSONSchema(doc))
	require.NoError(t, err)
	resource, err := jsonschema.UnmarshalJSON(bytes.NewReader(converted))
	require.NoError(t, err)
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	c.AssertFormat()
	require.NoError(t, c.AddResource(specURL, resource))
	return &specSchemas{doc: doc, compiler: c}
}

func nullableToJSONSchema(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, value := range v {
			out[key] = nullableToJSONSchema(value)
		}
		if nullable, _ := out["nullable"].(bool); nullable {
			delete(out, "nullable")
			if typ, ok := out["type"].(string); ok {
				out["type"] = []any{typ, "null"}
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, value := range v {
			out[i] = nullableToJSONSchema(value)
		}
		return out
	default:
		return v
	}
}

func pointer(tokens ...string) string {
	var b strings.Builder
	for _, token := range tokens {
		b.WriteString("/")
		b.WriteString(strings.NewReplacer("~", "~0", "/", "~1").Replace(token))
	}
	return b.String()
}

// validate checks body against the schema at pointer tokens in the spec.
func (s *specSchemas) validate(t *testing.T, body []byte, tokens ...string) {
	t.Helper()
	schema, err := s.compiler.Compile(specURL + "#" + pointer(tokens...))
	require.NoError(t, err, "no schema at %v", tokens)
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(body))
	require.NoError(t, err, string(body))
	require.NoError(t, schema.Validate(instance), "%v\n%s", tokens, body)
}

// response validates an HTTP response against the operation's documented
// response for its status, falling back to the default (error) response.
func (s *specSchemas) response(t *testing.T, method, path string, status int, body []byte) {
	t.Helper()
	op, ok := s.doc["paths"].(map[string]any)[path].(map[string]any)[strings.ToLower(method)]
	require.True(t, ok, "%s %s is not in the spec", method, path)
	responses := op.(map[string]any)["responses"].(map[string]any)
	code := strconv.Itoa(status)
	if _, documented := responses[code]; !documented {
		require.GreaterOrEqual(t, status, 400, "%s %s: undocumented success %d", method, path, status)
		code = "default"
	}
	s.validate(t, body,
		"paths", path, strings.ToLower(method), "responses", code, "content", "application/json",
		"schema")
}

// call sends a request and validates the response against the spec. path is
// the spec path; args fill its placeholders in order.
func (s *contractServer) call(
	t *testing.T, method, path string, query url.Values, body any, wantStatus int, args ...string,
) []byte {
	t.Helper()
	target := path
	for _, arg := range args {
		start, end := strings.Index(target, "{"), strings.Index(target, "}")
		target = target[:start] + url.PathEscape(arg) + target[end+1:]
	}
	reqBody := io.Reader(http.NoBody)
	if body != nil {
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		reqBody = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(t.Context(), method,
		s.url+target+"?"+query.Encode(), reqBody)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, wantStatus, resp.StatusCode, "%s %s: %s", method, target, data)
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))
	s.schema.response(t, method, path, resp.StatusCode, data)
	return data
}

func TestNotificationsContract(t *testing.T) {
	s := newContractServer(t)
	anywhere := url.Values{"query": {"in:anywhere"}}

	var list struct {
		Notifications []map[string]any `json:"notifications"`
	}
	body := s.call(t, http.MethodGet, "/api/notifications", anywhere, nil, http.StatusOK)
	require.NoError(t, json.Unmarshal(body, &list))
	require.Len(t, list.Notifications, 2)

	body = s.call(t, http.MethodGet, "/api/notifications/{githubID}", anywhere, nil,
		http.StatusOK, prID)
	require.Contains(t, string(body), `"subjectRaw":{"body":"Hi"`)
	s.call(t, http.MethodGet, "/api/notifications/{githubID}", nil, nil,
		http.StatusNotFound, "missing")

	s.call(t, http.MethodGet, "/api/notifications/poll", nil, nil, http.StatusOK)
	s.call(t, http.MethodGet, "/api/notifications/repositories", anywhere, nil, http.StatusOK)
	s.call(t, http.MethodPost, "/api/notifications/{githubID}/star", nil, nil,
		http.StatusOK, issueID)
	s.call(t, http.MethodPost, "/api/notifications/{githubID}/snooze", nil,
		map[string]string{"snoozedUntil": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)},
		http.StatusOK, issueID)
	s.call(t, http.MethodPost, "/api/notifications/{githubID}/tags-by-name", nil,
		map[string]string{"tagName": "Needs work"}, http.StatusOK, issueID)
	s.call(t, http.MethodPost, "/api/notifications/bulk/mark-read", nil,
		map[string]any{"githubIDs": []string{prID, issueID}}, http.StatusOK)
	s.call(t, http.MethodPost, "/api/notifications/{githubID}/timeline-seen", nil,
		map[string]string{"timestamp": time.Now().UTC().Format(time.RFC3339)},
		http.StatusOK, prID)
	s.call(t, http.MethodGet, "/api/tags", nil, nil, http.StatusOK)
	s.call(t, http.MethodGet, "/api/repositories", nil, nil, http.StatusOK)
	s.call(t, http.MethodGet, "/api/rules", nil, nil, http.StatusOK)
	s.call(t, http.MethodGet, "/api/user/me", nil, nil, http.StatusOK)
}

func TestViewsContract(t *testing.T) {
	s := newContractServer(t)
	s.call(t, http.MethodGet, "/api/views", nil, nil, http.StatusOK)

	var created struct {
		View struct {
			ID string `json:"id"`
		} `json:"view"`
	}
	body := s.call(t, http.MethodPost, "/api/views", nil, map[string]any{
		"name": "Reviews", "query": "reason:review_requested", "repositoryIds": []int64{},
	}, http.StatusCreated)
	require.NoError(t, json.Unmarshal(body, &created))
	require.NotEmpty(t, created.View.ID)

	body = s.call(t, http.MethodPut, "/api/views/{id}", nil, map[string]any{"isDefault": true},
		http.StatusOK, created.View.ID)
	require.Contains(t, string(body), `"isDefault":true`)
	s.call(t, http.MethodPut, "/api/views/{key}/repository-defaults", nil,
		map[string]any{"repositoryIds": []int64{}}, http.StatusOK, "inbox")
	s.call(t, http.MethodGet, "/api/views", nil, nil, http.StatusOK)
	s.call(t, http.MethodPost, "/api/views", nil, map[string]any{"name": ""},
		http.StatusBadRequest)
}

func TestPullRequestLifecycleContract(t *testing.T) {
	s := newContractServer(t)
	ref := types.PullRequestRef{Owner: "octo", Repo: "hello", Number: 7}
	s.gh.EXPECT().FetchPullRequestLifecycles(gomock.Any(), []types.PullRequestRef{ref}).
		Return(map[types.PullRequestRef]types.PullRequestLifecycle{ref: {
			State: "open", ChecksState: "failure",
			Checks:   &types.CheckSummary{Passed: 3, Failed: 1, Total: 4},
			Comments: &types.CommentSummary{Total: 2, Unresolved: 1},
		}}, nil)

	body := s.call(t, http.MethodPost, "/api/notifications/pull-request-lifecycle", nil,
		map[string]any{"githubIds": []string{prID, issueID}}, http.StatusOK)
	require.JSONEq(t, `{"statuses":{"thread-1":{"state":"open","merged":false,"draft":false,
		"checksState":"failure","checks":{"passed":3,"running":0,"failed":1,"waiting":0,"total":4},
		"comments":{"total":2,"unresolved":1}}}}`, string(body))
	s.call(t, http.MethodPost, "/api/notifications/pull-request-lifecycle", nil,
		map[string]any{"githubIds": []string{}}, http.StatusBadRequest)
}

func TestPullRequestActionsContract(t *testing.T) {
	s := newContractServer(t)
	body := s.call(t, http.MethodPost, "/api/notifications/{githubID}/pull-request/approve",
		nil, nil, http.StatusOK, prID)
	require.JSONEq(t, `{"result":"approved"}`, string(body))
	body = s.call(t, http.MethodPost, "/api/notifications/{githubID}/pull-request/merge",
		nil, nil, http.StatusOK, prID)
	require.JSONEq(t, `{"result":"queued"}`, string(body))
	s.call(t, http.MethodPost, "/api/notifications/{githubID}/pull-request/ready",
		nil, nil, http.StatusOK, prID)

	s.gh.mergeErr = models.ErrMergeQueueUnavailable
	s.call(t, http.MethodPost, "/api/notifications/{githubID}/pull-request/merge",
		nil, nil, http.StatusConflict, prID)
	s.call(t, http.MethodPost, "/api/notifications/{githubID}/pull-request/approve",
		nil, nil, http.StatusBadRequest, issueID)
}

func TestChangeStreamContract(t *testing.T) {
	s := newContractServer(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url+"/api/events", http.NoBody)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "text/event-stream", resp.Header.Get("Content-Type"))

	lines := bufio.NewScanner(resp.Body)
	require.True(t, lines.Scan())
	event, ok := strings.CutPrefix(lines.Text(), "event: ")
	require.True(t, ok, lines.Text())
	require.Equal(t, "hello", event)
	require.True(t, lines.Scan())
	data, ok := strings.CutPrefix(lines.Text(), "data: ")
	require.True(t, ok, lines.Text())
	s.schema.validate(t, []byte(data), "paths", "/api/events", "get", "responses", "200",
		"content", "text/event-stream", "x-events", event, "schema")
}

// Every operation documented in the table must exist in the committed spec
// with each documented status.
func TestSpecHasEveryDocumentedResponse(t *testing.T) {
	spec := loadSpec(t)
	for _, route := range contract.Routes() {
		op, ok := spec.doc["paths"].(map[string]any)[route.Path].(map[string]any)[strings.ToLower(route.Method)]
		require.True(t, ok, route.OperationID)
		responses := op.(map[string]any)["responses"].(map[string]any)
		require.Contains(t, responses, "default", route.OperationID)
		for _, resp := range route.Responses {
			require.Contains(t, responses, strconv.Itoa(resp.Status), route.OperationID)
		}
	}
}

// The validator must reject responses that drift from the spec.
func TestSchemaValidationRejectsDrift(t *testing.T) {
	spec := loadSpec(t)
	at := []string{"components", "schemas", "NotificationsPullRequestLifecycleResponse"}
	for _, bad := range []string{
		`{}`, // Missing required property.
		`{"statuses":{"1":{"state":"open","merged":"no","draft":false}}}`, // Wrong type.
		`{"statuses":null,"retryAfterMs":1.5}`,                            // Not an integer.
	} {
		schema, err := spec.compiler.Compile(specURL + "#" + pointer(at...))
		require.NoError(t, err)
		instance, err := jsonschema.UnmarshalJSON(strings.NewReader(bad))
		require.NoError(t, err)
		require.Error(t, schema.Validate(instance), bad)
	}
	spec.validate(t, []byte(`{"statuses":null}`), at...) // Nil maps encode as null.
	spec.validate(t, []byte(`{"version":3}`), "components", "schemas", "ChangesEvent")
}
