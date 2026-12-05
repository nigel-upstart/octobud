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
// Package contract describes the HTTP/SSE API served under /api: every route
// with the Go types its handler decodes and encodes. The OpenAPI document at
// api/openapi.json is generated from this table (see cmd/openapi), and tests
// check the table against the real router and handlers.
package contract

//go:generate go run ../../../cmd/openapi -o ../../../../api/openapi.json

import (
	"net/http"

	"github.com/octobud-hq/octobud/backend/internal/api/diagnostics"
	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/api/navigation"
	"github.com/octobud-hq/octobud/backend/internal/api/notifications"
	"github.com/octobud-hq/octobud/backend/internal/api/oauth"
	"github.com/octobud-hq/octobud/backend/internal/api/repositories"
	"github.com/octobud-hq/octobud/backend/internal/api/rules"
	"github.com/octobud-hq/octobud/backend/internal/api/tags"
	"github.com/octobud-hq/octobud/backend/internal/api/user"
	"github.com/octobud-hq/octobud/backend/internal/api/views"
	"github.com/octobud-hq/octobud/backend/internal/changes"
)

// Route is one operation of the API.
type Route struct {
	Method string
	// Path is the client-facing path, including the /api prefix and chi-style
	// {param} placeholders.
	Path        string
	OperationID string
	Tag         string
	Summary     string
	// Query is an optional struct whose `query` tags document query parameters.
	Query any
	// Request is the JSON request body type, if any.
	Request any
	// Responses lists the documented responses. Every route also returns
	// ErrorResponse (helpers.ErrorResponse) for any other status.
	Responses []Response
}

// Response is one documented response of a route.
type Response struct {
	Status int
	// Body is the JSON body type; nil means no body (or a non-JSON body).
	Body any
	// ContentType defaults to application/json when Body is set.
	ContentType string
	Description string
	// Events documents a text/event-stream response.
	Events []Event
}

// Event is one server-sent event type of a stream.
type Event struct {
	Name        string
	Data        any
	Description string
}

// PathParams describes every path placeholder used by the routes.
var PathParams = map[string]string{
	"githubID": "GitHub notification thread ID (URL-encoded)",
	"tagId":    "Tag ID",
	"id":       "Resource ID",
	"key":      "View key: a view ID, a system view slug, or tag-<tagId>",
}

func ok(body any) Response { return Response{Status: http.StatusOK, Body: body} }

func created(body any) Response { return Response{Status: http.StatusCreated, Body: body} }

func noContent() Response {
	return Response{Status: http.StatusNoContent, Description: "No content"}
}

// Routes returns the full API contract in registration order.
func Routes() []Route {
	var routes []Route
	add := func(r ...Route) { routes = append(routes, r...) }

	add(Route{
		Method: http.MethodGet, Path: "/api/events", OperationID: "streamChanges", Tag: "events",
		Summary: "Stream change signals; clients reload what they show on each event",
		Responses: []Response{{
			Status: http.StatusOK, ContentType: "text/event-stream",
			Description: "Server-sent events. Comment lines (\": keepalive\") are sent " +
				"every 30 seconds and carry no data.",
			Events: []Event{
				{Name: "hello", Data: changes.Event{}, Description: "Sent once on connect with the current version"},
				{Name: "changed", Data: changes.Event{}, Description: "Data may have changed; bursts are coalesced"},
			},
		}},
	})

	add(userRoutes()...)
	add(
		Route{
			Method: http.MethodPost, Path: "/api/oauth/device", OperationID: "startDeviceFlow",
			Tag: "oauth", Summary: "Start the GitHub OAuth device flow",
			Responses: []Response{ok(oauth.DeviceFlowResponse{})},
		},
		Route{
			Method: http.MethodPost, Path: "/api/oauth/poll", OperationID: "pollDeviceFlow",
			Tag: "oauth", Summary: "Poll the device flow for a token",
			Request: oauth.PollRequest{}, Responses: []Response{ok(oauth.PollResponse{})},
		},
		Route{
			Method: http.MethodGet, Path: "/api/navigation-events", OperationID: "streamNavigation",
			Tag: "navigation", Summary: "Stream navigation commands from the menu bar",
			Responses: []Response{{
				Status: http.StatusOK, ContentType: "text/event-stream",
				Description: "Server-sent events.",
				Events: []Event{
					{Name: "connected", Data: navigation.ConnectedEvent{}, Description: "Sent once on connect"},
					{Name: "navigate", Data: navigation.NavigationEvent{}, Description: "Open a URL in the app"},
					{Name: "ping", Data: navigation.PingEvent{}, Description: "Keepalive every 30 seconds"},
				},
			}},
		},
	)
	add(diagnosticsRoutes()...)
	add(notificationRoutes()...)
	add(tagRoutes()...)
	add(viewRoutes()...)
	add(ruleRoutes()...)
	add(Route{
		Method: http.MethodGet, Path: "/api/repositories", OperationID: "listRepositories",
		Tag: "repositories", Summary: "List repositories",
		Responses: []Response{ok(repositories.ListRepositoriesResponse{})},
	})
	return routes
}

