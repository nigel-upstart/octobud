package tui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/require"
)

func scrollingModel(t *testing.T) *model {
	t.Helper()
	m := newModel(t.Context(), nil, nil)
	m.width, m.height = 80, 20
	for i := range 30 {
		m.page.Items = append(m.page.Items, notification{GitHubID: fmt.Sprint(i + 1)})
		m.views = append(m.views, savedView{Name: fmt.Sprint(i)})
	}
	m.detail = m.page.Items[0]
	m.detailID = m.detail.GitHubID
	m.detail.Subject.Body = strings.Repeat("A line of description\n", 100)
	t.Cleanup(func() {
		if m.detailCancel != nil {
			m.detailCancel()
		}
	})
	return m
}

func TestPreviewScrollingKeys(t *testing.T) {
	m := scrollingModel(t)
	m.previewFocus = true
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	require.Equal(t, 1, m.previewScroll)
	m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	require.Zero(t, m.previewScroll)
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	page := m.previewScroll
	require.Greater(t, page, 1, "Space should scroll by a viewport, not a line")
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Mod: tea.ModShift})
	require.Zero(t, m.previewScroll)
	m.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	require.Equal(t, page, m.previewScroll)
	m.Update(tea.KeyPressMsg{Code: tea.KeyPgUp})
	require.Zero(t, m.previewScroll)
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	bottom := max(0, len(m.previewLines())-m.contentHeight()+1)
	require.Equal(t, bottom, m.previewScroll)
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	require.Equal(t, bottom, m.previewScroll, "clamp at the bottom")
	m.Update(tea.KeyPressMsg{Code: tea.KeyHome})
	require.Zero(t, m.previewScroll)
	require.Zero(t, m.cursor, "scrolling preview must not change the notification")
}

func TestClickSelectsNotificationRow(t *testing.T) {
	m := scrollingModel(t)
	m.Update(tea.MouseClickMsg{X: 4, Y: 8, Button: tea.MouseLeft})
	require.Equal(t, 2, m.cursor, "clicking the title line selects its notification")
	require.False(t, m.previewFocus)
	m.Update(tea.MouseClickMsg{X: 4, Y: 9, Button: tea.MouseLeft})
	require.Equal(t, 2, m.cursor, "the metadata line selects the same notification")
	m.Update(tea.MouseClickMsg{X: 4, Y: 3, Button: tea.MouseLeft})
	require.Equal(t, 2, m.cursor, "the list heading is not a notification")
	m.Update(tea.MouseClickMsg{X: 4, Y: 4, Button: tea.MouseRight})
	require.Equal(t, 2, m.cursor, "only primary clicks select")

	m.width = 130
	m.Update(tea.MouseClickMsg{X: m.width - 1, Y: 4, Button: tea.MouseLeft})
	require.Equal(t, 2, m.cursor, "the preview pane never changes list selection")
	m.Update(tea.MouseClickMsg{X: m.listWidth(), Y: 4, Button: tea.MouseLeft})
	require.Equal(t, 2, m.cursor, "the divider does not select")
	m.Update(tea.MouseClickMsg{X: 4, Y: 6, Button: tea.MouseLeft})
	require.Equal(t, 1, m.cursor, "left split pane remains selectable")

	m.width, m.previewFocus = 80, true
	m.Update(tea.MouseClickMsg{X: 4, Y: 10, Button: tea.MouseLeft})
	require.Equal(t, 1, m.cursor, "narrow preview absorbs content clicks")
	m.previewFocus, m.screen = false, searchScreen
	m.Update(tea.MouseClickMsg{X: 4, Y: 10, Button: tea.MouseLeft})
	require.Equal(t, 1, m.cursor, "search does not change selection")
}

