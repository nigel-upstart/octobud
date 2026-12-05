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

package handlers

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/core/change/changetest"
	"github.com/octobud-hq/octobud/backend/internal/db"
	dbmocks "github.com/octobud-hq/octobud/backend/internal/db/mocks"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/models"
	syncmocks "github.com/octobud-hq/octobud/backend/internal/sync/mocks"
)

// Jobs publish a change exactly when they changed data.

func TestApplyRulePublishesWhenItChangedNotifications(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := dbmocks.NewMockStore(ctrl)
	changes := &changetest.Recorder{}
	handler := NewApplyRuleHandler(store, zap.NewNop()).WithChanges(changes)
	rule := db.Rule{
		ID:      "r",
		Enabled: true,
		Query:   db.NullString{String: "is:unread", Valid: true},
		Actions: json.RawMessage(`{"markRead": true}`),
	}

	store.EXPECT().GetRule(gomock.Any(), "user", "r").Return(rule, nil)
	store.EXPECT().ListNotificationsFromQuery(gomock.Any(), "user", gomock.Any()).
		Return(db.ListNotificationsFromQueryResult{
			Notifications: []db.Notification{{ID: 1, GithubID: "a"}, {ID: 2, GithubID: "b"}},
			Total:         2,
		}, nil)
	store.EXPECT().MarkNotificationRead(gomock.Any(), "user", gomock.Any()).
		Return(db.Notification{}, nil).Times(2)
	require.NoError(t, handler.Handle(t.Context(), "user", "r"))
	require.Equal(t, 1, changes.Take(), "a rule run publishes once")

	store.EXPECT().GetRule(gomock.Any(), "user", "r").Return(rule, nil)
	store.EXPECT().ListNotificationsFromQuery(gomock.Any(), "user", gomock.Any()).
		Return(db.ListNotificationsFromQueryResult{}, nil)
	require.NoError(t, handler.Handle(t.Context(), "user", "r"))
	require.Zero(t, changes.Take(), "a rule that matches nothing changes nothing")

	rule.Enabled = false
	store.EXPECT().GetRule(gomock.Any(), "user", "r").Return(rule, nil)
	require.NoError(t, handler.Handle(t.Context(), "user", "r"))
	require.Zero(t, changes.Take(), "a disabled rule changes nothing")
}

func TestApplyRulesToNotificationPublishesWhenARuleMatched(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := dbmocks.NewMockStore(ctrl)
	changes := &changetest.Recorder{}
	handler := NewApplyRulesToNotificationHandler(store, zap.NewNop()).WithChanges(changes)
	payload, err := json.Marshal(ApplyRulesToNotificationJobPayload{UserID: "user", GithubID: "a"})
	require.NoError(t, err)
	notification := db.Notification{ID: 1, GithubID: "a"}
	rule := db.Rule{
		ID:      "r",
		Enabled: true,
		Query:   db.NullString{String: "is:unread", Valid: true},
		Actions: json.RawMessage(`{"star": true}`),
	}
	expectRules := func(rules []db.Rule, matches int64) {
		store.EXPECT().GetNotificationByGithubID(gomock.Any(), "user", "a").Return(notification, nil)
		store.EXPECT().GetNotificationByID(gomock.Any(), "user", int64(1)).Return(notification, nil)
		store.EXPECT().ListEnabledRulesOrdered(gomock.Any(), "user").Return(rules, nil)
		if len(rules) > 0 {
			store.EXPECT().ListNotificationsFromQuery(gomock.Any(), "user", gomock.Any()).
				Return(db.ListNotificationsFromQueryResult{Total: matches}, nil)
		}
	}

	expectRules([]db.Rule{rule}, 1)
	store.EXPECT().StarNotification(gomock.Any(), "user", "a").Return(db.Notification{}, nil)
	require.NoError(t, handler.Handle(t.Context(), "user", payload))
	require.Equal(t, 1, changes.Take(), "an applied rule is published")

	expectRules([]db.Rule{rule}, 0)
	require.NoError(t, handler.Handle(t.Context(), "user", payload))
	require.Zero(t, changes.Take(), "no matching rule, nothing published")

	expectRules(nil, 0)
	require.NoError(t, handler.Handle(t.Context(), "user", payload))
	require.Zero(t, changes.Take(), "no rules, nothing published")
}

