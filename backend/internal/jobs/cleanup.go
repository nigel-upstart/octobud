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

package jobs

import (
	"context"

	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/jobs/handlers"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

// StorageStats counts a user's stored notifications.
type StorageStats = db.StorageStats

// CleanupResult reports what a cleanup deleted.
type CleanupResult = handlers.CleanupResult

// StorageCleanup is the retention use case behind the storage routes:
// storage statistics, retention settings and manual cleanup of old archived
// notifications. CleanupNotificationsHandler implements it; the scheduler
// runs the same handler periodically and exposes it with StorageCleanup.
type StorageCleanup interface {
	GetStorageStats(ctx context.Context, userID string) (StorageStats, error)
	GetRetentionSettings(ctx context.Context, userID string) (*models.RetentionSettings, error)
	UpdateRetentionSettings(
		ctx context.Context,
		userID string,
		settings *models.RetentionSettings,
	) error
	CountEligibleForCleanup(
		ctx context.Context,
		userID string,
		retentionDays int,
		protectStarred, protectTagged bool,
	) (int64, error)
	RunManualCleanup(
		ctx context.Context,
		userID string,
		retentionDays int,
		protectStarred, protectTagged bool,
	) (*CleanupResult, error)
}

var _ StorageCleanup = (*CleanupNotificationsHandler)(nil)