func userRoutes() []Route {
	r := func(method, path, id, summary string, req any, resp ...Response) Route {
		return Route{
			Method: method, Path: "/api/user" + path, OperationID: id, Tag: "user",
			Summary: summary, Request: req, Responses: resp,
		}
	}
	get, put, post, del := http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete
	status := user.GitHubStatusResponse{}
	mute := user.MuteStatusResponse{}
	update := user.UpdateSettingsResponse{}
	retention := user.RetentionSettingsResponse{}
	updateCheck := r(get, "/update-check", "checkForUpdates", "Check for a newer release", nil,
		ok(user.UpdateCheckResponse{}))
	updateCheck.Query = UpdateCheckQuery{}
	return []Route{
		r(get, "/me", "getCurrentUser", "Get the current user", nil, ok(user.UserResponse{})),
		r(get, "/sync-settings", "getSyncSettings", "Get sync settings", nil,
			ok(user.SyncSettingsResponse{})),
		r(put, "/sync-settings", "updateSyncSettings", "Update sync settings",
			user.SyncSettingsRequest{}, ok(user.SyncSettingsResponse{})),
		r(get, "/sync-state", "getSyncState", "Get sync progress", nil,
			ok(user.SyncStateResponse{})),
		r(post, "/sync-older", "syncOlder", "Queue a sync of older notifications",
			user.SyncOlderRequest{}, Response{Status: http.StatusAccepted, Description: "Queued"}),
		r(get, "/github-status", "getGitHubStatus", "Get the GitHub connection status", nil,
			ok(status)),
		r(put, "/github-token", "setGitHubToken", "Store a GitHub token",
			user.SetGitHubTokenRequest{}, ok(user.SetGitHubTokenResponse{})),
		r(del, "/github-token", "clearGitHubToken", "Remove the GitHub token", nil, ok(status)),
		r(get, "/storage-stats", "getStorageStats", "Get storage statistics", nil,
			ok(user.StorageStatsResponse{})),
		r(get, "/retention-settings", "getRetentionSettings", "Get retention settings", nil,
			ok(retention)),
		r(put, "/retention-settings", "updateRetentionSettings", "Update retention settings",
			user.RetentionSettingsRequest{}, ok(retention)),
		r(post, "/cleanup", "runCleanup", "Delete old notifications now",
			user.CleanupRequest{}, ok(user.CleanupResponse{})),
		r(get, "/cleanup-preview", "previewCleanup",
			"Count notifications eligible for cleanup", nil, ok(user.CountResponse{})),
		r(del, "/github-data", "deleteAllGitHubData", "Delete all synced GitHub data", nil,
			ok(user.StatusResponse{})),
		r(get, "/mute-status", "getMuteStatus", "Get desktop notification mute status", nil,
			ok(mute)),
		r(put, "/mute", "setMute", "Mute desktop notifications", user.SetMuteRequest{},
			ok(mute)),
		r(del, "/mute", "clearMute", "Unmute desktop notifications", nil, ok(mute)),
		r(get, "/update-settings", "getUpdateSettings", "Get update settings", nil, ok(update)),
		r(put, "/update-settings", "updateUpdateSettings", "Update update settings",
			user.UpdateSettingsRequest{}, ok(update)),
		updateCheck,
		r(get, "/version", "getVersion", "Get the running version", nil,
			ok(user.VersionResponse{})),
		r(get, "/installed-version", "getInstalledVersion", "Get the installed app version", nil,
			ok(user.VersionResponse{})),
		r(post, "/restart", "restartApp", "Restart the app", nil, ok(user.RestartResponse{})),
	}
}