func TestClickSelectsView(t *testing.T) {
	m := scrollingModel(t)
	m.views = []savedView{
		{Name: "Open", Slug: "open", Query: "is:open"},
		{Name: "Snoozed", Slug: "snoozed", Query: "is:snoozed"},
	}
	m.screen = pickerScreen
	m.Update(tea.MouseClickMsg{X: 4, Y: 4, Button: tea.MouseLeft})
	require.Equal(t, "snoozed", m.scope.Slug)
	require.Equal(t, "is:snoozed", m.query)
	require.Equal(t, inboxScreen, m.screen)

	m.screen = pickerScreen
	m.Update(tea.MouseClickMsg{X: 4, Y: 2, Button: tea.MouseLeft})
	require.Equal(t, pickerScreen, m.screen, "the divider is not a view")
	m.Update(tea.MouseClickMsg{X: 4, Y: 3, Button: tea.MouseRight})
	require.Equal(t, pickerScreen, m.screen, "only primary clicks select")
}

func TestNativeTextSelection(t *testing.T) {
	for _, s := range []screen{inboxScreen, pickerScreen, helpScreen} {
		m := scrollingModel(t)
		m.screen = s
		m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
		require.Equal(t, tea.MouseModeNone, m.View().MouseMode)
		require.Contains(t, m.View().Content, "Drag to highlight text")

		m.Update(tea.MouseClickMsg{X: 4, Y: 8, Button: tea.MouseLeft})
		m.Update(tea.MouseWheelMsg{X: 4, Y: 8, Button: tea.MouseWheelDown})
		m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		require.Equal(t, s, m.screen)
		require.Zero(t, m.cursor)
		require.Zero(t, m.viewCursor)
		require.Zero(t, m.helpScroll)

		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		require.Equal(t, s, m.screen, "Escape exits text selection before navigating back")
		require.Equal(t, tea.MouseModeCellMotion, m.View().MouseMode)
	}
}

func TestWheelTargetsPaneWithoutStealingFocus(t *testing.T) {
	m := scrollingModel(t)
	m.width = 130
	m.Update(tea.MouseWheelMsg{X: m.width - 2, Y: 6, Button: tea.MouseWheelDown})
	require.Equal(t, 3, m.previewScroll)
	require.False(t, m.previewFocus, "scrolling over the preview shouldn't steal keyboard focus")
	require.Zero(t, m.cursor)
	m.Update(tea.MouseWheelMsg{X: m.width - 2, Y: 6, Button: tea.MouseWheelUp})
	require.Zero(t, m.previewScroll)
	m.previewFocus = true
	m.Update(tea.MouseWheelMsg{X: 2, Y: 6, Button: tea.MouseWheelDown})
	require.Equal(t, 1, m.cursor)
	require.True(t, m.previewFocus)
	require.Equal(t, tea.MouseModeCellMotion, m.View().MouseMode)
}

func TestWheelNarrowPaneAndIgnoredAreas(t *testing.T) {
	m := scrollingModel(t)
	m.Update(tea.MouseWheelMsg{X: 4, Y: 6, Button: tea.MouseWheelDown})
	require.Equal(t, 1, m.cursor)
	m = scrollingModel(t)
	m.previewFocus = true
	m.Update(tea.MouseWheelMsg{X: 4, Y: 6, Button: tea.MouseWheelDown})
	require.Equal(t, 3, m.previewScroll)
	for _, msg := range []tea.MouseWheelMsg{
		{X: 4, Y: 1, Button: tea.MouseWheelDown},
		{X: 4, Y: m.height - 1, Button: tea.MouseWheelDown},
		{X: -1, Y: 6, Button: tea.MouseWheelDown},
		{X: m.width, Y: 6, Button: tea.MouseWheelDown},
		{X: 4, Y: 6, Button: tea.MouseWheelLeft},
	} {
		m.Update(msg)
		require.Equal(t, 3, m.previewScroll)
		require.Zero(t, m.cursor)
	}
	m.screen = searchScreen
	m.input.SetValue("two words")
	m.input.Focus()
	m.Update(tea.MouseWheelMsg{X: 4, Y: 6, Button: tea.MouseWheelDown})
	require.Equal(t, 3, m.previewScroll)
	require.Equal(t, "two words", m.input.Value())
	m.key(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	require.Equal(t, "two words ", m.input.Value(), "Space still types in queries")
}

func TestListPickerAndHelpPaging(t *testing.T) {
	m := scrollingModel(t)
	m.inboxKey("space")
	require.Equal(t, m.visibleRows(), m.cursor)
	m.inboxKey("end")
	require.Equal(t, len(m.page.Items)-1, m.cursor)
	m.inboxKey("home")
	require.Zero(t, m.cursor)
	for _, s := range []screen{pickerScreen, helpScreen} {
		m.screen = s
		m.key(tea.KeyPressMsg{Code: tea.KeyEnd})
		if s == pickerScreen {
			require.Equal(t, len(m.views)-1, m.viewCursor)
		} else {
			require.Equal(t, len(helpLines)-m.contentHeight(), m.helpScroll)
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyHome})
		require.Zero(t, m.viewCursor)
		require.Zero(t, m.helpScroll)
		m.Update(tea.MouseWheelMsg{X: 4, Y: 6, Button: tea.MouseWheelDown})
		if s == pickerScreen {
			require.Equal(t, 1, m.viewCursor)
			m.viewCursor = 0
		} else {
			require.Equal(t, 3, m.helpScroll)
		}
	}
}

