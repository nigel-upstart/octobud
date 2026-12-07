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

package types

type PullRequestRef struct {
	Owner  string
	Repo   string
	Number int
}

// CheckSummary counts observed contexts on the latest commit. Total is the sum
// of the four categories. Partial means GitHub omitted or paginated contexts.
type CheckSummary struct {
	Passed  int  `json:"passed"`
	Running int  `json:"running"`
	Failed  int  `json:"failed"`
	Waiting int  `json:"waiting"`
	Total   int  `json:"total"`
	Partial bool `json:"partial,omitempty"`
}

// CommentSummary counts PR conversation comments and unresolved code-review
// threads. Partial only applies to the bounded review-thread enumeration.
type CommentSummary struct {
	Total      int  `json:"total"`
	Unresolved int  `json:"unresolved"`
	Partial    bool `json:"partial,omitempty"`
}

// PullRequestLifecycle contains GitHub's PR state, not the local notification state.
type PullRequestLifecycle struct {
	State  string `json:"state"`
	Merged bool   `json:"merged"`
	Draft  bool   `json:"draft"`
	// ChecksState is GitHub's aggregate check state for the latest commit.
	// Empty means unknown or unavailable, never success.
	ChecksState string          `json:"checksState,omitempty"`
	Checks      *CheckSummary   `json:"checks,omitempty"`
	Comments    *CommentSummary `json:"comments,omitempty"`
	// HasMergeConflicts is set only when GitHub confirms conflicts on an open PR.
	HasMergeConflicts bool `json:"hasMergeConflicts,omitempty"`
}