func diagnosticsRoutes() []Route {
	r := func(path, id, summary string, resp Response) Route {
		return Route{
			Method: http.MethodGet, Path: "/api/diagnostics" + path, OperationID: id,
			Tag: "diagnostics", Summary: summary, Responses: []Response{resp},
		}
	}
	logs := r("/logs", "getLogs", "Read recent log entries, newest first",
		ok(diagnostics.LogsResponse{}))
	logs.Query = LogsQuery{}
	return []Route{
		r("/info", "getDiagnosticsInfo", "Get runtime information", ok(diagnostics.InfoResponse{})),
		logs,
		r("/logs/download", "downloadLogs", "Download the log files as a zip archive", Response{
			Status: http.StatusOK, ContentType: "application/zip", Description: "Zip archive",
		}),
		r("/github/status", "getDiagnosticsGitHubStatus", "Get GitHub token and rate limit status",
			ok(diagnostics.GitHubStatusResponse{})),
		r("/bundle", "getDiagnosticsBundle", "Get a shareable diagnostics bundle",
			ok(diagnostics.BundleResponse{})),
	}
}

func notificationRoutes() []Route {
	const base = "/api/notifications"
	r := func(method, path, id, summary string) Route {
		return Route{
			Method: method, Path: base + path, OperationID: id, Tag: "notifications",
			Summary: summary,
		}
	}
	get, post := http.MethodGet, http.MethodPost
	with := func(route Route, query, req any, resp ...Response) Route {
		route.Query, route.Request, route.Responses = query, req, resp
		return route
	}
	conflict := Response{
		Status: http.StatusConflict, Body: helpers.ErrorResponse{},
		Description: "GitHub refused the change; the message explains why",
	}
	prAction := func(action, id, summary string) Route {
		return with(r(post, "/{githubID}/pull-request/"+action, id, summary), nil, nil,
			ok(notifications.PullRequestActionResponse{}), conflict)
	}
	action := notifications.NotificationActionResponse{}
	tagAction := notifications.TagActionResponse{}
	bulk := notifications.BulkNotificationsResponse{}

	routes := []Route{
		with(r(get, "", "listNotifications", "List notifications matching a query"),
			NotificationListQuery{}, nil, ok(notifications.ListNotificationsResponse{})),
		with(r(get, "/poll", "pollNotifications",
			"List minimal notification data for desktop notifications"),
			NotificationListQuery{}, nil, ok(notifications.ListPollNotificationsResponse{})),
		with(r(get, "/repositories", "listNotificationRepositories",
			"List repositories with notifications matching a query, with counts"),
			RepositoryCountsQuery{}, nil, ok(notifications.ListRepositoryCountsResponse{})),
		with(r(post, "/pull-request-lifecycle", "refreshPullRequestLifecycles",
			"Refresh pull request status, checks and comments from GitHub"),
			nil, notifications.PullRequestLifecycleRequest{},
			ok(notifications.PullRequestLifecycleResponse{})),
		with(r(get, "/{githubID}", "getNotification", "Get a notification"),
			NotificationQuery{}, nil, ok(notifications.NotificationDetailResponse{})),
		with(r(get, "/{githubID}/timeline", "getNotificationTimeline",
			"Get the subject's comments, reviews and events"),
			TimelineQuery{}, nil, ok(notifications.TimelineResponse{})),
		with(r(get, "/{githubID}/review-comments", "getReviewComments",
			"Get inline review comments grouped by review"),
			nil, nil, ok(notifications.ReviewCommentsResponse{})),
		with(r(get, "/{githubID}/pr-commits", "getPullRequestCommits",
			"Get pull request commit authors by SHA"),
			nil, nil, ok(notifications.PRCommitsResponse{})),
		with(r(post, "/{githubID}/refresh-subject", "refreshNotificationSubject",
			"Refetch the subject from GitHub"),
			NotificationQuery{}, nil, ok(notifications.RefreshNotificationSubjectResponse{})),
		prAction("approve", "approvePullRequest", "Approve the pull request"),
		prAction("merge", "mergePullRequest",
			"Merge the pull request, or enable auto-merge or the merge queue"),
		prAction("ready", "markPullRequestReady", "Mark the pull request ready for review"),
		prAction("draft", "convertPullRequestToDraft", "Convert the pull request to a draft"),
	}
	for _, op := range []struct{ path, id, summary string }{
		{"mark-read", "bulkMarkRead", "Mark notifications read"},
		{"mark-unread", "bulkMarkUnread", "Mark notifications unread"},
		{"archive", "bulkArchive", "Archive notifications"},
		{"unarchive", "bulkUnarchive", "Unarchive notifications"},
		{"mute", "bulkMute", "Mute notifications"},
		{"unmute", "bulkUnmute", "Unmute notifications"},
	} {
		routes = append(routes, with(r(post, "/bulk/"+op.path, op.id, op.summary),
			nil, notifications.BulkNotificationsRequest{}, ok(bulk)))
	}
	routes = append(routes, with(r(post, "/bulk/snooze", "bulkSnooze", "Snooze notifications"),
		nil, notifications.BulkSnoozeNotificationsRequest{}, ok(bulk)))
	for _, op := range []struct{ path, id, summary string }{
		{"unsnooze", "bulkUnsnooze", "Unsnooze notifications"},
		{"star", "bulkStar", "Star notifications"},
		{"unstar", "bulkUnstar", "Unstar notifications"},
		{"unfilter", "bulkUnfilter", "Move filtered notifications to the inbox"},
	} {
		routes = append(routes, with(r(post, "/bulk/"+op.path, op.id, op.summary),
			nil, notifications.BulkNotificationsRequest{}, ok(bulk)))
	}
	routes = append(routes,
		with(r(post, "/bulk/assign-tag", "bulkAssignTag", "Tag notifications"),
			nil, notifications.BulkTagNotificationsRequest{}, ok(bulk)),
		with(r(post, "/bulk/remove-tag", "bulkRemoveTag", "Untag notifications"),
			nil, notifications.BulkTagNotificationsRequest{}, ok(bulk)),
	)
	for _, op := range []struct{ path, id, summary string }{
		{"mark-read", "markRead", "Mark a notification read"},
		{"mark-unread", "markUnread", "Mark a notification unread"},
		{"archive", "archive", "Archive a notification"},
		{"unarchive", "unarchive", "Unarchive a notification"},
		{"mute", "mute", "Mute a notification"},
		{"unmute", "unmute", "Unmute a notification"},
	} {
		routes = append(routes, with(r(post, "/{githubID}/"+op.path, op.id, op.summary),
			NotificationQuery{}, nil, ok(action)))
	}
	routes = append(routes, with(r(post, "/{githubID}/snooze", "snooze", "Snooze a notification"),
		NotificationQuery{}, notifications.SnoozeNotificationRequest{}, ok(action)))
	for _, op := range []struct{ path, id, summary string }{
		{"unsnooze", "unsnooze", "Unsnooze a notification"},
		{"star", "star", "Star a notification"},
		{"unstar", "unstar", "Unstar a notification"},
		{"unfilter", "unfilter", "Move a filtered notification to the inbox"},
	} {
		routes = append(routes, with(r(post, "/{githubID}/"+op.path, op.id, op.summary),
			NotificationQuery{}, nil, ok(action)))
	}
	return append(routes,
		with(r(post, "/{githubID}/tags", "assignTag", "Tag a notification"),
			NotificationQuery{}, notifications.AssignTagRequest{}, ok(tagAction)),
		with(r(post, "/{githubID}/tags-by-name", "assignTagByName",
			"Tag a notification by tag name, creating the tag if needed"),
			NotificationQuery{}, notifications.AssignTagByNameRequest{}, ok(tagAction)),
		with(r(http.MethodDelete, "/{githubID}/tags/{tagId}", "removeTag",
			"Untag a notification"), NotificationQuery{}, nil, ok(tagAction)),
		with(r(post, "/{githubID}/timeline-seen", "markTimelineSeen",
			"Record when the timeline was last seen"),
			nil, notifications.UpdateTimelineSeenRequest{}, ok(notifications.SuccessResponse{})),
	)
}