func TestWheelContinuesAcrossPages(t *testing.T) {
	var mu sync.Mutex
	var requested []string
	pages := func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), requested...)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		mu.Lock()
		requested = append(requested, page)
		mu.Unlock()
		items := make([]string, 30)
		for i := range items {
			items[i] = fmt.Sprintf(`{"githubId":"p%s-%d"}`, page, i)
		}
		fmt.Fprintf(w, `{"notifications":[%s],"total":90,"page":%s,"pageSize":30}`,
			strings.Join(items, ","), page)
	}))
	t.Cleanup(server.Close)
	api, err := newClient(server.URL)
	require.NoError(t, err)
	m := newModel(t.Context(), api, nil)
	m.width, m.height = 80, 20
	m.Update(m.loadPage(1, false)())
	down := tea.MouseWheelMsg{X: 4, Y: 6, Button: tea.MouseWheelDown}
	up := tea.MouseWheelMsg{X: 4, Y: 6, Button: tea.MouseWheelUp}

	for range 29 {
		m.Update(down)
	}
	require.Equal(t, "p1-29", m.selected().GitHubID, "within a page the wheel moves item by item")
	require.Equal(t, []string{"1"}, pages())

	_, cmd := m.Update(down)
	require.NotNil(t, cmd)
	require.Equal(t, "p1-29", m.selected().GitHubID, "the current page stays while loading")
	_, ignored := m.Update(down)
	require.Nil(t, ignored, "wheel events during a load don't skip pages")
	m.Update(cmd())
	require.Equal(t, 2, m.page.Page)
	require.Equal(t, "p2-0", m.selected().GitHubID)

	m.Update(down)
	require.Equal(t, "p2-1", m.selected().GitHubID)
	m.Update(up)
	_, cmd = m.Update(up)
	require.NotNil(t, cmd)
	m.Update(cmd())
	require.Equal(t, 1, m.page.Page)
	require.Equal(
		t, "p1-29", m.selected().GitHubID,
		"scrolling up lands on the previous page's last item",
	)

	_, cmd = m.Update(down)
	m.Update(cmd())
	m.cursor = 29 // Jump to the end of page 2, then scroll onto page 3.
	_, cmd = m.Update(down)
	m.Update(cmd())
	require.Equal(t, 3, m.page.Page)
	require.Equal(t, "p3-0", m.selected().GitHubID)
	m.cursor = 29
	_, cmd = m.Update(down)
	require.Nil(t, cmd, "the last page doesn't wrap")
	require.Equal(t, "p3-29", m.selected().GitHubID)
	m.cursor = 0
	m.page.Page = 1
	_, cmd = m.Update(up)
	require.Nil(t, cmd, "the first page doesn't wrap")
	require.Equal(t, []string{"1", "2", "1", "2", "3"}, pages())
}
