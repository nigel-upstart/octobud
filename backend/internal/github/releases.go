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
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/version"
)

// octobudRepo is the repository whose releases the update checker reads.
const octobudRepo = "octobud-hq/octobud"

// ReleaseClient reads Octobud's published releases from GitHub's Releases
// API, without authentication. It implements the update checker's
// ReleaseSource port.
type ReleaseClient struct {
	httpClient *http.Client
	baseURL    string
	repo       string
	logger     *zap.Logger
}

// NewReleaseClient returns a client for Octobud's releases on github.com.
func NewReleaseClient(logger *zap.Logger) *ReleaseClient {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &ReleaseClient{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    githubAPIBase,
		repo:       octobudRepo,
		logger:     logger,
	}
}

// LatestRelease returns the newest release, or nil if the repository has
// none. Without includePrereleases it asks for the latest stable release;
// with it, it takes the first (newest) entry of the release list.
func (c *ReleaseClient) LatestRelease(
	ctx context.Context,
	includePrereleases bool,
) (*types.Release, error) {
	url := fmt.Sprintf("%s/repos/%s/releases/latest", c.baseURL, c.repo)
	if includePrereleases {
		url = fmt.Sprintf("%s/repos/%s/releases", c.baseURL, c.repo)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "Octobud/"+version.Get())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch releases: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			c.logger.Warn("failed to close response body", zap.Error(closeErr))
		}
	}()

	// /releases/latest answers 404 when there are no (stable) releases.
	if resp.StatusCode == http.StatusNotFound && !includePrereleases {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	if !includePrereleases {
		var release types.Release
		if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
			return nil, fmt.Errorf("failed to decode release: %w", err)
		}
		return &release, nil
	}
	var releases []types.Release
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return nil, fmt.Errorf("failed to decode releases: %w", err)
	}
	if len(releases) == 0 {
		return nil, nil
	}
	return &releases[0], nil
}