func tagRoutes() []Route {
	return []Route{
		{
			Method: http.MethodGet, Path: "/api/tags", OperationID: "listTags", Tag: "tags",
			Summary: "List tags with unread counts", Responses: []Response{ok(tags.ListTagsResponse{})},
		},
		{
			Method: http.MethodPost, Path: "/api/tags", OperationID: "createTag", Tag: "tags",
			Summary: "Create a tag", Request: tags.CreateTagRequest{},
			Responses: []Response{created(tags.TagEnvelope{})},
		},
		{
			Method: http.MethodPost, Path: "/api/tags/reorder", OperationID: "reorderTags",
			Tag: "tags", Summary: "Reorder tags", Request: tags.ReorderTagsRequest{},
			Responses: []Response{ok(tags.ListTagsResponse{})},
		},
		{
			Method: http.MethodPut, Path: "/api/tags/{id}", OperationID: "updateTag", Tag: "tags",
			Summary: "Update a tag", Request: tags.UpdateTagRequest{},
			Responses: []Response{ok(tags.TagEnvelope{})},
		},
		{
			Method: http.MethodDelete, Path: "/api/tags/{id}", OperationID: "deleteTag",
			Tag: "tags", Summary: "Delete a tag", Responses: []Response{noContent()},
		},
	}
}

