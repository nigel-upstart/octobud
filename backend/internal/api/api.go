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

// Package api provides the API handling logic for the service.
package api //nolint:revive // This is a package.

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/api/diagnostics"
	"github.com/octobud-hq/octobud/backend/internal/api/navigation"
	"github.com/octobud-hq/octobud/backend/internal/api/notifications"
	"github.com/octobud-hq/octobud/backend/internal/api/oauth"
	"github.com/octobud-hq/octobud/backend/internal/api/repositories"
	"github.com/octobud-hq/octobud/backend/internal/api/rules"
	"github.com/octobud-hq/octobud/backend/internal/api/tags"
	apiuser "github.com/octobud-hq/octobud/backend/internal/api/user"
	"github.com/octobud-hq/octobud/backend/internal/api/views"
	"github.com/octobud-hq/octobud/backend/internal/changes"
	config "github.com/octobud-hq/octobud/backend/internal/config"
	authsvc "github.com/octobud-hq/octobud/backend/internal/core/auth"
	coregithub "github.com/octobud-hq/octobud/backend/internal/core/github"
	"github.com/octobud-hq/octobud/backend/internal/core/notification"
	"github.com/octobud-hq/octobud/backend/internal/core/pullrequest"
	"github.com/octobud-hq/octobud/backend/internal/core/repository"
	rulescore "github.com/octobud-hq/octobud/backend/internal/core/rules"
	"github.com/octobud-hq/octobud/backend/internal/core/syncstate"
	"github.com/octobud-hq/octobud/backend/internal/core/tag"
	timelinesvc "github.com/octobud-hq/octobud/backend/internal/core/timeline"
	"github.com/octobud-hq/octobud/backend/internal/core/update"
	"github.com/octobud-hq/octobud/backend/internal/core/view"
	"github.com/octobud-hq/octobud/backend/internal/jobs"
	"github.com/octobud-hq/octobud/backend/internal/osactions"
	"github.com/octobud-hq/octobud/backend/internal/sync"
)

// Services are the application services behind the HTTP API. The
// composition root (cmd/octobud, or a test harness) builds them from the
// adapters; this package only routes requests to them. Routes whose service
// is nil stay registered and answer with an error.
type Services struct {
	Auth          authsvc.AuthService
	Notifications notification.NotificationService
	Repositories  repository.RepositoryService
	Tags          tag.TagService
	Views         view.ViewService
	Rules         rulescore.RuleService
	SyncState     syncstate.SyncStateService
	Timeline      timelinesvc.TimelineService
	PRLifecycle   pullrequest.LifecycleRefresher
	PRActions     pullrequest.ActionRunner

	// Sync refreshes a notification's subject from GitHub
	// (POST /api/notifications/{githubID}/refresh-subject).
	Sync sync.SyncOperations
	// Scheduler queues background jobs (syncs, rule runs).
	Scheduler jobs.Scheduler
	// StorageCleanup serves storage stats, retention settings and cleanup.
	StorageCleanup jobs.StorageCleanup
	// Updates checks for new releases (GET /api/user/update-check).
	Updates *update.Service
	// OSActions restarts the app and activates browser tabs.
	OSActions osactions.Service
	// RateLimits reports GitHub rate limits on the diagnostics page.
	RateLimits diagnostics.RateLimitFetcher
}

// Handler wires HTTP routes to the application services.
type Handler struct {
	logger         *zap.Logger
	services       Services
	notificationsH *notifications.Handler
	tagsH          *tags.Handler
	viewsH         *views.Handler
	rulesH         *rules.Handler
	repositoriesH  *repositories.Handler
	userH          *apiuser.Handler
	oauthH         *oauth.Handler
	diagnosticsH   *diagnostics.Handler

	tokenManager          apiuser.TokenManagerInterface
	oauthClient           *coregithub.OAuthClient
	navigationBroadcaster *navigation.Broadcaster
	changes               *changes.Notifier

	diagnosticsConfig *diagnostics.Config
}

// HandlerOption configures a Handler
type HandlerOption func(*Handler)

// WithTokenManager configures the handler with a GitHub token manager.
// This enables GitHub token management endpoints.
func WithTokenManager(tokenManager apiuser.TokenManagerInterface) HandlerOption {
	return func(h *Handler) {
		h.tokenManager = tokenManager
	}
}

// WithOAuthClient configures the GitHub OAuth Device Flow client. Together
// with WithTokenManager, this enables the OAuth endpoints.
func WithOAuthClient(oauthClient *coregithub.OAuthClient) HandlerOption {
	return func(h *Handler) {
		h.oauthClient = oauthClient
	}
}

// WithNavigationBroadcaster configures the handler with a navigation event broadcaster.
// This enables navigation event broadcasting for tray menu actions.
func WithNavigationBroadcaster(broadcaster *navigation.Broadcaster) HandlerOption {
	return func(h *Handler) {
		h.navigationBroadcaster = broadcaster
	}
}

