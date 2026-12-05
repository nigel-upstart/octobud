package tui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestInboxWorkflow(t *testing.T) {
	var archived atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /api/views":
			fmt.Fprint(w, `{"views":[
				{"slug":"inbox","name":"Inbox","query":"in:inbox","unreadCount":2},
				{"slug":"triage","name":"Triage","query":"is:unread","repositoryIds":[5,9],"isDefault":true}
			]}`)
		case "GET /api/notifications":
			params := r.URL.Query()
			if params.Get("query") != "is:unread" || params.Get("repos") != "5,9" ||
				params.Get("page") != "1" ||
				params.Get("pageSize") != "30" {
				t.Errorf("unexpected list scope: %s", r.URL.RawQuery)
			}
			items, total := `{"githubId":"101","subjectTitle":"First"},{"githubId":"102","subjectTitle":"Second"}`, 2
			if archived.Load() {
				items, total = `{"githubId":"101","subjectTitle":"First"}`, 1
			}
			fmt.Fprintf(w, `{"notifications":[%s],"total":%d,"page":1,"pageSize":50}`, items, total)
		case "GET /api/notifications/102":
			fmt.Fprint(
				w,
				`{"notification":{"githubId":"102","subjectTitle":"Second","subjectRaw":{"body":"The description"}}}`,
			)
		case "POST /api/notifications/102/archive":
			archived.Store(true)
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	c, err := newClient(server.URL)
	require.NoError(t, err)
	m := newModel(t.Context(), c, nil)
	m.Update(tea.WindowSizeMsg{Width: 72, Height: 20})
	_, cmd := m.Update(m.loadViews(true)())
	require.Equal(t, "triage", m.scope.Slug)
	_, cmd = m.Update(cmd())
	require.Nil(t, cmd, "narrow panes defer preview requests")
	require.Equal(t, "101", m.selected().GitHubID)

	m.inboxKey("j")
	require.Equal(t, "102", m.selected().GitHubID)
	cmd = m.inboxKey(keyEnter)
	m.Update(cmd())
	require.Contains(t, ansi.Strip(m.View().Content), "The description")

	cmd = m.inboxKey("a")
	require.Nil(t, m.inboxKey("a"), "do not dispatch a second action while pending")
	_, cmd = m.Update(cmd())
	for _, refresh := range cmd().(tea.BatchMsg) {
		m.Update(refresh())
	}
	require.True(t, archived.Load())
	require.Equal(t, "101", m.selected().GitHubID)
	require.Equal(t, "Archived", m.status)
	require.Equal(t, 1, m.page.Total)
}

func TestStaleListAndDetailResponses(t *testing.T) {
	m := newModel(t.Context(), nil, nil)
	m.loadPage(1, false)
	firstList := m.listSeq
	m.loadPage(1, false)
	m.Update(
		pageMsg{seq: firstList, result: notificationPage{Items: []notification{{GitHubID: "old"}}}},
	)
	require.Empty(t, m.page.Items)
	m.Update(
		pageMsg{seq: m.listSeq, result: notificationPage{Items: []notification{{GitHubID: "new"}}}},
	)
	require.Equal(t, "new", m.selected().GitHubID)

	m.Update(tea.WindowSizeMsg{Width: 126, Height: 25})
	firstDetail := m.detailSeq
	m.clearDetail()
	m.loadDetail(false)
	m.Update(detailMsg{seq: firstDetail, item: notification{GitHubID: "old"}})
	require.Empty(t, m.detail.GitHubID)
	m.Update(detailMsg{seq: m.detailSeq, item: notification{GitHubID: "new"}})
	require.Equal(t, "new", m.detail.GitHubID)
}

func TestSearchScope(t *testing.T) {
	m := newModel(t.Context(), nil, nil)
	m.selectView(savedView{Name: "Filter", Slug: "filter", Query: `"two  spaces" is:unread`})
	m.inboxKey("/")
	require.Equal(t, m.query, m.input.Value())
	m.input.SetValue("repo:octobud/octobud")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.Equal(t, inboxScreen, m.screen)
	require.Equal(t, "repo:octobud/octobud", m.query)
	require.Equal(t, "Filter", m.scope.Name)
	require.Empty(t, m.page.Items)
	t.Cleanup(m.listCancel)
}

