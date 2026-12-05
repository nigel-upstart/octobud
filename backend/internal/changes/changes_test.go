package changes

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func receive(t *testing.T, ch <-chan uint64) uint64 {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("no change signal")
		return 0
	}
}

func requireQuiet(t *testing.T, ch <-chan uint64) {
	t.Helper()
	select {
	case v := <-ch:
		t.Fatalf("unexpected change signal %d", v)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestBurstsCoalesce(t *testing.T) {
	n := New(20 * time.Millisecond)
	updates, cancel := n.Subscribe()
	defer cancel()
	for range 100 {
		n.Changed()
	}
	require.Equal(t, uint64(100), receive(t, updates))
	requireQuiet(t, updates)

	n.Changed()
	require.Equal(t, uint64(101), receive(t, updates))

	var nilNotifier *Notifier
	require.NotPanics(t, nilNotifier.Changed, "producers may call an unconfigured notifier")
}

func TestSlowSubscriberGetsLatestWithoutBlocking(t *testing.T) {
	n := New(time.Millisecond)
	slow, cancelSlow := n.Subscribe()
	defer cancelSlow()
	for range 3 {
		n.Changed()
		time.Sleep(20 * time.Millisecond) // Separate windows; slow never reads.
	}
	require.Equal(t, uint64(3), receive(t, slow), "only the latest version is kept")

	cancelSlow()
	n.Changed()
	time.Sleep(20 * time.Millisecond)
	requireQuiet(t, slow)
}

func TestMiddlewareSignalsSuccessfulWrites(t *testing.T) {
	n := New(time.Millisecond)
	updates, cancel := n.Subscribe()
	defer cancel()
	skip := func(r *http.Request) bool { return strings.HasSuffix(r.URL.Path, "/self") }
	handler := n.Middleware(skip)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("status") {
		case "400":
			w.WriteHeader(http.StatusBadRequest)
		case "204":
			w.WriteHeader(http.StatusNoContent)
		default:
			_, _ = w.Write([]byte("ok")) // Implicit 200.
		}
	}))
	do := func(method, target string) {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(
			context.Background(), method, target, http.NoBody))
	}

	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		do(method, "/api/notifications")
		requireQuiet(t, updates)
	}
	do(http.MethodPost, "/api/notifications/1/archive?status=400")
	requireQuiet(t, updates)
	do(http.MethodPost, "/api/self")
	requireQuiet(t, updates)

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		do(method, "/api/views?status=204")
		receive(t, updates)
	}
	do(http.MethodPost, "/api/notifications/1/archive")
	receive(t, updates)
}

func TestEventStream(t *testing.T) {
	n := New(time.Millisecond)
	server := httptest.NewUnstartedServer(n)
	// Like the app server: a short write timeout must not end the stream.
	server.Config.WriteTimeout = 100 * time.Millisecond
	server.Start()
	t.Cleanup(server.Close)

	resp, err := http.Get(server.URL) //nolint:noctx // Closed by test cleanup.
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, "text/event-stream", resp.Header.Get("Content-Type"))
	lines := bufio.NewScanner(resp.Body)
	next := func() string {
		require.True(t, lines.Scan())
		return lines.Text()
	}
	require.Equal(t, "event: hello", next())
	require.Equal(t, `data: {"version":0}`, next())
	require.Empty(t, next())

	time.Sleep(250 * time.Millisecond) // Past the write timeout.
	n.Changed()
	require.Equal(t, "event: changed", next())
	require.Equal(t, `data: {"version":1}`, next())
}