// WithDiagnostics enables the /api/diagnostics/* routes. The token manager and
// rate-limit source come from the existing handler wiring; the caller only needs
// to supply version/data/log paths plus the app version.
func WithDiagnostics(version, dataDir, logDir, logFileName string) HandlerOption {
	return func(h *Handler) {
		h.diagnosticsConfig = &diagnostics.Config{
			Version:     version,
			DataDir:     dataDir,
			LogDir:      logDir,
			LogFileName: logFileName,
		}
	}
}

// WithChangeNotifier signals connected clients after successful writes and
// serves the change stream at /api/events.
func WithChangeNotifier(notifier *changes.Notifier) HandlerOption {
	return func(h *Handler) {
		h.changes = notifier
	}
}

// NewHandler returns an API handler that serves the given services.
func NewHandler(services Services, opts ...HandlerOption) *Handler {
	// Initialize zap logger with human-readable console format
	logger := config.NewConsoleLogger()

	h := &Handler{
		logger:   logger,
		services: services,
	}

	// Apply options
	for _, opt := range opts {
		opt(h)
	}

	svc := h.services

	// Create all resource handlers
	h.notificationsH = notifications.New(
		logger, svc.Notifications, svc.Repositories, svc.Tags, svc.Timeline,
		svc.Sync, svc.Scheduler, svc.Auth, svc.PRLifecycle, svc.PRActions,
	).WithChanges(h.changes)
	h.tagsH = tags.New(logger, svc.Tags, svc.Auth)
	h.viewsH = views.New(logger, svc.Views, svc.Auth)
	h.rulesH = rules.NewWithScheduler(logger, svc.Rules, svc.Views, svc.Scheduler, svc.Auth)
	h.repositoriesH = repositories.New(logger, svc.Repositories, svc.Auth)

	// Create user handler
	h.userH = apiuser.New(logger, svc.Auth)

	// Wire up scheduler and sync state
	if svc.Scheduler != nil {
		h.userH = h.userH.WithScheduler(svc.Scheduler)
	}
	if svc.StorageCleanup != nil {
		h.userH = h.userH.WithStorageCleanup(svc.StorageCleanup)
	}
	h.userH = h.userH.WithSyncStateService(svc.SyncState)

	// Wire up token manager
	if h.tokenManager != nil {
		h.userH = h.userH.WithTokenManager(h.tokenManager)
		// Create OAuth handler with token manager
		if h.oauthClient != nil {
			h.oauthH = oauth.New(logger, h.tokenManager, h.oauthClient)
		}
	}

	// Wire up update service
	if svc.Updates != nil {
		h.userH = h.userH.WithUpdateService(svc.Updates)
	}

	// Wire up OS actions service (for restart and browser tab activation)
	h.userH = h.userH.WithOSActionsService(svc.OSActions)

	// Diagnostics handler — needs paths from the caller plus the already-wired
	// token manager and rate-limit source. Optional: skipped if WithDiagnostics
	// wasn't supplied.
	if h.diagnosticsConfig != nil {
		cfg := *h.diagnosticsConfig
		cfg.Logger = logger
		cfg.RateLimits = svc.RateLimits
		if tm, ok := h.tokenManager.(diagnostics.TokenStatusProvider); ok {
			cfg.TokenManager = tm
		}
		h.diagnosticsH = diagnostics.New(cfg)
	}

	return h
}

// Register attaches all API routes to the provided router.
// Note: The router passed in should already be scoped to /api (e.g., via router.Route("/api", ...))
func (h *Handler) Register(r chi.Router) {
	h.notificationsH.Register(r)
	h.tagsH.Register(r)
	h.viewsH.Register(r)
	h.rulesH.Register(r)
	h.repositoriesH.Register(r)
}

// RegisterAllRoutes registers all API routes.
func (h *Handler) RegisterAllRoutes(r chi.Router) {
	if h.changes != nil {
		// Middleware must precede every route on this router.
		r.Use(h.changes.Middleware(signalsItself))
		r.Get("/events", h.changes.ServeHTTP)
	}

	// User routes
	if h.userH != nil {
		h.userH.Register(r)
	}

	// OAuth routes
	if h.oauthH != nil {
		h.oauthH.Register(r)
	}

	// Navigation routes (SSE for tray menu navigation)
	if h.navigationBroadcaster != nil {
		navHandler := navigation.NewHandler(h.logger, h.navigationBroadcaster)
		navHandler.Register(r)
	}

	// Diagnostics routes (log viewer, github status, bundle for bug reports)
	if h.diagnosticsH != nil {
		h.diagnosticsH.Register(r)
	}

	// All other API routes
	h.Register(r)
}

// signalsItself reports writes that signal only when they actually change
// data. Clients call the PR status refresh after every reload, so signaling
// unconditionally would make them reload forever.
func signalsItself(r *http.Request) bool {
	return strings.HasSuffix(r.URL.Path, "/notifications/pull-request-lifecycle")
}
