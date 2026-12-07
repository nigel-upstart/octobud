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

package github

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/version"
)

func newTestReleaseClient(t *testing.T, handler http.HandlerFunc) *ReleaseClient {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := NewReleaseClient(zap.NewNop())
	c.baseURL = srv.URL
	return c
}

func TestLatestRelease(t *testing.T) {
	c := newTestReleaseClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/repos/octobud-hq/octobud/releases/latest", r.URL.Path)
		require.Equal(t, "Octobud/"+version.Get(), r.Header.Get("User-Agent"))
		_, _ = w.Write([]byte(`{"tag_name":"v1.2.3","name":"One","body":"notes",
			"prerelease":false,"published_at":"2025-01-01T00:00:00Z",
			"assets":[{"name":"octobud-macos-arm64.pkg","browser_download_url":"https://x/y.pkg",
			"size":42,"content_type":"application/octet-stream"}]}`))
	})
	release, err := c.LatestRelease(t.Context(), false)
	require.NoError(t, err)
	require.NotNil(t, release)
	require.Equal(t, "v1.2.3", release.TagName)
	require.Equal(t, "One", release.Name)
	require.Equal(t, "notes", release.Body)
	require.Equal(t, "2025-01-01T00:00:00Z", release.PublishedAt)
	require.Len(t, release.Assets, 1)
	require.Equal(t, "https://x/y.pkg", release.Assets[0].BrowserDownloadURL)
	require.Equal(t, int64(42), release.Assets[0].Size)
}

func TestLatestReleaseIncludingPrereleases(t *testing.T) {
	c := newTestReleaseClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/repos/octobud-hq/octobud/releases", r.URL.Path)
		_, _ = w.Write([]byte(`[{"tag_name":"v2.0.0-beta.1","prerelease":true},{"tag_name":"v1.9.0"}]`))
	})
	release, err := c.LatestRelease(t.Context(), true)
	require.NoError(t, err)
	require.Equal(t, "v2.0.0-beta.1", release.TagName)
	require.True(t, release.Prerelease)
}

func TestLatestReleaseNone(t *testing.T) {
	t.Run("latest is not found", func(t *testing.T) {
		c := newTestReleaseClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		})
		release, err := c.LatestRelease(t.Context(), false)
		require.NoError(t, err)
		require.Nil(t, release)
	})
	t.Run("empty release list", func(t *testing.T) {
		c := newTestReleaseClient(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`[]`))
		})
		release, err := c.LatestRelease(t.Context(), true)
		require.NoError(t, err)
		require.Nil(t, release)
	})
}

func TestLatestReleaseErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		status             int
		body               string
		includePrereleases bool
		want               string
	}{
		"list not found":   {http.StatusNotFound, "", true, "GitHub API returned status 404"},
		"server error":     {http.StatusBadGateway, "", false, "GitHub API returned status 502"},
		"bad release":      {http.StatusOK, "[", false, "failed to decode release"},
		"bad release list": {http.StatusOK, "{", true, "failed to decode releases"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newTestReleaseClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})
			_, err := c.LatestRelease(t.Context(), tc.includePrereleases)
			require.ErrorContains(t, err, tc.want)
		})
	}
}
