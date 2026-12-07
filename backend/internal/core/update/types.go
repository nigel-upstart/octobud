// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A GENERAL PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package update

import (
	"context"

	"github.com/octobud-hq/octobud/backend/internal/github/types"
)

// Release is a published release, as the ReleaseSource returns it.
type Release = types.Release

// ReleaseAsset is a downloadable file attached to a release.
type ReleaseAsset = types.ReleaseAsset

// ReleaseSource is the update checker's port to Octobud's published
// releases. The GitHub adapter (internal/github.ReleaseClient) implements it.
type ReleaseSource interface {
	// LatestRelease returns the newest release, or nil if there is none.
	// includePrereleases makes prereleases count as the newest release.
	LatestRelease(ctx context.Context, includePrereleases bool) (*Release, error)
}

// Info contains information about an available update
type Info struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	ReleaseName    string `json:"releaseName"`
	ReleaseNotes   string `json:"releaseNotes"`
	PublishedAt    string `json:"publishedAt"`
	DownloadURL    string `json:"downloadUrl"`
	AssetName      string `json:"assetName"`
	AssetSize      int64  `json:"assetSize"`
	IsPrerelease   bool   `json:"isPrerelease"`
}
