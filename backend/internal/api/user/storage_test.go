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

package user

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/jobs"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

// fakeCleanup is an in-memory jobs.StorageCleanup.
type fakeCleanup struct {
	stats    jobs.StorageStats
	settings *models.RetentionSettings
	eligible int64
	cleaned  []int // retention days passed to RunManualCleanup
}

func (f *fakeCleanup) GetStorageStats(context.Context, string) (jobs.StorageStats, error) {
	return f.stats, nil
}

func (f *fakeCleanup) GetRetentionSettings(
	context.Context, string,
) (*models.RetentionSettings, error) {
	return f.settings, nil
}

func (f *fakeCleanup) UpdateRetentionSettings(
	_ context.Context, _ string, settings *models.RetentionSettings,
) error {
	f.settings = settings
	return nil
}

func (f *fakeCleanup) CountEligibleForCleanup(
	context.Context, string, int, bool, bool,
) (int64, error) {
	return f.eligible, nil
}

func (f *fakeCleanup) RunManualCleanup(
	_ context.Context, _ string, retentionDays int, _, _ bool,
) (*jobs.CleanupResult, error) {
	f.cleaned = append(f.cleaned, retentionDays)
	return &jobs.CleanupResult{NotificationsDeleted: 3, PullRequestsDeleted: 1}, nil
}

func storageRequest(method, url string, body any) *http.Request {
	req := createRequest(method, url, body)
	return req.WithContext(helpers.ContextWithUserID(req.Context(), "user-1"))
}

func TestStorageRoutes(t *testing.T) {
	cleanup := &fakeCleanup{
		stats:    jobs.StorageStats{TotalCount: 10, ArchivedCount: 4, StarredCount: 2},
		settings: &models.RetentionSettings{Enabled: true, RetentionDays: 30},
		eligible: 3,
	}
	handler, auth := setupTestHandler(gomock.NewController(t))
	auth.EXPECT().GetUser(gomock.Any()).
		Return(&models.User{GithubUserID: "user-1"}, nil).AnyTimes()
	handler = handler.WithStorageCleanup(cleanup)

	w := httptest.NewRecorder()
	handler.HandleGetStorageStats(w, storageRequest(http.MethodGet, "/user/storage-stats", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"totalCount":10,"archivedCount":4,"starredCount":2,"snoozedCount":0,
		"unreadCount":0,"taggedCount":0,"eligibleForCleanup":3}`, w.Body.String())

	w = httptest.NewRecorder()
	handler.HandleUpdateRetentionSettings(w, storageRequest(http.MethodPut,
		"/user/retention-settings", RetentionSettingsRequest{Enabled: true, RetentionDays: 90}))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 90, cleanup.settings.RetentionDays)

	w = httptest.NewRecorder()
	handler.HandleRunCleanup(w, storageRequest(http.MethodPost, "/user/cleanup",
		CleanupRequest{RetentionDays: 60}))
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"notificationsDeleted":3,"pullRequestsDeleted":1}`, w.Body.String())
	require.Equal(t, []int{60}, cleanup.cleaned)
}

func TestStorageRoutesWithoutCleanup(t *testing.T) {
	handler, _ := setupTestHandler(gomock.NewController(t))
	w := httptest.NewRecorder()
	handler.HandleGetStorageStats(w, storageRequest(http.MethodGet, "/user/storage-stats", nil))
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Contains(t, w.Body.String(), "Cleanup handler not configured")
}