func TestCleanupPublishesWhenItDeleted(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := dbmocks.NewMockStore(ctrl)
	changes := &changetest.Recorder{}
	handler := NewCleanupNotificationsHandler(store, zap.NewNop()).WithChanges(changes)
	settings, err := json.Marshal(models.RetentionSettings{Enabled: true, RetentionDays: 30})
	require.NoError(t, err)
	scheduled := func(deleted int64) {
		store.EXPECT().GetUser(gomock.Any()).Return(db.User{
			RetentionSettings: db.NullRawMessage{RawMessage: settings, Valid: true},
		}, nil)
		store.EXPECT().DeleteOldArchivedNotifications(gomock.Any(), "user", gomock.Any()).
			Return(deleted, nil)
		store.EXPECT().DeleteOrphanedPullRequests(gomock.Any(), "user").Return(int64(0), nil)
		store.EXPECT().UpdateUserRetentionSettings(gomock.Any(), gomock.Any()).Return(db.User{}, nil)
	}

	scheduled(3)
	_, err = handler.Handle(t.Context(), "user")
	require.NoError(t, err)
	require.Equal(t, 1, changes.Take(), "deleted notifications are published")

	scheduled(0)
	_, err = handler.Handle(t.Context(), "user")
	require.NoError(t, err)
	require.Zero(t, changes.Take(), "nothing deleted, nothing published")

	store.EXPECT().GetUser(gomock.Any()).Return(db.User{}, nil)
	_, err = handler.Handle(t.Context(), "user")
	require.NoError(t, err)
	require.Zero(t, changes.Take(), "disabled cleanup publishes nothing")

	// A failure after some batches were deleted still publishes them.
	store.EXPECT().DeleteOldArchivedNotifications(gomock.Any(), "user", gomock.Any()).
		Return(int64(CleanupBatchSize), nil)
	store.EXPECT().DeleteOldArchivedNotifications(gomock.Any(), "user", gomock.Any()).
		Return(int64(0), errors.New("disk full"))
	_, err = handler.RunManualCleanup(t.Context(), "user", 30, false, false)
	require.Error(t, err)
	require.Equal(t, 1, changes.Take(), "partially deleted notifications are published")

	store.EXPECT().DeleteOldArchivedNotifications(gomock.Any(), "user", gomock.Any()).
		Return(int64(0), nil)
	store.EXPECT().DeleteOrphanedPullRequests(gomock.Any(), "user").Return(int64(0), nil)
	_, err = handler.RunManualCleanup(t.Context(), "user", 30, false, false)
	require.NoError(t, err)
	require.Zero(t, changes.Take(), "a manual cleanup that deleted nothing publishes nothing")
}

func TestSyncOlderPublishesTheMovedSyncState(t *testing.T) {
	ctrl := gomock.NewController(t)
	syncService := syncmocks.NewMockSyncOperations(ctrl)
	changes := &changetest.Recorder{}
	handler := NewSyncOlderHandler(syncService, &mockEnqueuer{}, zap.NewNop()).WithChanges(changes)
	until := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	args := SyncOlderArgs{UserID: "user", Days: 7, UntilTime: until}
	syncService.EXPECT().ThreadNeedsProcessing(gomock.Any(), "user", gomock.Any(), gomock.Any()).
		Return(true).AnyTimes()

	syncService.EXPECT().FetchOlderNotificationsToSync(gomock.Any(), gomock.Any(), until, nil, false).
		Return([]types.NotificationThread{{ID: "a", UpdatedAt: until.AddDate(0, 0, -1)}}, nil)
	syncService.EXPECT().UpdateSyncStateAfterProcessingWithInitialSync(
		gomock.Any(), "user", time.Time{}, gomock.Any(), gomock.Any()).Return(nil)
	require.NoError(t, handler.Handle(t.Context(), args))
	require.Equal(t, 1, changes.Take(), "the older sync window is published")

	syncService.EXPECT().FetchOlderNotificationsToSync(gomock.Any(), gomock.Any(), until, nil, false).
		Return(nil, nil)
	require.NoError(t, handler.Handle(t.Context(), args))
	require.Zero(t, changes.Take(), "nothing older, nothing published")
}