func TestMergeQueueCommandFromListAndPreview(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/api/notifications/1/pull-request/merge", r.URL.Path)
		_, _ = w.Write([]byte(`{"result":"queued"}`))
	}))
	t.Cleanup(server.Close)
	api, err := newClient(server.URL)
	require.NoError(t, err)
	for _, preview := range []bool{false, true} {
		m := newModel(t.Context(), api, nil)
		m.page.Items = []notification{{GitHubID: "1", Type: typePullRequest}}
		m.previewFocus = preview
		m.inboxKey(":")
		m.input.SetValue("merge")
		cmd := m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		require.NotNil(t, cmd)
		require.True(t, m.acting)
		require.Nil(t, m.runCommand("merge"), "do not double-enqueue while pending")
		_, refresh := m.Update(cmd())
		require.NotNil(t, refresh)
		require.Equal(t, "Added to merge queue", m.status)
		require.False(t, m.acting)
		require.Equal(t, preview, m.previewFocus)
		m.listCancel()
	}
}

func TestActionOutcomeSurvivesNavigation(t *testing.T) {
	m := newModel(t.Context(), nil, nil)
	m.width, m.height = 80, 20
	m.page.Items = []notification{
		{GitHubID: "1", Type: typePullRequest},
		{GitHubID: "2", Type: typePullRequest},
	}
	cmd := m.runSelectedActionWithResult(func(context.Context, *client, string) (string, error) {
		return "Added to merge queue", nil
	})
	require.NotNil(t, cmd)
	msg := cmd()

	m.moveCursor(1) // Navigate away while the action is in flight.
	require.Empty(t, m.statusText(), "another item's outcome must not show here")
	_, refresh := m.Update(msg)
	require.NotNil(t, refresh)
	m.listCancel() // Finish the refresh, as applyPage would.
	m.listCancel = nil
	require.Empty(t, m.statusText())

	m.moveCursor(-1)
	require.Equal(t, "Added to merge queue", m.statusText())
	require.Contains(t, ansi.Strip(m.View().Content), "Added to merge queue")

	failed := actionMsg{id: "2", err: errors.New("merge queue unavailable")}
	m.Update(failed)
	m.moveCursor(1)
	require.Equal(t, "merge queue unavailable", m.statusText(), "failures are kept too")
}

func TestCommandInput(t *testing.T) {
	m := newModel(t.Context(), nil, nil)
	m.page.Items = []notification{{GitHubID: "1", Type: "Issue"}}
	m.inboxKey(":")
	require.Equal(t, commandScreen, m.screen)
	require.Equal(t, "z24, a, merge, ready, draft, view save", m.input.Placeholder)
	for _, alias := range []string{"a", "ap", "approve", " APPROVE "} {
		m.inboxKey(":")
		m.input.SetValue(alias)
		require.Nil(t, m.key(tea.KeyPressMsg{Code: tea.KeyEnter}))
		require.Equal(t, inboxScreen, m.screen)
		require.Equal(t, "This action is only available for pull requests", m.status, alias)
	}
	m.inboxKey(":")
	m.input.SetValue("not-a-command")
	require.Nil(t, m.key(tea.KeyPressMsg{Code: tea.KeyEnter}))
	require.Contains(t, m.status, "Unknown command")
}

