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
	"github.com/octobud-hq/octobud/backend/internal/api/diagnostics"
	coregithub "github.com/octobud-hq/octobud/backend/internal/core/github"
	"github.com/octobud-hq/octobud/backend/internal/core/pullrequest"
	"github.com/octobud-hq/octobud/backend/internal/core/retry"
	"github.com/octobud-hq/octobud/backend/internal/core/timeline"
	"github.com/octobud-hq/octobud/backend/internal/core/update"
	"github.com/octobud-hq/octobud/backend/internal/sync"
)

// The adapter implements the application's ports. Production code can't
// assert this here without importing the application, so the tests do.
var (
	_ sync.GitHubClient              = (*clientImpl)(nil)
	_ pullrequest.GitHubActions      = (*clientImpl)(nil)
	_ pullrequest.LifecycleFetcher   = (*clientImpl)(nil)
	_ timeline.GitHub                = (*clientImpl)(nil)
	_ coregithub.ClientAuthenticator = (*clientImpl)(nil)
	_ coregithub.TokenValidator      = (*TokenValidator)(nil)
	_ coregithub.DeviceFlowClient    = (*DeviceFlowClient)(nil)
	_ update.ReleaseSource           = (*ReleaseClient)(nil)
	_ diagnostics.RateLimitFetcher   = (*clientImpl)(nil)
	_ retry.StatusError              = (*APIError)(nil)
	_ retry.DelayHint                = (*APIError)(nil)
)
