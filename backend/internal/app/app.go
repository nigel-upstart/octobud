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

// Package app builds the application services from the ports they need, for
// the composition root (cmd/octobud) and test harnesses. It picks no
// adapters: callers pass the store, the GitHub client and the change
// publisher, so every harness wires the services the same way and none can
// forget to publish changes.
package app

import (
	"time"

	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/api"
	"github.com/octobud-hq/octobud/backend/internal/api/diagnostics"
	"github.com/octobud-hq/octobud/backend/internal/core/auth"
	"github.com/octobud-hq/octobud/backend/internal/core/change"
	"github.com/octobud-hq/octobud/backend/internal/core/notification"
	"github.com/octobud-hq/octobud/backend/internal/core/pullrequest"
	"github.com/octobud-hq/octobud/backend/internal/core/repository"
	"github.com/octobud-hq/octobud/backend/internal/core/rules"
	"github.com/octobud-hq/octobud/backend/internal/core/syncstate"
	"github.com/octobud-hq/octobud/backend/internal/core/tag"
	"github.com/octobud-hq/octobud/backend/internal/core/timeline"
	"github.com/octobud-hq/octobud/backend/internal/core/update"
	"github.com/octobud-hq/octobud/backend/internal/core/view"
	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/jobs"
	"github.com/octobud-hq/octobud/backend/internal/sync"
)

// GitHub is everything the application services ask of GitHub. The GitHub
// adapter implements it. If it also implements pullrequest.GitHubActions,
// pull request actions are enabled.
type GitHub interface {
	sync.GitHubClient
	timeline.GitHub
	pullrequest.LifecycleFetcher
	diagnostics.RateLimitFetcher
}

// Core holds the application services, built once and shared by the HTTP
// API and the scheduler. Every service that changes data publishes to the
// same change.Publisher.
type Core struct {
	Auth          *auth.Service
	Notifications *notification.Service
	Repositories  *repository.Service
	PullRequests  *pullrequest.Service
	Tags          *tag.Service
	Views         *view.Service
	Rules         *rules.Service
	SyncState     *syncstate.Service
	Timeline      *timeline.Service
	PRLifecycle   *pullrequest.LifecycleService
	PRActions     *pullrequest.ActionService
	// Sync is nil without a GitHub client.
	Sync *sync.Service

	store   db.Store
	github  GitHub
	logger  *zap.Logger
	changes change.Publisher
}

// NewCore builds the application services on the store and GitHub client
// (which may be nil, leaving GitHub-backed features unavailable). changes is
// required: pass change.Discard to publish nothing. NewCore panics if it is
// nil, so a harness can't silently drop change events.
func NewCore(store db.Store, github GitHub, logger *zap.Logger, changes change.Publisher) *Core {
	if changes == nil {
		panic("app.NewCore: nil change.Publisher; pass change.Discard to publish nothing")
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	c := &Core{
		Auth:          auth.NewService(store).WithChanges(changes),
		Notifications: notification.NewService(store).WithChanges(changes),
		Repositories:  repository.NewService(store),
		PullRequests:  pullrequest.NewService(store),
		Tags:          tag.NewService(store).WithChanges(changes),
		Views:         view.NewService(store).WithChanges(changes),
		Rules:         rules.NewService(store).WithChanges(changes),
		SyncState:     syncstate.NewSyncStateService(store),
		Timeline:      timeline.NewService(logger, store, github),
		PRLifecycle: pullrequest.NewLifecycleService(store, github, logger).
			WithChanges(changes),
		store:   store,
		github:  github,
		logger:  logger,
		changes: changes,
	}
	// The GitHub adapter changes pull requests through a separate port, so
	// read-only clients stay valid.
	prActions, _ := github.(pullrequest.GitHubActions)
	c.PRActions = pullrequest.NewActionService(store, prActions, logger).WithChanges(changes)
	if github != nil {
		c.Sync = sync.NewService(
			logger, time.Now, github,
			c.SyncState, c.Repositories, c.PullRequests, c.Notifications,
			store, // userStore for sync settings
		).WithChanges(changes)
	}
	return c
}

// API returns the services the HTTP API serves. The caller adds the ones
// built from other adapters or from the scheduler: Scheduler,
// StorageCleanup, Updates and OSActions.
func (c *Core) API() api.Services {
	s := api.Services{
		Auth:          c.Auth,
		Notifications: c.Notifications,
		Repositories:  c.Repositories,
		Tags:          c.Tags,
		Views:         c.Views,
		Rules:         c.Rules,
		SyncState:     c.SyncState,
		Timeline:      c.Timeline,
		PRLifecycle:   c.PRLifecycle,
		PRActions:     c.PRActions,
	}
	// Leave unavailable services nil rather than typed nil pointers.
	if c.Sync != nil {
		s.Sync = c.Sync
	}
	if c.github != nil {
		s.RateLimits = c.github
	}
	return s
}

// SchedulerConfig is what the scheduler needs beyond the core services.
type SchedulerConfig struct {
	// JobQueue persists notification and rule jobs. Required.
	JobQueue jobs.JobQueue
	// SyncInterval defaults to the scheduler's default when zero.
	SyncInterval time.Duration
	// UpdateService, if set, enables periodic update checks.
	UpdateService *update.Service
}

// NewScheduler returns a scheduler (not started) that runs jobs on the core
// services and publishes their changes to the core's publisher.
func (c *Core) NewScheduler(cfg SchedulerConfig) *jobs.QueueScheduler {
	schedulerCfg := jobs.QueueSchedulerConfig{
		Logger:        c.logger,
		JobQueue:      cfg.JobQueue,
		Store:         c.store,
		SyncInterval:  cfg.SyncInterval,
		AuthService:   c.Auth,
		UpdateService: cfg.UpdateService,
		Changes:       c.changes,
	}
	if c.Sync != nil {
		schedulerCfg.SyncService = c.Sync
	}
	return jobs.NewQueueScheduler(schedulerCfg)
}
