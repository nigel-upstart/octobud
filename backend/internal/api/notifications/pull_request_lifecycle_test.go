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

package notifications

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/octobud-hq/octobud/backend/internal/changes"
	"github.com/octobud-hq/octobud/backend/internal/db"
	dbmocks "github.com/octobud-hq/octobud/backend/internal/db/mocks"
	ghmocks "github.com/octobud-hq/octobud/backend/internal/github/mocks"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

func TestCheckRollupCachedWithoutLifecycleWrite(t *testing.T) {
	ctrl := gomock.NewController(t)
	h, notifications, _, _ := setupTestHandler(ctrl)
	client := ghmocks.NewMockClient(ctrl)
	// No database write is expected when only the ephemeral check state changes.
	h.githubClient, h.store = client, dbmocks.NewMockStore(ctrl)
	previous := db.Notification{
		GithubID:    "11",
		UserID:      "user",
		SubjectType: "PullRequest",
		SubjectURL: db.NullString{
			String: "https://api.github.com/repos/owner/name/pulls/42",
			Valid:  true,
		},
		SubjectState:  db.NullString{String: "open", Valid: true},
		SubjectMerged: db.NullBool{Valid: true},
		SubjectDraft:  db.NullBool{Valid: true},
	}
	ref := types.PullRequestRef{Owner: "owner", Repo: "name", Number: 42}
	failed := types.PullRequestLifecycle{State: "open", ChecksState: "FAILURE",
		Checks: &types.CheckSummary{Passed: 2, Failed: 1, Total: 3}}
	notifications.EXPECT().GetByGithubID(gomock.Any(), "user", "11").Return(previous, nil).Times(3)
	client.EXPECT().FetchPullRequestLifecycles(gomock.Any(), []types.PullRequestRef{ref}).
		Return(map[types.PullRequestRef]types.PullRequestLifecycle{ref: failed}, nil)
	require.Equal(
		t,
		failed,
		h.refreshPullRequestLifecycles(t.Context(), "user", []string{"11"}).Statuses["11"],
	)
	require.Equal(
		t,
		failed,
		h.refreshPullRequestLifecycles(t.Context(), "user", []string{"11"}).Statuses["11"],
	)
	h.prLifecycle.checkedUntil[lifecycleKey{userID: "user", githubID: "11"}] = time.Now().
		Add(-time.Second)
	h.prLifecycle.nextRequest = time.Time{}
	client.EXPECT().FetchPullRequestLifecycles(gomock.Any(), []types.PullRequestRef{ref}).
		Return(nil, nil)
	result := h.refreshPullRequestLifecycles(t.Context(), "user", []string{"11"})
	require.Empty(t, result.Statuses["11"].ChecksState, "expired check failures must not stick")
	require.Nil(t, result.Statuses["11"].Checks, "expired counts must not stick")
}

func TestRefreshPullRequestLifecyclesPersistsMergedAndSkipsFresh(t *testing.T) {
	ctrl := gomock.NewController(t)
	h, notifications, _, _ := setupTestHandler(ctrl)
	client := ghmocks.NewMockClient(ctrl)
	store := dbmocks.NewMockStore(ctrl)
	h.githubClient, h.store = client, store
	notifier := changes.New(time.Millisecond)
	signals, cancel := notifier.Subscribe()
	defer cancel()
	h.WithChanges(notifier)
	signaled := func() bool {
		select {
		case <-signals:
			return true
		case <-time.After(50 * time.Millisecond):
			return false
		}
	}
	ctx := context.Background()

	previous := db.Notification{
		GithubID:    "11",
		UserID:      "user",
		SubjectType: "PullRequest",
		SubjectURL: db.NullString{
			String: "https://api.github.com/repos/owner/name/pulls/42",
			Valid:  true,
		},
		SubjectState:  db.NullString{String: "open", Valid: true},
		SubjectMerged: db.NullBool{Valid: true},
		SubjectDraft:  db.NullBool{Valid: true},
	}
	ref := types.PullRequestRef{Owner: "owner", Repo: "name", Number: 42}
	merged := types.PullRequestLifecycle{State: "closed", Merged: true}

	notifications.EXPECT().GetByGithubID(ctx, "user", "11").Return(previous, nil)
	notifications.EXPECT().
		GetByGithubID(ctx, "user", "not-owned").
		Return(db.Notification{}, models.ErrNotFound)
	client.EXPECT().FetchPullRequestLifecycles(gomock.Any(), []types.PullRequestRef{ref}).
		Return(map[types.PullRequestRef]types.PullRequestLifecycle{ref: merged}, nil)
	store.EXPECT().
		UpdatePullRequestLifecycle(ctx, &previous, "closed", true, false).
		Return(true, nil)
	result := h.refreshPullRequestLifecycles(ctx, "user", []string{"11", "11", "not-owned"})
	require.Equal(t, map[string]types.PullRequestLifecycle{"11": merged}, result.Statuses)
	require.True(t, signaled(), "a persisted change tells clients to reconcile")

	current := previous
	current.SubjectState.String = "closed"
	current.SubjectMerged.Bool = true
	notifications.EXPECT().GetByGithubID(ctx, "user", "11").Return(current, nil)
	require.Equal(
		t,
		merged,
		h.refreshPullRequestLifecycles(ctx, "user", []string{"11"}).Statuses["11"],
	)
	require.False(
		t,
		signaled(),
		"a cached status changes nothing, so clients don't reload in a loop",
	)

	// Expiring the status TTL permits an independent recheck, even with no new notification.
	h.prLifecycle.checkedUntil[lifecycleKey{userID: "user", githubID: "11"}] = time.Now().
		Add(-time.Second)
	h.prLifecycle.nextRequest = time.Time{}
	notifications.EXPECT().GetByGithubID(ctx, "user", "11").Return(current, nil)
	client.EXPECT().
		FetchPullRequestLifecycles(gomock.Any(), []types.PullRequestRef{ref}).
		Return(nil, nil)
	// Missing partial result must not erase the last known state.
	require.Equal(
		t,
		merged,
		h.refreshPullRequestLifecycles(ctx, "user", []string{"11"}).Statuses["11"],
	)
	require.False(t, signaled(), "an unchanged recheck doesn't signal")
}
