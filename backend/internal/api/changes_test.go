package api

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/changes"
)

func TestChangeStreamRoute(t *testing.T) {
	router := chi.NewRouter()
	h := NewHandler(Services{}, WithChangeNotifier(changes.New(time.Millisecond)))
	router.Route("/api", h.RegisterAllRoutes)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events", http.NoBody)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	lines := bufio.NewScanner(resp.Body)
	require.True(t, lines.Scan())
	require.Equal(t, "event: hello", lines.Text())
}

func TestLifecycleRefreshSignalsItself(t *testing.T) {
	for path, want := range map[string]bool{
		"/api/notifications/pull-request-lifecycle": true,
		"/api/notifications/1/archive":              false,
		"/api/notifications/1/pull-request/merge":   false,
	} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, http.NoBody)
		require.Equal(t, want, signalsItself(r), path)
	}
}
