package tui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

type savedRequest struct {
	method, path  string
	name, query   string
	repositoryIDs []int64
	reposPresent  bool
}

func saveViewServer(t *testing.T, status int) (*client, *[]savedRequest) {
	t.Helper()
	var requests []savedRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// List reloads after saving; the contents don't matter here.
			_, _ = w.Write([]byte(`{"views":[]}`))
			return
		}
		var body map[string]json.RawMessage
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		req := savedRequest{method: r.Method, path: r.URL.Path}
		require.NoError(t, json.Unmarshal(body["name"], &req.name))
		require.NoError(t, json.Unmarshal(body["query"], &req.query))
		raw, present := body["repositoryIds"]
		req.reposPresent = present
		if present {
			require.NoError(t, json.Unmarshal(raw, &req.repositoryIDs))
		}
		requests = append(requests, req)
		if status != http.StatusOK {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"error":"a view with that name already exists"}`))
			return
		}
		view, err := json.Marshal(map[string]any{"view": map[string]any{
			"id":    "saved-id",
			"name":  req.name,
			"slug":  strings.ToLower(req.name),
			"query": req.query,
		}})
		require.NoError(t, err)
		_, _ = w.Write(view)
	}))
	t.Cleanup(server.Close)
	api, err := newClient(server.URL)
	require.NoError(t, err)
	return api, &requests
}

func saveModel(t *testing.T, api *client) *model {
	t.Helper()
	m := newModel(t.Context(), api, nil)
	m.width, m.height = 90, 20
	m.views = []savedView{
		{ID: "v-open", Name: "open", Slug: "open", Query: "state:open"},
		{ID: "inbox", Name: "Inbox", Slug: "inbox", Query: "in:inbox", SystemView: true},
	}
	m.scope = m.views[1]
	m.query = "state:open archived:false"
	t.Cleanup(func() {
		if m.listCancel != nil {
			m.listCancel()
		}
	})
	return m
}

func typeName(m *model, name string) {
	for _, r := range name {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func TestViewSaveCreatesNewView(t *testing.T) {
	api, requests := saveViewServer(t, http.StatusOK)
	m := saveModel(t, api)
	m.inboxKey(":")
	m.input.SetValue("  view   save ")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.Equal(t, saveScreen, m.screen)
	require.Empty(t, m.input.Value(), "built-in names are never prefilled")

	content := ansi.Strip(m.View().Content)
	require.Contains(t, content, "Save view")
	require.Contains(t, content, "open", "the current view list is shown")
	require.Contains(t, content, "built-in", "built-ins are labeled")

	// Shortcut letters type into the name instead of quitting or selecting.
	typeName(m, "xq Triage")
	require.Equal(t, "xq Triage", m.input.Value())
	require.Equal(t, saveScreen, m.screen)
	require.False(t, m.selectingText)

	cmd := m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.NotNil(t, cmd)
	require.Equal(t, "Saving view…", m.status)
	_, follow := m.Update(cmd())
	require.NotNil(t, follow)

	require.Len(t, *requests, 1)
	got := (*requests)[0]
	require.Equal(t, http.MethodPost, got.method)
	require.Equal(t, "/api/views", got.path)
	require.Equal(t, "xq Triage", got.name)
	require.Equal(t, "state:open archived:false", got.query)
	require.True(t, got.reposPresent, "repository selection is explicit")
	require.Empty(t, got.repositoryIDs)
	require.Equal(t, "xq Triage", m.scope.Name)
	require.Equal(t, "state:open archived:false", m.query)
	require.Equal(t, "Saved view xq Triage", m.status)
}

func TestViewSaveOverwriteConfirmation(t *testing.T) {
	api, requests := saveViewServer(t, http.StatusOK)
	m := saveModel(t, api)
	m.scope.RepositoryIDs = []int64{7}
	m.startSaveView()
	typeName(m, "Open") // Names match by slug, like the backend's uniqueness check.
	require.Nil(t, m.key(tea.KeyPressMsg{Code: tea.KeyEnter}))
	require.Equal(t, confirmScreen, m.screen)
	require.Contains(t, ansi.Strip(m.View().Content), `Overwrite "open"`)
	require.Empty(t, *requests, "nothing is written before confirmation")

	// x and q are not shortcuts at the prompt; n returns to the name.
	m.key(tea.KeyPressMsg{Code: 'x', Text: "x"})
	m.key(tea.KeyPressMsg{Code: 'q', Text: "q"})
	require.Equal(t, confirmScreen, m.screen)
	require.False(t, m.selectingText)
	m.key(tea.KeyPressMsg{Code: 'n', Text: "n"})
	require.Equal(t, saveScreen, m.screen)
	require.Equal(t, "Open", m.input.Value(), "the typed name is kept for editing")
	require.Empty(t, *requests)

	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	cmd := m.key(tea.KeyPressMsg{Code: 'y', Text: "y"})
	require.NotNil(t, cmd)
	m.Update(cmd())
	require.Len(t, *requests, 1)
	got := (*requests)[0]
	require.Equal(t, http.MethodPut, got.method)
	require.Equal(t, "/api/views/v-open", got.path)
	require.Equal(t, "open", got.name, "overwrite keeps the existing name")
	require.Equal(t, []int64{7}, got.repositoryIDs)
}

func TestViewSavePrefillsCurrentCustomView(t *testing.T) {
	m := saveModel(t, nil)
	m.scope = m.views[0]
	m.startSaveView()
	require.Equal(t, "open", m.input.Value())
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.Equal(t, confirmScreen, m.screen)
	m.key(tea.KeyPressMsg{Code: tea.KeyEscape})
	require.Equal(t, saveScreen, m.screen)
	m.key(tea.KeyPressMsg{Code: tea.KeyEscape})
	require.Equal(t, inboxScreen, m.screen)
}

func TestViewSaveRejectsBuiltInsAndBlankInput(t *testing.T) {
	m := saveModel(t, nil) // Any request would panic on the nil client.
	m.startSaveView()
	typeName(m, "INBOX")
	require.Nil(t, m.key(tea.KeyPressMsg{Code: tea.KeyEnter}))
	require.Equal(t, saveScreen, m.screen)
	require.Contains(t, m.status, "Inbox is a built-in view")

	m.input.SetValue(" !!! ")
	require.Nil(t, m.key(tea.KeyPressMsg{Code: tea.KeyEnter}))
	require.Contains(t, m.status, "at least one letter or number")

	m.key(tea.KeyPressMsg{Code: tea.KeyEscape})
	m.query = "  "
	require.Nil(t, m.startSaveView())
	require.Equal(t, inboxScreen, m.screen)
	require.Contains(t, m.status, "Enter a query")
}

func TestViewSaveReportsBackendErrors(t *testing.T) {
	api, _ := saveViewServer(t, http.StatusConflict)
	m := saveModel(t, api)
	scope := m.scope
	m.startSaveView()
	typeName(m, "New")
	cmd := m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.Nil(t, m.saveView(savedView{}, "again"), "no duplicate save while one is pending")
	_, follow := m.Update(cmd())
	require.Nil(t, follow)
	require.Contains(t, m.status, "Could not save view: a view with that name already exists")
	require.Equal(t, scope.Slug, m.scope.Slug, "a failed save keeps the current view")
	require.False(t, m.saving)
}

// slugCases pins the backend's slug rules (models.Slugify). The same table is
// in backend/internal/models/slug_test.go; keep the two in sync.
var slugCases = []struct{ name, slug string }{
	{"", ""},
	{"   ", ""},
	{"Inbox", "inbox"},
	{"  My Reviews  ", "my-reviews"},
	{"Team: Platform / Infra", "team-platform-infra"},
	{"a--b__c", "a-b-c"},
	{"--edge--", "edge"},
	{"PRs 2024 Q3", "prs-2024-q3"},
	{"Café Résumé", "caf-r-sum"},
	{"修正🌿", ""},
	{"tabs\tand\nnewlines", "tabs-and-newlines"},
	{"KELVIN \u212a", "kelvin-k"},
	{"already-a-slug", "already-a-slug"},
	{"!!!", ""},
}

func TestSlugifyMatchesBackend(t *testing.T) {
	for _, tc := range slugCases {
		require.Equal(t, tc.slug, slugify(tc.name), "%q", tc.name)
	}
}
