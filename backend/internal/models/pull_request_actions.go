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

package models

import (
	"errors"
)

// MaxPullRequestLifecycleBatch bounds the pull requests refreshed per GitHub
// lifecycle request.
const MaxPullRequestLifecycleBatch = 30

// Errors for pull request changes GitHub declined. Callers branch on them with
// errors.Is; the GitHub adapter wraps them with the reason.
var (
	// ErrAutoMergeUnavailable indicates that a PR could not be merged
	// immediately and GitHub cannot enable auto-merge for it.
	ErrAutoMergeUnavailable = errors.New("github: auto-merge unavailable")

	// ErrMergeQueueUnavailable reports a queue rejection without bypassing its
	// policy.
	ErrMergeQueueUnavailable = errors.New("github: merge queue unavailable")

	// ErrDraftStateUnchanged reports a :ready or :draft request that doesn't
	// apply to the pull request's current state (already ready, already a
	// draft, or not open). Nothing is changed on GitHub.
	ErrDraftStateUnchanged = errors.New("github: pull request draft state unchanged")
)

// PullRequestMergeResult describes the change a merge request made.
type PullRequestMergeResult struct {
	Merged           bool
	AutoMergeEnabled bool
	Queued           bool
	AlreadyQueued    bool
}

// Result is the API/TUI outcome, not a promise that an asynchronous merge finished.
func (r PullRequestMergeResult) Result() string {
	switch {
	case r.AlreadyQueued:
		return "already_queued"
	case r.Queued:
		return "queued"
	case r.Merged:
		return "merged"
	case r.AutoMergeEnabled:
		return "auto_merge_enabled"
	default:
		return "merge_requested"
	}
}