func TestTerminalPaste(t *testing.T) {
	m := newModel(t.Context(), nil, nil)
	m.page.Items = []notification{{GitHubID: "1", Type: typePullRequest}}
	for _, tc := range []struct {
		key, initial, paste, want string
		screen                    screen
		cursor                    int
	}{
		{
			key: "/", screen: searchScreen, initial: "in:inbox is:unread", cursor: len("in:inbox "),
			paste: "repo:octobud/octobud\n", want: "in:inbox repo:octobud/octobud is:unread",
		},
		{key: ":", screen: commandScreen, paste: "\x1b[1mmerge\x1b[0m\r\n", want: "merge  "},
	} {
		m.inboxKey(tc.key)
		m.input.SetValue(tc.initial)
		m.input.SetCursor(tc.cursor)
		_, cmd := m.Update(tea.PasteMsg{Content: tc.paste})
		require.Nil(t, cmd, "pasting must not submit a query or command")
		require.Equal(t, tc.want, m.input.Value())
		require.Equal(t, tc.screen, m.screen)
		require.Equal(t, inbox.Query, m.query)
		require.False(t, m.acting)
		m.key(tea.KeyPressMsg{Code: tea.KeyEscape})
	}
	m.Update(tea.PasteMsg{Content: "z"})
	require.False(t, m.acting, "pasting in the inbox does not trigger shortcuts")
}

func TestPaneLayout(t *testing.T) {
	m := newModel(t.Context(), nil, nil)
	item := notification{GitHubID: "1", Title: strings.Repeat("修正🌿", 50)}
	m.page.Items = []notification{item}
	m.detail = item
	m.detail.Subject.Body = "Description\r\n" + strings.Repeat("川", 80) + "\x1b]52;c;ZXZpbA==\x07"
	for _, tc := range []struct {
		width, height int
		focus         bool
		preview       bool
	}{
		{80, 20, false, false},
		{52, 20, true, true},
		{120, 21, false, true},
		{24, 10, false, false},
		{10, 6, false, false},
	} {
		m.width, m.height, m.previewFocus = tc.width, tc.height, tc.focus
		view := m.View()
		require.True(t, view.AltScreen)
		lines := strings.Split(view.Content, "\n")
		require.LessOrEqual(t, len(lines), tc.height)
		for _, line := range lines {
			require.LessOrEqual(t, ansi.StringWidth(line), tc.width)
		}
		require.Equal(t, tc.preview, strings.Contains(view.Content, "PREVIEW"))
		require.NotContains(t, view.Content, "]52;")
	}
	require.Equal(t, "line 1\nline 2", cleanBody("line 1\r\n\x1b[2Jline 2\x07"))
}

func TestDraftCommands(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /api/notifications/1/pull-request/ready":
			fmt.Fprint(w, `{"result":"ready_for_review"}`)
		case "POST /api/notifications/1/pull-request/draft":
			fmt.Fprint(w, `{"result":"converted_to_draft"}`)
		case "POST /api/notifications/3/pull-request/ready":
			http.NotFound(w, r) // An older backend: the route doesn't exist.
		case "POST /api/notifications/2/pull-request/ready":
			w.WriteHeader(http.StatusConflict)
			fmt.Fprint(w, `{"error":"pull request is already ready for review"}`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	api, err := newClient(server.URL)
	require.NoError(t, err)
	for _, tc := range []struct {
		id, command, want string
		preview           bool
	}{
		{"1", "ready", "Marked ready for review", false},
		{"1", " DRAFT ", "Converted to draft", true},
		{"2", "ready", "pull request is already ready for review (HTTP 409)", false},
		{
			"3", "ready",
			"the running Octobud backend doesn't support :ready yet; restart Octobud to update it",
			false,
		},
	} {
		m := newModel(t.Context(), api, nil)
		m.page.Items = []notification{{GitHubID: tc.id, Type: typePullRequest}}
		m.previewFocus = tc.preview
		m.inboxKey(":")
		m.input.SetValue(tc.command)
		cmd := m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		require.NotNil(t, cmd, tc.command)
		m.Update(cmd())
		require.Equal(t, tc.want, m.statusText(), tc.command)
		if m.listCancel != nil {
			m.listCancel()
		}
	}

	m := newModel(t.Context(), nil, nil)
	m.page.Items = []notification{{GitHubID: "3", Type: "Issue"}}
	require.Nil(t, m.runCommand("ready"))
	require.Equal(t, "This action is only available for pull requests", m.status)
}
