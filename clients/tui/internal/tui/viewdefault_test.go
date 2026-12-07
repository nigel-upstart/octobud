package tui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func defaultViewsModel(t *testing.T) (*model, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			fmt.Fprint(w, `{"views":[]}`) // Reload after saving; contents don't matter.
			return
		}
		var body struct {
			IsDefault *bool `json:"isDefault"`
			Name      *string
			Query     *string
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.NotNil(t, body.IsDefault)
		require.Nil(t, body.Name, "only the default flag changes")
		require.Nil(t, body.Query)
		mu.Lock()
		requests = append(requests, fmt.Sprintf("%s %s %t", r.Method, r.URL.Path, *body.IsDefault))
		mu.Unlock()
	}))
	t.Cleanup(server.Close)
	api, err := newClient(server.URL)
	require.NoError(t, err)
	m := newModel(t.Context(), api, nil)
	m.width, m.height = 90, 20
	m.views = []savedView{
		{ID: "v-open", Name: "open", Slug: "open"},
		{ID: "v-mine", Name: "My PRs", Slug: "my-prs", IsDefault: true},
		{ID: "inbox", Name: "Inbox", Slug: "inbox", SystemView: true},
		{ID: "archive", Name: "Archive", Slug: "archive", SystemView: true},
	}
	return m, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), requests...)
	}
}

func pressStar(m *model, index int) tea.Cmd {
	m.screen, m.viewCursor = pickerScreen, index
	_, cmd := m.Update(tea.KeyPressMsg{Code: '*', Text: "*"})
	return cmd
}

func TestStarMakesSavedViewTheOnlyDefault(t *testing.T) {
	m, requests := defaultViewsModel(t)
	m.inboxKey("v")
	picker := ansi.Strip(m.View().Content)
	require.Contains(t, picker, "* set default")
	require.Regexp(t, `My PRs +default · 0 unread`, picker, "the current default is marked")

	cmd := pressStar(m, 0)
	require.NotNil(t, cmd)
	require.Nil(t, pressStar(m, 0), "no second request while one is pending")
	_, reload := m.Update(cmd())
	require.NotNil(t, reload, "the view list reloads")
	require.Equal(t, []string{
		"PUT /api/views/v-mine false", // The old default is cleared first.
		"PUT /api/views/v-open true",
	}, requests())
	require.Equal(t, "open is now the default view", m.status)
	require.Equal(t, pickerScreen, m.screen)
}

func TestStarOnInboxClearsSavedDefaults(t *testing.T) {
	m, requests := defaultViewsModel(t)
	cmd := pressStar(m, 2)
	require.NotNil(t, cmd)
	m.Update(cmd())
	require.Equal(t, []string{"PUT /api/views/v-mine false"}, requests())
	require.Equal(t, "Inbox is now the default view", m.status)
}

func TestStarRejectsOtherBuiltInsAndCurrentDefault(t *testing.T) {
	m, requests := defaultViewsModel(t)
	require.Nil(t, pressStar(m, 3))
	require.Equal(t, "Only Inbox and saved views can be the default view", m.status)
	require.Contains(t, ansi.Strip(m.View().Content), "Only Inbox and saved views")

	require.Nil(t, pressStar(m, 1))
	require.Equal(t, "My PRs is already the default view", m.status)
	require.Empty(t, requests())

	m.views[1].IsDefault = false // No saved default: Inbox is the default.
	require.Equal(t, "inbox", defaultView(m.views))
	require.Nil(t, pressStar(m, 2))
	require.Equal(t, "Inbox is already the default view", m.status)
}