func viewRoutes() []Route {
	return []Route{
		{
			Method: http.MethodGet, Path: "/api/views", OperationID: "listViews", Tag: "views",
			Summary:   "List system and saved views with unread counts",
			Responses: []Response{ok(views.ListViewsResponse{})},
		},
		{
			Method: http.MethodPost, Path: "/api/views", OperationID: "createView", Tag: "views",
			Summary: "Create a saved view", Request: views.CreateViewRequest{},
			Responses: []Response{created(views.ViewEnvelope{})},
		},
		{
			Method: http.MethodPost, Path: "/api/views/reorder", OperationID: "reorderViews",
			Tag: "views", Summary: "Reorder saved views", Request: views.ReorderViewsRequest{},
			Responses: []Response{ok(views.ListViewsResponse{})},
		},
		{
			Method: http.MethodPut, Path: "/api/views/{id}", OperationID: "updateView",
			Tag: "views", Summary: "Update a saved view; absent fields are unchanged",
			Request: views.UpdateViewRequest{}, Responses: []Response{ok(views.ViewEnvelope{})},
		},
		{
			Method: http.MethodDelete, Path: "/api/views/{id}", OperationID: "deleteView",
			Tag: "views", Summary: "Delete a saved view", Query: DeleteViewQuery{},
			Responses: []Response{noContent(), {
				Status: http.StatusConflict, Body: views.DeleteViewConflictResponse{},
				Description: "The view has linked rules; retry with force=true",
			}},
		},
		{
			Method: http.MethodPut, Path: "/api/views/{key}/repository-defaults",
			OperationID: "setViewRepositoryDefault", Tag: "views",
			Summary:   "Set a view's default repository selection",
			Request:   views.SetViewRepositoryDefaultRequest{},
			Responses: []Response{ok(views.ViewRepositoryDefaultResponse{})},
		},
	}
}

func ruleRoutes() []Route {
	return []Route{
		{
			Method: http.MethodGet, Path: "/api/rules", OperationID: "listRules", Tag: "rules",
			Summary: "List rules", Responses: []Response{ok(rules.ListRulesResponse{})},
		},
		{
			Method: http.MethodPost, Path: "/api/rules", OperationID: "createRule", Tag: "rules",
			Summary: "Create a rule", Request: rules.CreateRuleRequest{},
			Responses: []Response{created(rules.RuleEnvelope{})},
		},
		{
			Method: http.MethodPost, Path: "/api/rules/reorder", OperationID: "reorderRules",
			Tag: "rules", Summary: "Reorder rules", Request: rules.ReorderRulesRequest{},
			Responses: []Response{ok(rules.ListRulesResponse{})},
		},
		{
			Method: http.MethodGet, Path: "/api/rules/{id}", OperationID: "getRule", Tag: "rules",
			Summary: "Get a rule", Responses: []Response{ok(rules.RuleEnvelope{})},
		},
		{
			Method: http.MethodPut, Path: "/api/rules/{id}", OperationID: "updateRule",
			Tag: "rules", Summary: "Update a rule", Request: rules.UpdateRuleRequest{},
			Responses: []Response{ok(rules.RuleEnvelope{})},
		},
		{
			Method: http.MethodDelete, Path: "/api/rules/{id}", OperationID: "deleteRule",
			Tag: "rules", Summary: "Delete a rule", Responses: []Response{noContent()},
		},
	}
}
