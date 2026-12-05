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

package update

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/version"
)

type fakeReleases struct {
	release            *Release
	err                error
	includePrereleases bool
}

func (f *fakeReleases) LatestRelease(_ context.Context, includePrereleases bool) (*Release, error) {
	f.includePrereleases = includePrereleases
	return f.release, f.err
}

func withVersion(t *testing.T, v string) {
	t.Helper()
	old := version.Version
	version.Version = v
	t.Cleanup(func() { version.Version = old })
}

func TestCheckForUpdates(t *testing.T) {
	withVersion(t, "v1.0.0")

	t.Run("newer release", func(t *testing.T) {
		src := &fakeReleases{release: &Release{
			TagName: "v1.1.0-beta.1", Name: "Beta", Body: "notes", Prerelease: true,
			PublishedAt: "2025-01-01T00:00:00Z",
		}}
		info, err := NewService(zap.NewNop(), src).CheckForUpdates(t.Context(), true)
		require.NoError(t, err)
		require.True(t, src.includePrereleases)
		require.NotNil(t, info)
		require.Equal(t, "v1.0.0", info.CurrentVersion)
		require.Equal(t, "1.1.0-beta.1", info.LatestVersion)
		require.Equal(t, "Beta", info.ReleaseName)
		require.Equal(t, "notes", info.ReleaseNotes)
		require.True(t, info.IsPrerelease)
	})

	t.Run("up to date", func(t *testing.T) {
		src := &fakeReleases{release: &Release{TagName: "v1.0.0"}}
		info, err := NewService(zap.NewNop(), src).CheckForUpdates(t.Context(), false)
		require.NoError(t, err)
		require.False(t, src.includePrereleases)
		require.Nil(t, info)
	})

	t.Run("no releases", func(t *testing.T) {
		info, err := NewService(zap.NewNop(), &fakeReleases{}).CheckForUpdates(t.Context(), false)
		require.NoError(t, err)
		require.Nil(t, info)
	})

	t.Run("source fails", func(t *testing.T) {
		boom := errors.New("boom")
		_, err := NewService(nil, &fakeReleases{err: boom}).CheckForUpdates(t.Context(), false)
		require.ErrorIs(t, err, boom)
	})
}
