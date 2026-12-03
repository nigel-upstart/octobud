//go:build test && integration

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

package integration

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/integration/client"
	"github.com/octobud-hq/octobud/backend/integration/fixtures"
	"github.com/octobud-hq/octobud/backend/integration/testserver"
	"github.com/octobud-hq/octobud/backend/internal/db"
)

func TestPullRequestLifecycleRefreshUpdatesFiltersWithoutChangingNotificationState(t *testing.T) {
	RunWithBackends(t, func(t *testing.T, ts *testserver.TestServer, c *client.Client) {
		ctx := context.Background()
		repo := fixtures.NewRepository().Build(t, ctx, ts.Store, ts.UserID)
		n := fixtures.NewNotification(repo.ID).WithArchived(true).WithIsRead(true).
			Build(t, ctx, ts.Store, ts.UserID)
		fetchedAt := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
		err := ts.Store.UpdateNotificationSubject(ctx, ts.UserID, db.UpdateNotificationSubjectParams{
			GithubID: n.GithubID, SubjectTitle: n.SubjectTitle,
			SubjectFetchedAt: sql.NullTime{Time: fetchedAt, Valid: true},
			SubjectState:     sql.NullString{String: "open", Valid: true},
			SubjectMerged:    sql.NullBool{Valid: true},
			SubjectDraft:     sql.NullBool{Valid: true},
			SubjectRaw:       db.NullRawMessage{RawMessage: []byte(`{"state":"open","merged":false,"draft":false,"body":"keep me"}`), Valid: true},
		})
		require.NoError(t, err)
		old, err := ts.Store.GetNotificationByGithubID(ctx, ts.UserID, n.GithubID)
		require.NoError(t, err)
		require.Len(t, c.ListNotifications(t, "in:anywhere state:open", 1, 30).Notifications, 1)

		written, err := ts.Store.UpdatePullRequestLifecycle(ctx, &old, "closed", true, false)
		require.NoError(t, err)
		require.True(t, written)
		require.Empty(t, c.ListNotifications(t, "in:anywhere state:open", 1, 30).Notifications)
		require.Len(t, c.ListNotifications(t, "in:anywhere merged:true", 1, 30).Notifications, 1)
		fresh, err := ts.Store.GetNotificationByGithubID(ctx, ts.UserID, n.GithubID)
		require.NoError(t, err)
		require.True(t, fresh.Archived)
		require.True(t, fresh.IsRead)
		require.Equal(t, old.GithubUpdatedAt, fresh.GithubUpdatedAt)
		require.Equal(t, old.EffectiveSortDate, fresh.EffectiveSortDate)
		require.Equal(t, old.SubjectFetchedAt, fresh.SubjectFetchedAt)
		require.JSONEq(t, `{"state":"closed","merged":true,"draft":false,"body":"keep me"}`, string(fresh.SubjectRaw.RawMessage))

		// The first snapshot cannot overwrite a later state.
		written, err = ts.Store.UpdatePullRequestLifecycle(ctx, &old, "open", false, false)
		require.NoError(t, err)
		require.False(t, written)
	})
}
