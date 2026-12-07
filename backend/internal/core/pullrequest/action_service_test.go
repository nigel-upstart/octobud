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
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/core/change/changetest"
	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

// fakeActions records the pull request each action targets.
type fakeActions struct {
	target      string
	draft       *bool
	mergeResult models.PullRequestMergeResult
	err         error
}

func (a *fakeActions) record(owner, repo string, number int) {
	a.target = fmt.Sprintf("%s/%s#%d", owner, repo, number)
}

func (a *fakeActions) ApprovePullRequest(_ context.Context, owner, repo string, number int) error {
	a.record(owner, repo, number)
	return a.err
}

func (a *fakeActions) MergeOrEnableAutoMerge(
	_ context.Context,
	owner, repo string,
	number int,
) (models.PullRequestMergeResult, error) {
	a.record(owner, repo, number)
	return a.mergeResult, a.err
}

func (a *fakeActions) SetPullRequestDraft(
	_ context.Context,
	owner, repo string,
	number int,
	draft bool,
) error {
	a.record(owner, repo, number)
	a.draft = &draft
	return a.err
}

func actionNotification(draft bool) db.Notification {
	n := pullRequestNotification("id", "12")
	n.SubjectURL.String = "https://api.github.com/repos/Octobud/Octobud/pulls/12"
	n.SubjectDraft = db.NullBool{Bool: draft, Valid: true}
	return n
}

func TestActionsReportResultsAndRecordConfirmedChanges(t *testing.T) {
	for _, tt := range []struct {
		name   string
		merge  models.PullRequestMergeResult
		run    func(*ActionService) (string, error)
		result string
		// saved is the stored state afterwards, or "" when nothing is saved.
		saved string
	}{
		{
			name: "approve", result: "approved",
			run: func(s *ActionService) (string, error) {
				return s.Approve(context.Background(), "user", "id")
			},
		},
		{
			name: "auto-merge", merge: models.PullRequestMergeResult{AutoMergeEnabled: true},
			result: "auto_merge_enabled",
			run: func(s *ActionService) (string, error) {
				return s.Merge(context.Background(), "user", "id")
			},
		},
		{
			name: "queued", merge: models.PullRequestMergeResult{Queued: true}, result: "queued",
			run: func(s *ActionService) (string, error) {
				return s.Merge(context.Background(), "user", "id")
			},
		},
		{
			name: "already queued", merge: models.PullRequestMergeResult{AlreadyQueued: true},
			result: "already_queued",
			run: func(s *ActionService) (string, error) {
				return s.Merge(context.Background(), "user", "id")
			},
		},
		// Only a synchronous merge is recorded; queued/auto-merge finish later.
		{
			name: "merged", merge: models.PullRequestMergeResult{Merged: true}, result: "merged",
			saved: "closed merged=true draft=true",
			run: func(s *ActionService) (string, error) {
				return s.Merge(context.Background(), "user", "id")
			},
		},
		// The new draft flag is saved right away for draft: filters.
		{
			name: "ready", result: "ready_for_review", saved: "open merged=false draft=false",
			run: func(s *ActionService) (string, error) {
				return s.SetDraft(context.Background(), "user", "id", false)
			},
		},
		{
			name: "draft", result: "converted_to_draft", saved: "open merged=false draft=true",
			run: func(s *ActionService) (string, error) {
				return s.SetDraft(context.Background(), "user", "id", true)
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := newFakeStore(actionNotification(tt.name != "ready" && tt.name != "draft"))
			actions := &fakeActions{mergeResult: tt.merge}
			changes := &changetest.Recorder{}
			result, err := tt.run(NewActionService(store, actions, nil).WithChanges(changes))
			require.NoError(t, err)
			require.Equal(t, tt.result, result)
			require.Equal(t, "octobud/octobud#12", actions.target)
			if tt.saved == "" {
				require.Empty(t, store.updated())
				require.Zero(t, changes.Count(), "nothing saved, nothing published")
				return
			}
			require.Equal(t, []string{"id"}, store.updated())
			require.Equal(t, 1, changes.Count(), "the saved outcome is published")
			n := store.notifications["id"]
			require.Equal(t, tt.saved, fmt.Sprintf("%s merged=%t draft=%t",
				n.SubjectState.String, n.SubjectMerged.Bool, n.SubjectDraft.Bool))
		})
	}
}

func TestActionsSetDraftDirection(t *testing.T) {
	for _, draft := range []bool{false, true} {
		actions := &fakeActions{}
		_, err := NewActionService(newFakeStore(actionNotification(!draft)), actions, nil).
			SetDraft(t.Context(), "user", "id", draft)
		require.NoError(t, err)
		require.Equal(t, draft, *actions.draft)
	}
}

func TestActionErrors(t *testing.T) {
	issue := actionNotification(false)
	issue.GithubID, issue.SubjectType = "issue", "Issue"
	store := newFakeStore(actionNotification(false), issue)

	_, err := NewActionService(store, nil, nil).Approve(t.Context(), "user", "id")
	require.ErrorIs(t, err, ErrActionsUnavailable)

	s := NewActionService(store, &fakeActions{}, nil)
	_, err = s.Approve(t.Context(), "user", "missing")
	require.ErrorIs(t, err, models.ErrNotFound)
	_, err = s.Approve(t.Context(), "someone-else", "id")
	require.ErrorIs(t, err, models.ErrNotFound, "notifications are scoped to the user")
	_, err = s.Approve(t.Context(), "user", "issue")
	require.ErrorIs(t, err, ErrNotPullRequest)

	declined := fmt.Errorf("%w: pull request is already ready for review",
		models.ErrDraftStateUnchanged)
	s = NewActionService(store, &fakeActions{err: declined}, nil)
	_, err = s.SetDraft(t.Context(), "user", "id", false)
	require.ErrorIs(t, err, models.ErrDraftStateUnchanged)
	require.ErrorIs(t, err, ErrGitHubActionFailed)
	require.Equal(t, declined.Error(), err.Error(), "GitHub's reason is kept")
	require.Empty(t, store.updated(), "nothing is recorded when GitHub fails")

	_, err = NewActionService(store, &fakeActions{err: errors.New("502")}, nil).
		Merge(t.Context(), "user", "id")
	require.ErrorIs(t, err, ErrGitHubActionFailed)
	require.NotErrorIs(t, err, models.ErrMergeQueueUnavailable)
}

func TestActionsSucceedWhenRecordingFails(t *testing.T) {
	store := newFakeStore(actionNotification(false))
	store.updateErr = errors.New("disk full")
	changes := &changetest.Recorder{}
	result, err := NewActionService(store, &fakeActions{
		mergeResult: models.PullRequestMergeResult{Merged: true},
	}, nil).WithChanges(changes).Merge(t.Context(), "user", "id")
	require.NoError(t, err, "GitHub merged it; sync records it later")
	require.Equal(t, "merged", result)
	require.Zero(t, changes.Count(), "nothing was saved")
}
