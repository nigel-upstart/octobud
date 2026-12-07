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

package pullrequest

import (
	"context"

	"github.com/octobud-hq/octobud/backend/internal/models"
)

// GitHubActions is the port for changing a pull request on GitHub. It is
// separate from the read-only GitHub client port so read-only clients stay
// valid; the GitHub adapter (internal/github) implements both.
//
// The adapter owns GitHub's merge policy: it respects merge queues, then merges
// or enables auto-merge. When GitHub declines a change for a reason callers can
// show, the error wraps models.ErrAutoMergeUnavailable,
// models.ErrMergeQueueUnavailable, or models.ErrDraftStateUnchanged.
type GitHubActions interface {
	// ApprovePullRequest submits an approving review.
	ApprovePullRequest(ctx context.Context, owner, repo string, number int) error
	// MergeOrEnableAutoMerge merges the pull request, queues it, or enables
	// auto-merge, whichever the repository's policy allows.
	MergeOrEnableAutoMerge(
		ctx context.Context,
		owner, repo string,
		number int,
	) (models.PullRequestMergeResult, error)
	// SetPullRequestDraft marks a draft ready for review (draft false) or
	// converts a ready pull request to a draft (draft true).
	SetPullRequestDraft(ctx context.Context, owner, repo string, number int, draft bool) error
}
