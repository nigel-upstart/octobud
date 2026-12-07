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
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestWatchChangesReconnects(t *testing.T) {
	old := reconnectDelay
	reconnectDelay = 10 * time.Millisecond
	t.Cleanup(func() { reconnectDelay = old })

	var connections atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/events", r.URL.Path)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: hello\ndata: {\"version\":4}\n\n: keepalive\n\n")
		if connections.Add(1) == 1 {
			// First connection: one change, then the backend "restarts".
			fmt.Fprint(w, "event: changed\ndata: {\"version\":5}\n\n")
			return
		}
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)
	api, err := newClient(server.URL)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	out := make(chan backendEventMsg, 10)
	done := make(chan struct{})
	go func() {
		api.watchChanges(ctx, out)
		close(done)
	}()
	next := func() backendEventMsg {
		select {
		case msg := <-out:
			return msg
		case <-time.After(2 * time.Second):
			t.Fatal("no backend event")
			return backendEventMsg{}
		}
	}
	require.Equal(t, backendEventMsg{hello: true}, next())
	require.Equal(t, backendEventMsg{}, next())
	require.Equal(t, backendEventMsg{hello: true}, next(), "reconnecting says events may be missed")
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("watcher didn't stop with its context")
	}
}

func TestWatchChangesToleratesOlderBackends(t *testing.T) {
	old := reconnectDelay
	reconnectDelay = 10 * time.Millisecond
	t.Cleanup(func() { reconnectDelay = old })
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		http.NotFound(w, nil)
	}))
	t.Cleanup(server.Close)
	api, err := newClient(server.URL)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	out := make(chan backendEventMsg, 1)
	api.watchChanges(ctx, out)
	require.Empty(t, out)
	require.Greater(t, requests.Load(), int32(1), "keeps retrying quietly")
}

type liveBackend struct {
	lists, details atomic.Int32
	failList       atomic.Bool
}

func newLiveModel(t *testing.T) (*model, *liveBackend) {
	t.Helper()
	backend := &liveBackend{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/views":
			fmt.Fprint(w, `{"views":[{"slug":"inbox","name":"Inbox","query":"in:inbox"}]}`)
		case r.URL.Path == "/api/notifications":
			backend.lists.Add(1)
			if backend.failList.Load() {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			fmt.Fprint(w, `{"notifications":[{"githubId":"1"},{"githubId":"2"},{"githubId":"3"}],`+
				`"total":3,"page":1,"pageSize":30}`)
		case strings.HasPrefix(r.URL.Path, "/api/notifications/"):
			backend.details.Add(1)
			id := strings.TrimPrefix(r.URL.Path, "/api/notifications/")
			fmt.Fprintf(w, `{"notification":{"githubId":%q,"subjectRaw":{"body":%q}}}`,
				id, strings.Repeat("line\n", 60))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	api, err := newClient(server.URL)
	require.NoError(t, err)
	m := newModel(t.Context(), api, nil)
	m.Update(tea.WindowSizeMsg{Width: 130, Height: 20}) // Wide: the preview loads.
	run(m, m.loadViews(true))
	require.Equal(t, int32(1), backend.lists.Load())
	return m, backend
}

// run executes a command and feeds its messages back, like the program loop.
func run(m *model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case nil:
	case tea.BatchMsg:
		for _, c := range msg {
			run(m, c)
		}
	default:
		_, next := m.Update(msg)
		run(m, next)
	}
}

func TestBackendChangeReloadsQuietly(t *testing.T) {
	m, backend := newLiveModel(t)
	run(m, m.moveCursor(1))
	require.Equal(t, "2", m.detail.GitHubID)
	m.previewScroll, m.status = 4, "Saved view Triage"
	details := backend.details.Load()

	_, cmd := m.Update(backendEventMsg{})
	require.NotNil(t, cmd)
	content := ansi.Strip(m.View().Content)
	require.NotContains(t, content, "Loading notifications", "no flicker while reloading")
	require.NotContains(t, content, "Loading description")
	require.Contains(t, content, "Saved view Triage")
	run(m, cmd)

	require.Equal(t, int32(2), backend.lists.Load())
	require.Equal(t, details+1, backend.details.Load(), "the preview is re-read too")
	require.Equal(t, "2", m.selected().GitHubID)
	require.Equal(t, 4, m.previewScroll, "the reader keeps their place")
	require.Equal(t, "Saved view Triage", m.status)
	require.False(t, m.stale)
}

func TestBackgroundPaneReloadsOnceOnFocus(t *testing.T) {
	m, backend := newLiveModel(t)
	m.Update(tea.BlurMsg{})
	for range 3 {
		_, cmd := m.Update(backendEventMsg{})
		run(m, cmd)
	}
	require.Equal(t, int32(1), backend.lists.Load(), "nothing reloads in the background")

	_, cmd := m.Update(tea.FocusMsg{})
	run(m, cmd)
	require.Equal(t, int32(2), backend.lists.Load(), "one reload for all missed changes")
	_, cmd = m.Update(tea.FocusMsg{})
	run(m, cmd)
	require.Equal(t, int32(2), backend.lists.Load(), "focus alone doesn't reload")
}

func TestChangeDuringLoadReloadsAfterIt(t *testing.T) {
	m, backend := newLiveModel(t)
	load := m.loadPage(1, true)
	_, cmd := m.Update(backendEventMsg{})
	run(m, cmd)
	require.Equal(t, int32(1), backend.lists.Load(), "the in-flight load isn't interrupted")
	run(m, load)
	require.Equal(t, int32(3), backend.lists.Load(), "then one more load picks up the change")
}

func TestStreamHello(t *testing.T) {
	m, backend := newLiveModel(t)
	_, cmd := m.Update(backendEventMsg{hello: true})
	run(m, cmd)
	require.Equal(t, int32(1), backend.lists.Load(), "the first connection needs no reload")

	_, cmd = m.Update(backendEventMsg{hello: true})
	run(m, cmd)
	require.Equal(t, int32(2), backend.lists.Load(), "a reconnect may have missed changes")

	// A backend that wasn't up for the startup load: its first hello recovers.
	m, backend = newLiveModel(t)
	m.listErr = errors.New("can't reach Octobud")
	_, cmd = m.Update(backendEventMsg{hello: true})
	run(m, cmd)
	require.Equal(t, int32(2), backend.lists.Load())
	require.NoError(t, m.listErr)
}

func TestFailedBackgroundReadKeepsPreview(t *testing.T) {
	m, backend := newLiveModel(t)
	require.Equal(t, "1", m.detail.GitHubID)
	backend.failList.Store(true)
	_, cmd := m.Update(backendEventMsg{})
	run(m, cmd)
	// The list reports the failure; the preview still shows the last good copy.
	require.Error(t, m.listErr)
	require.Equal(t, "1", m.detail.GitHubID)
	require.Contains(t, ansi.Strip(m.View().Content), "line")
}
