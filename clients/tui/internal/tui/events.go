package tui

import (
	"bufio"
	"context"
	"net/http"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// reconnectDelay paces reconnecting to the change stream, e.g. while the
// desktop backend restarts. Older backends without the stream also land here.
var reconnectDelay = 3 * time.Second

// backendEventMsg says the backend's data may have changed. hello marks a new
// stream connection: events may have been missed while disconnected.
type backendEventMsg struct{ hello bool }

// watchChanges follows the backend's change stream until ctx ends,
// reconnecting as needed. Sends never block: a queued event already means
// "reload", so further events are dropped until it's read.
func (c *client) watchChanges(ctx context.Context, out chan<- backendEventMsg) {
	for ctx.Err() == nil {
		c.followChanges(ctx, out)
		select {
		case <-ctx.Done():
		case <-time.After(reconnectDelay):
		}
	}
}

func (c *client) followChanges(ctx context.Context, out chan<- backendEventMsg) {
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, c.base.JoinPath("api", "events").String(), http.NoBody,
	)
	if err != nil {
		return
	}
	req.Header.Set("Accept", "text/event-stream")
	resp, err := c.stream.Do(req)
	if err != nil {
		return
	}
	defer func() {
		//nolint:errcheck // Read-only stream; there is nothing to commit.
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != http.StatusOK {
		return // e.g. an older backend without the stream; retried after a delay.
	}
	lines := bufio.NewScanner(resp.Body)
	for lines.Scan() {
		event, ok := strings.CutPrefix(lines.Text(), "event:")
		if !ok {
			continue // Data, keepalive comments, and blank separators.
		}
		switch strings.TrimSpace(event) {
		case "hello":
			send(out, backendEventMsg{hello: true})
		case "changed":
			send(out, backendEventMsg{})
		}
	}
	// The stream ended: the backend closed it or reading failed. Either way
	// watchChanges reconnects after a delay, so the read error needs no other
	// handling.
	_ = lines.Err()
}

func send(out chan<- backendEventMsg, msg backendEventMsg) {
	select {
	case out <- msg:
	default:
	}
}

func (m *model) waitForBackend() tea.Cmd {
	events, ctx := m.backendEvents, m.ctx
	if events == nil {
		return nil
	}
	return func() tea.Msg {
		select {
		case msg := <-events:
			return msg
		case <-ctx.Done():
			return nil
		}
	}
}

// onBackendEvent marks the view stale; Update reconciles once it's safe.
func (m *model) onBackendEvent(msg backendEventMsg) tea.Cmd {
	firstHello := msg.hello && !m.streamSeen
	m.streamSeen = m.streamSeen || msg.hello
	// The first connection only says the stream works; the startup load is
	// already current unless it failed (e.g. the backend was still starting).
	if !firstHello || m.listErr != nil || m.viewsErr != nil {
		m.stale = true
	}
	return m.waitForBackend()
}

func (m *model) busy() bool { return m.listCancel != nil || m.acting || m.saving }

// shouldReconcile is checked after every update. Background panes wait for
// focus, busy ones for their in-flight work, and nothing reloads before the
// first view has been chosen.
func (m *model) shouldReconcile() bool {
	return m.stale && m.focused && !m.busy() && m.listSeq > 0
}

// reconcile quietly reloads views and the current page, keeping the selected
// item, its preview, and the scroll position.
func (m *model) reconcile() tea.Cmd {
	m.stale = false
	return tea.Batch(
		m.loadViews(false),
		m.fetchPage(max(m.page.Page, 1), m.selected().GitHubID, 0, true),
	)
}

// refreshDetail re-reads the previewed item without clearing it first.
func (m *model) refreshDetail() tea.Cmd {
	id := m.selected().GitHubID
	if id == "" || id != m.detail.GitHubID {
		return m.loadDetail(false)
	}
	if m.detailCancel != nil {
		m.detailCancel()
	}
	m.detailSeq++
	ctx, cancel := context.WithCancel(m.ctx)
	m.detailID, m.detailCancel = id, cancel
	seq, api := m.detailSeq, m.api
	return func() tea.Msg {
		item, err := api.detail(ctx, id)
		return detailMsg{seq: seq, item: item, err: err}
	}
}
