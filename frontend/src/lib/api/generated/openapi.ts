// This file is generated from ../api/openapi.json by scripts/generate-api.mjs.
// Do not edit by hand; run `npm run generate:api` to regenerate.

export interface paths {
	"/api/diagnostics/bundle": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get a shareable diagnostics bundle */
		get: operations["getDiagnosticsBundle"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/diagnostics/github/status": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get GitHub token and rate limit status */
		get: operations["getDiagnosticsGitHubStatus"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/diagnostics/info": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get runtime information */
		get: operations["getDiagnosticsInfo"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/diagnostics/logs": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Read recent log entries, newest first */
		get: operations["getLogs"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/diagnostics/logs/download": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Download the log files as a zip archive */
		get: operations["downloadLogs"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/events": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Stream change signals; clients reload what they show on each event */
		get: operations["streamChanges"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/navigation-events": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Stream navigation commands from the menu bar */
		get: operations["streamNavigation"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** List notifications matching a query */
		get: operations["listNotifications"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/archive": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Archive notifications */
		post: operations["bulkArchive"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/assign-tag": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Tag notifications */
		post: operations["bulkAssignTag"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/mark-read": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Mark notifications read */
		post: operations["bulkMarkRead"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/mark-unread": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Mark notifications unread */
		post: operations["bulkMarkUnread"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/mute": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Mute notifications */
		post: operations["bulkMute"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/remove-tag": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Untag notifications */
		post: operations["bulkRemoveTag"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/snooze": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Snooze notifications */
		post: operations["bulkSnooze"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/star": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Star notifications */
		post: operations["bulkStar"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/unarchive": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Unarchive notifications */
		post: operations["bulkUnarchive"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/unfilter": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Move filtered notifications to the inbox */
		post: operations["bulkUnfilter"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/unmute": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Unmute notifications */
		post: operations["bulkUnmute"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/unsnooze": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Unsnooze notifications */
		post: operations["bulkUnsnooze"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/bulk/unstar": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Unstar notifications */
		post: operations["bulkUnstar"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/poll": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** List minimal notification data for desktop notifications */
		get: operations["pollNotifications"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/pull-request-lifecycle": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Refresh pull request status, checks and comments from GitHub */
		post: operations["refreshPullRequestLifecycles"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/repositories": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** List repositories with notifications matching a query, with counts */
		get: operations["listNotificationRepositories"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get a notification */
		get: operations["getNotification"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/archive": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Archive a notification */
		post: operations["archive"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/mark-read": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Mark a notification read */
		post: operations["markRead"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/mark-unread": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Mark a notification unread */
		post: operations["markUnread"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/mute": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Mute a notification */
		post: operations["mute"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/pr-commits": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get pull request commit authors by SHA */
		get: operations["getPullRequestCommits"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/pull-request/approve": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Approve the pull request */
		post: operations["approvePullRequest"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/pull-request/draft": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Convert the pull request to a draft */
		post: operations["convertPullRequestToDraft"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/pull-request/merge": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Merge the pull request, or enable auto-merge or the merge queue */
		post: operations["mergePullRequest"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/pull-request/ready": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Mark the pull request ready for review */
		post: operations["markPullRequestReady"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/refresh-subject": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Refetch the subject from GitHub */
		post: operations["refreshNotificationSubject"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/review-comments": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get inline review comments grouped by review */
		get: operations["getReviewComments"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/snooze": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Snooze a notification */
		post: operations["snooze"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/star": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Star a notification */
		post: operations["star"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/tags": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Tag a notification */
		post: operations["assignTag"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/tags-by-name": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Tag a notification by tag name, creating the tag if needed */
		post: operations["assignTagByName"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/tags/{tagId}": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		post?: never;
		/** Untag a notification */
		delete: operations["removeTag"];
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/timeline": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get the subject's comments, reviews and events */
		get: operations["getNotificationTimeline"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/timeline-seen": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Record when the timeline was last seen */
		post: operations["markTimelineSeen"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/unarchive": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Unarchive a notification */
		post: operations["unarchive"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/unfilter": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Move a filtered notification to the inbox */
		post: operations["unfilter"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/unmute": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Unmute a notification */
		post: operations["unmute"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/unsnooze": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Unsnooze a notification */
		post: operations["unsnooze"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/notifications/{githubID}/unstar": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Unstar a notification */
		post: operations["unstar"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/oauth/device": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Start the GitHub OAuth device flow */
		post: operations["startDeviceFlow"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/oauth/poll": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Poll the device flow for a token */
		post: operations["pollDeviceFlow"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/repositories": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** List repositories */
		get: operations["listRepositories"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/rules": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** List rules */
		get: operations["listRules"];
		put?: never;
		/** Create a rule */
		post: operations["createRule"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/rules/reorder": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Reorder rules */
		post: operations["reorderRules"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/rules/{id}": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get a rule */
		get: operations["getRule"];
		/** Update a rule */
		put: operations["updateRule"];
		post?: never;
		/** Delete a rule */
		delete: operations["deleteRule"];
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/tags": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** List tags with unread counts */
		get: operations["listTags"];
		put?: never;
		/** Create a tag */
		post: operations["createTag"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/tags/reorder": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Reorder tags */
		post: operations["reorderTags"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/tags/{id}": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		/** Update a tag */
		put: operations["updateTag"];
		post?: never;
		/** Delete a tag */
		delete: operations["deleteTag"];
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/cleanup": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Delete old notifications now */
		post: operations["runCleanup"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/cleanup-preview": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Count notifications eligible for cleanup */
		get: operations["previewCleanup"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/github-data": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		post?: never;
		/** Delete all synced GitHub data */
		delete: operations["deleteAllGitHubData"];
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/github-status": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get the GitHub connection status */
		get: operations["getGitHubStatus"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/github-token": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		/** Store a GitHub token */
		put: operations["setGitHubToken"];
		post?: never;
		/** Remove the GitHub token */
		delete: operations["clearGitHubToken"];
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/installed-version": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get the installed app version */
		get: operations["getInstalledVersion"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/me": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get the current user */
		get: operations["getCurrentUser"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/mute": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		/** Mute desktop notifications */
		put: operations["setMute"];
		post?: never;
		/** Unmute desktop notifications */
		delete: operations["clearMute"];
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/mute-status": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get desktop notification mute status */
		get: operations["getMuteStatus"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/restart": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Restart the app */
		post: operations["restartApp"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/retention-settings": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get retention settings */
		get: operations["getRetentionSettings"];
		/** Update retention settings */
		put: operations["updateRetentionSettings"];
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/storage-stats": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get storage statistics */
		get: operations["getStorageStats"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/sync-older": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Queue a sync of older notifications */
		post: operations["syncOlder"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/sync-settings": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get sync settings */
		get: operations["getSyncSettings"];
		/** Update sync settings */
		put: operations["updateSyncSettings"];
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/sync-state": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get sync progress */
		get: operations["getSyncState"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/update-check": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Check for a newer release */
		get: operations["checkForUpdates"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/update-settings": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get update settings */
		get: operations["getUpdateSettings"];
		/** Update update settings */
		put: operations["updateUpdateSettings"];
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/user/version": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** Get the running version */
		get: operations["getVersion"];
		put?: never;
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/views": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		/** List system and saved views with unread counts */
		get: operations["listViews"];
		put?: never;
		/** Create a saved view */
		post: operations["createView"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/views/reorder": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		put?: never;
		/** Reorder saved views */
		post: operations["reorderViews"];
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/views/{id}": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		/** Update a saved view; absent fields are unchanged */
		put: operations["updateView"];
		post?: never;
		/** Delete a saved view */
		delete: operations["deleteView"];
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
	"/api/views/{key}/repository-defaults": {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		get?: never;
		/** Set a view's default repository selection */
		put: operations["setViewRepositoryDefault"];
		post?: never;
		delete?: never;
		options?: never;
		head?: never;
		patch?: never;
		trace?: never;
	};
}
export type webhooks = Record<string, never>;
export interface components {
	schemas: {
		ChangesEvent: {
			version: number;
		};
		DiagnosticsBundleResponse: {
			generatedAt: string;
			info: components["schemas"]["DiagnosticsInfoResponse"];
			tokenExpiresAt?: string | null;
			tokenSource?: string;
		};
		DiagnosticsGitHubStatusResponse: {
			connected: boolean;
			githubUserId?: string;
			githubUsername?: string;
			maskedToken?: string;
			rateLimit?: components["schemas"]["TypesRateLimit"];
			rateLimitError?: string;
			source: string;
			tokenExpiresAt?: string | null;
		};
		DiagnosticsInfoResponse: {
			arch: string;
			dataDir: string;
			goVersion: string;
			logDir: string;
			logFile: string;
			os: string;
			startedAt: string;
			/** Format: int64 */
			uptimeSeconds: number;
			version: string;
		};
		DiagnosticsLogEntry: {
			caller?: string;
			fields?: {
				[key: string]: unknown;
			};
			level: string;
			logger?: string;
			msg: string;
			stacktrace?: string;
			time: string;
		};
		DiagnosticsLogsResponse: {
			entries: components["schemas"]["DiagnosticsLogEntry"][] | null;
			returned: number;
			truncated: boolean;
		};
		HelpersErrorResponse: {
			code?: string;
			error: string;
		};
		ModelsActionHints: {
			dismissedOn: string[] | null;
		};
		ModelsLabel: {
			color?: string;
			name: string;
		};
		ModelsNotification: {
			actionHints?: components["schemas"]["ModelsActionHints"];
			archived: boolean;
			assignees?: components["schemas"]["ModelsUserRef"][];
			authorLogin?: string | null;
			/** Format: date-time */
			effectiveSortDate: string;
			filtered: boolean;
			githubId: string;
			/** Format: date-time */
			githubLastReadAt?: string | null;
			githubSubscriptionUrl?: string | null;
			githubUnread?: boolean | null;
			/** Format: date-time */
			githubUpdatedAt?: string | null;
			githubUrl?: string | null;
			/** Format: int64 */
			id: number;
			/** Format: date-time */
			importedAt: string;
			isRead: boolean;
			labels?: components["schemas"]["ModelsLabel"][];
			muted: boolean;
			payload?: unknown;
			/** Format: int64 */
			pullRequestId?: number | null;
			reason?: string | null;
			repository?: components["schemas"]["ModelsRepository"];
			/** Format: int64 */
			repositoryId: number;
			reviewers?: components["schemas"]["ModelsUserRef"][];
			/** Format: date-time */
			snoozedAt?: string | null;
			/** Format: date-time */
			snoozedUntil?: string | null;
			starred: boolean;
			subjectDraft?: boolean | null;
			/** Format: date-time */
			subjectFetchedAt?: string | null;
			subjectLatestCommentUrl?: string | null;
			subjectMerged?: boolean | null;
			/** Format: int64 */
			subjectNumber?: number | null;
			subjectRaw?: unknown;
			subjectState?: string | null;
			subjectStateReason?: string | null;
			subjectTitle: string;
			subjectType: string;
			subjectUrl?: string | null;
			tags?: components["schemas"]["ModelsTag"][];
			teamReviewers?: components["schemas"]["ModelsTeamRef"][];
			/** Format: date-time */
			timelineLastSeenAt?: string | null;
		};
		ModelsRepository: {
			archived?: boolean | null;
			/** Format: date-time */
			createdAt?: string | null;
			defaultBranch?: string | null;
			description?: string | null;
			disabled?: boolean | null;
			fork?: boolean | null;
			fullName: string;
			/** Format: int64 */
			githubId?: number | null;
			htmlUrl?: string | null;
			/** Format: int64 */
			id: number;
			name: string;
			nodeId?: string | null;
			ownerAvatarUrl?: string | null;
			ownerHtmlUrl?: string | null;
			/** Format: int64 */
			ownerId?: number | null;
			ownerLogin?: string | null;
			private?: boolean | null;
			/** Format: date-time */
			pushedAt?: string | null;
			raw?: unknown;
			/** Format: date-time */
			updatedAt?: string | null;
			visibility?: string | null;
		};
		ModelsRepositoryCount: {
			repository: components["schemas"]["ModelsRepository"];
			/** Format: int64 */
			total: number;
			/** Format: int64 */
			unread: number;
		};
		ModelsRule: {
			actions: components["schemas"]["ModelsRuleActions"];
			createdAt: string;
			description?: string | null;
			displayOrder: number;
			enabled: boolean;
			id: string;
			name: string;
			query: string;
			updatedAt: string;
			viewId?: string | null;
		};
		ModelsRuleActions: {
			archive?: boolean;
			assignTags?: string[];
			markRead?: boolean;
			mute?: boolean;
			removeTags?: string[];
			skipInbox?: boolean;
			star?: boolean;
		};
		ModelsTag: {
			color?: string | null;
			description?: string | null;
			id: string;
			name: string;
			repositoryIds?: number[];
			slug: string;
			/** Format: int64 */
			unreadCount?: number | null;
		};
		ModelsTeamRef: {
			slug: string;
		};
		ModelsUserRef: {
			avatarUrl?: string;
			login: string;
			reviewStatus?: string;
		};
		ModelsView: {
			description?: string | null;
			displayOrder: number;
			icon?: string | null;
			id: string;
			isDefault: boolean;
			name: string;
			query: string;
			repositoryIds?: number[];
			slug: string;
			systemView?: boolean;
			/** Format: int64 */
			unreadCount: number;
		};
		NavigationConnectedEvent: {
			message: string;
		};
		NavigationNavigationEvent: {
			/** Format: date-time */
			timestamp: string;
			url: string;
		};
		NavigationPingEvent: {
			/** Format: int64 */
			timestamp: number;
		};
		NotificationsAssignTagByNameRequest: {
			tagName?: string;
		};
		NotificationsAssignTagRequest: {
			tagId?: string;
		};
		NotificationsBulkNotificationsRequest: {
			githubIDs?: string[];
			query?: string;
			repositoryIds?: number[];
		};
		NotificationsBulkNotificationsResponse: {
			count: number;
		};
		NotificationsBulkSnoozeNotificationsRequest: {
			githubIDs?: string[];
			query?: string;
			snoozedUntil?: string;
		};
		NotificationsBulkTagNotificationsRequest: {
			githubIDs?: string[];
			query?: string;
			repositoryIds?: number[];
			tagId?: string;
		};
		NotificationsListNotificationsResponse: {
			notifications: components["schemas"]["ModelsNotification"][] | null;
			page: number;
			pageSize: number;
			/** Format: int64 */
			total: number;
		};
		NotificationsListPollNotificationsResponse: {
			notifications: components["schemas"]["NotificationsPollNotificationResponse"][] | null;
			page: number;
			pageSize: number;
			/** Format: int64 */
			total: number;
		};
		NotificationsListRepositoryCountsResponse: {
			repositories: components["schemas"]["ModelsRepositoryCount"][] | null;
		};
		NotificationsNotificationActionResponse: {
			notification: components["schemas"]["ModelsNotification"];
		};
		NotificationsNotificationDetailResponse: {
			notification: components["schemas"]["ModelsNotification"];
		};
		NotificationsPRCommitAuthor: {
			avatarUrl: string;
			login: string;
		};
		NotificationsPRCommitsResponse: {
			commits: {
				[key: string]: components["schemas"]["NotificationsPRCommitAuthor"];
			} | null;
		};
		NotificationsPollNotificationResponse: {
			archived: boolean;
			effectiveSortDate: string;
			githubId: string;
			/** Format: int64 */
			id: number;
			muted: boolean;
			reason?: string | null;
			repoFullName?: string;
			subjectTitle?: string;
			subjectType?: string;
		};
		NotificationsPullRequestActionResponse: {
			result: string;
		};
		NotificationsPullRequestLifecycleRequest: {
			githubIds?: string[] | null;
		};
		NotificationsPullRequestLifecycleResponse: {
			/** Format: int64 */
			retryAfterMs?: number;
			statuses: {
				[key: string]: components["schemas"]["TypesPullRequestLifecycle"];
			} | null;
		};
		NotificationsRefreshNotificationSubjectResponse: {
			notification: components["schemas"]["ModelsNotification"];
		};
		NotificationsReviewCommentsResponse: {
			reviewComments: {
				[key: string]: components["schemas"]["NotificationsThreadReviewComment"][];
			} | null;
		};
		NotificationsSnoozeNotificationRequest: {
			snoozedUntil?: string;
		};
		NotificationsSuccessResponse: {
			success: boolean;
		};
		NotificationsTagActionResponse: {
			notification: components["schemas"]["ModelsNotification"];
		};
		NotificationsThreadAuthor: {
			avatarUrl: string;
			login: string;
		};
		NotificationsThreadCrossReference: {
			htmlUrl: string;
			number: number;
			title: string;
			type: string;
		};
		NotificationsThreadItem: {
			assignee?: string | null;
			author: components["schemas"]["NotificationsThreadAuthor"];
			body: string;
			createdAt?: string | null;
			hasMoreReplies?: boolean | null;
			htmlUrl: string;
			id: unknown;
			label?: components["schemas"]["NotificationsThreadLabel"];
			message?: string | null;
			milestone?: string | null;
			rename?: components["schemas"]["NotificationsThreadRename"];
			replies?: components["schemas"]["NotificationsThreadReply"][];
			replyCount?: number | null;
			requestedReviewer?: string | null;
			sha?: string | null;
			source?: components["schemas"]["NotificationsThreadCrossReference"];
			state?: string | null;
			submittedAt?: string | null;
			type: string;
			updatedAt?: string | null;
		};
		NotificationsThreadLabel: {
			color: string;
			name: string;
		};
		NotificationsThreadRename: {
			from: string;
			to: string;
		};
		NotificationsThreadReply: {
			author: components["schemas"]["NotificationsThreadAuthor"];
			body: string;
			createdAt?: string | null;
			htmlUrl: string;
			id: string;
			updatedAt?: string | null;
		};
		NotificationsThreadReviewComment: {
			author: components["schemas"]["NotificationsThreadAuthor"];
			body: string;
			createdAt?: string | null;
			diffHunk?: string;
			htmlUrl: string;
			id: string;
			outdated: boolean;
			path: string;
			replies?: components["schemas"]["NotificationsThreadReviewComment"][];
		};
		NotificationsTimelineResponse: {
			hasMore: boolean;
			items: components["schemas"]["NotificationsThreadItem"][] | null;
			page: number;
			perPage: number;
			total: number;
		};
		NotificationsUpdateTimelineSeenRequest: {
			timestamp?: string;
		};
		OauthDeviceFlowResponse: {
			deviceCode: string;
			expiresIn: number;
			interval: number;
			userCode: string;
			verificationUri: string;
		};
		OauthPollRequest: {
			deviceCode?: string;
		};
		OauthPollResponse: {
			githubUsername?: string;
			status: string;
		};
		RepositoriesListRepositoriesResponse: {
			repositories: components["schemas"]["ModelsRepository"][] | null;
		};
		RulesCreateRuleRequest: {
			actions?: components["schemas"]["ModelsRuleActions"];
			applyToExisting?: boolean;
			description?: string | null;
			enabled?: boolean | null;
			name?: string;
			query?: string | null;
			viewId?: string | null;
		};
		RulesListRulesResponse: {
			rules: components["schemas"]["ModelsRule"][] | null;
		};
		RulesReorderRulesRequest: {
			ruleIDs?: string[] | null;
		};
		RulesRuleEnvelope: {
			rule: components["schemas"]["ModelsRule"];
		};
		RulesUpdateRuleRequest: {
			actions?: components["schemas"]["ModelsRuleActions"];
			applyToExisting?: boolean;
			description?: string | null;
			enabled?: boolean | null;
			name?: string | null;
			query?: string | null;
			viewId?: string | null;
		};
		TagsCreateTagRequest: {
			color?: string | null;
			description?: string | null;
			name?: string;
		};
		TagsListTagsResponse: {
			tags: components["schemas"]["ModelsTag"][] | null;
		};
		TagsReorderTagsRequest: {
			tagIDs?: string[] | null;
		};
		TagsTagEnvelope: {
			tag: components["schemas"]["ModelsTag"];
		};
		TagsUpdateTagRequest: {
			color?: string | null;
			description?: string | null;
			name?: string;
		};
		TypesCheckSummary: {
			failed: number;
			partial?: boolean;
			passed: number;
			running: number;
			total: number;
			waiting: number;
		};
		TypesCommentSummary: {
			partial?: boolean;
			total: number;
			unresolved: number;
		};
		TypesPullRequestLifecycle: {
			checks?: components["schemas"]["TypesCheckSummary"];
			checksState?: string;
			comments?: components["schemas"]["TypesCommentSummary"];
			draft: boolean;
			hasMergeConflicts?: boolean;
			merged: boolean;
			state: string;
		};
		TypesRateLimit: {
			rate: components["schemas"]["TypesRateLimitBucket"];
			resources: {
				[key: string]: components["schemas"]["TypesRateLimitBucket"];
			} | null;
		};
		TypesRateLimitBucket: {
			limit: number;
			remaining: number;
			/** Format: int64 */
			reset: number;
			used: number;
		};
		UserCleanupRequest: {
			protectStarred?: boolean;
			protectTagged?: boolean;
			retentionDays?: number;
		};
		UserCleanupResponse: {
			/** Format: int64 */
			notificationsDeleted: number;
			/** Format: int64 */
			pullRequestsDeleted: number;
		};
		UserCountResponse: {
			/** Format: int64 */
			count: number;
		};
		UserGitHubStatusResponse: {
			connected: boolean;
			githubUsername?: string;
			maskedToken?: string;
			source: string;
			tokenExpiresAt?: string | null;
			tokenHealth?: string;
		};
		UserMuteStatusResponse: {
			isMuted: boolean;
			mutedUntil?: string | null;
		};
		UserRestartResponse: {
			message?: string;
			status: string;
		};
		UserRetentionSettingsRequest: {
			enabled?: boolean;
			protectStarred?: boolean;
			protectTagged?: boolean;
			retentionDays?: number;
		};
		UserRetentionSettingsResponse: {
			enabled: boolean;
			lastCleanupAt?: string;
			protectStarred: boolean;
			protectTagged: boolean;
			retentionDays: number;
		};
		UserSetGitHubTokenRequest: {
			token?: string;
		};
		UserSetGitHubTokenResponse: {
			githubUsername: string;
		};
		UserSetMuteRequest: {
			duration?: string;
		};
		UserStatusResponse: {
			status: string;
		};
		UserStorageStatsResponse: {
			/** Format: int64 */
			archivedCount: number;
			/** Format: int64 */
			eligibleForCleanup: number;
			/** Format: int64 */
			snoozedCount: number;
			/** Format: int64 */
			starredCount: number;
			/** Format: int64 */
			taggedCount: number;
			/** Format: int64 */
			totalCount: number;
			/** Format: int64 */
			unreadCount: number;
		};
		UserSyncOlderRequest: {
			beforeDate?: string | null;
			days?: number;
			maxCount?: number | null;
			unreadOnly?: boolean;
		};
		UserSyncSettingsRequest: {
			initialSyncDays?: number | null;
			initialSyncMaxCount?: number | null;
			initialSyncUnreadOnly?: boolean;
			setupCompleted?: boolean;
		};
		UserSyncSettingsResponse: {
			initialSyncDays?: number | null;
			initialSyncMaxCount?: number | null;
			initialSyncUnreadOnly: boolean;
			setupCompleted: boolean;
		};
		UserSyncStateResponse: {
			initialSyncCompletedAt?: string | null;
			oldestNotificationSyncedAt?: string | null;
		};
		UserUpdateCheckResponse: {
			assetName?: string;
			/** Format: int64 */
			assetSize?: number;
			currentVersion?: string;
			downloadUrl?: string;
			isPrerelease?: boolean;
			latestVersion?: string;
			publishedAt?: string;
			releaseName?: string;
			releaseNotes?: string;
			updateAvailable: boolean;
		};
		UserUpdateSettingsRequest: {
			checkFrequency?: string | null;
			dismissedUntil?: string | null;
			enabled?: boolean | null;
			includePrereleases?: boolean | null;
		};
		UserUpdateSettingsResponse: {
			checkFrequency: string;
			dismissedUntil?: string;
			enabled: boolean;
			includePrereleases: boolean;
			lastCheckedAt?: string;
		};
		UserUserResponse: {
			githubUserId?: string;
			githubUsername?: string;
			syncSettings?: components["schemas"]["UserSyncSettingsResponse"];
		};
		UserVersionResponse: {
			version: string;
		};
		ViewsCreateViewRequest: {
			description?: string | null;
			icon?: string | null;
			isDefault?: boolean | null;
			name?: string;
			query?: string;
			repositoryIds?: number[] | null;
		};
		ViewsDeleteViewConflictResponse: {
			error: string;
			linkedRuleCount: number;
		};
		ViewsListViewsResponse: {
			views: components["schemas"]["ModelsView"][] | null;
		};
		ViewsReorderViewsRequest: {
			viewIDs?: string[] | null;
		};
		ViewsSetViewRepositoryDefaultRequest: {
			repositoryIds?: number[] | null;
		};
		ViewsUpdateViewRequest: {
			description?: string | null;
			icon?: string | null;
			isDefault?: boolean | null;
			name?: string | null;
			query?: string | null;
			repositoryIds?: number[] | null;
		};
		ViewsViewEnvelope: {
			view: components["schemas"]["ModelsView"];
		};
		ViewsViewRepositoryDefaultResponse: {
			repositoryIds: number[] | null;
			viewKey: string;
		};
	};
	responses: never;
	parameters: never;
	requestBodies: never;
	headers: never;
	pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
	getDiagnosticsBundle: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["DiagnosticsBundleResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getDiagnosticsGitHubStatus: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["DiagnosticsGitHubStatusResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getDiagnosticsInfo: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["DiagnosticsInfoResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getLogs: {
		parameters: {
			query?: {
				/** @description Minimum level: debug, info, warn or error */
				level?: string;
				/** @description Only entries after this RFC 3339 time */
				since?: string;
				/** @description Substring filter */
				search?: string;
				/** @description Maximum entries to return */
				limit?: number;
			};
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["DiagnosticsLogsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	downloadLogs: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description Zip archive */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/zip": string;
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	streamChanges: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description Server-sent events. Comment lines (": keepalive") are sent every 30 seconds and carry no data. */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"text/event-stream": string;
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	streamNavigation: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description Server-sent events. */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"text/event-stream": string;
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	listNotifications: {
		parameters: {
			query?: {
				/** @description Query in the Octobud query language */
				query?: string;
				/** @description 1-based page number */
				page?: number;
				/** @description Page size */
				pageSize?: number;
				/** @description Include the raw subject (true, 1 or yes) */
				includeSubject?: boolean;
				/** @description Comma-separated repository IDs to narrow to */
				repos?: string;
			};
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsListNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkArchive: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkAssignTag: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkTagNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkMarkRead: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkMarkUnread: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkMute: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkRemoveTag: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkTagNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkSnooze: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkSnoozeNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkStar: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkUnarchive: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkUnfilter: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkUnmute: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkUnsnooze: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	bulkUnstar: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsBulkNotificationsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsBulkNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	pollNotifications: {
		parameters: {
			query?: {
				/** @description Query in the Octobud query language */
				query?: string;
				/** @description 1-based page number */
				page?: number;
				/** @description Page size */
				pageSize?: number;
				/** @description Include the raw subject (true, 1 or yes) */
				includeSubject?: boolean;
				/** @description Comma-separated repository IDs to narrow to */
				repos?: string;
			};
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsListPollNotificationsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	refreshPullRequestLifecycles: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsPullRequestLifecycleRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsPullRequestLifecycleResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	listNotificationRepositories: {
		parameters: {
			query?: {
				/** @description Query in the Octobud query language */
				query?: string;
				/** @description Comma-separated repository IDs to return even without matches */
				include?: string;
			};
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsListRepositoryCountsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getNotification: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationDetailResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	archive: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	markRead: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	markUnread: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	mute: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getPullRequestCommits: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsPRCommitsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	approvePullRequest: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsPullRequestActionResponse"];
				};
			};
			/** @description GitHub refused the change; the message explains why */
			409: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	convertPullRequestToDraft: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsPullRequestActionResponse"];
				};
			};
			/** @description GitHub refused the change; the message explains why */
			409: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	mergePullRequest: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsPullRequestActionResponse"];
				};
			};
			/** @description GitHub refused the change; the message explains why */
			409: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	markPullRequestReady: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsPullRequestActionResponse"];
				};
			};
			/** @description GitHub refused the change; the message explains why */
			409: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	refreshNotificationSubject: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsRefreshNotificationSubjectResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getReviewComments: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsReviewCommentsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	snooze: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsSnoozeNotificationRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	star: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	assignTag: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsAssignTagRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsTagActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	assignTagByName: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsAssignTagByNameRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsTagActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	removeTag: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
				/** @description Tag ID */
				tagId: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsTagActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getNotificationTimeline: {
		parameters: {
			query?: {
				/** @description 1-based page number */
				page?: number;
				/** @description Items per page */
				per_page?: number;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsTimelineResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	markTimelineSeen: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["NotificationsUpdateTimelineSeenRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsSuccessResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	unarchive: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	unfilter: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	unmute: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	unsnooze: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	unstar: {
		parameters: {
			query?: {
				/** @description Active query, used to compute action hints */
				query?: string;
			};
			header?: never;
			path: {
				/** @description GitHub notification thread ID (URL-encoded) */
				githubID: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["NotificationsNotificationActionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	startDeviceFlow: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["OauthDeviceFlowResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	pollDeviceFlow: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["OauthPollRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["OauthPollResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	listRepositories: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["RepositoriesListRepositoriesResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	listRules: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["RulesListRulesResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	createRule: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["RulesCreateRuleRequest"];
			};
		};
		responses: {
			/** @description Created */
			201: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["RulesRuleEnvelope"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	reorderRules: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["RulesReorderRulesRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["RulesListRulesResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getRule: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description Resource ID */
				id: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["RulesRuleEnvelope"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	updateRule: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description Resource ID */
				id: string;
			};
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["RulesUpdateRuleRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["RulesRuleEnvelope"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	deleteRule: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description Resource ID */
				id: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description No content */
			204: {
				headers: {
					[name: string]: unknown;
				};
				content?: never;
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	listTags: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["TagsListTagsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	createTag: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["TagsCreateTagRequest"];
			};
		};
		responses: {
			/** @description Created */
			201: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["TagsTagEnvelope"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	reorderTags: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["TagsReorderTagsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["TagsListTagsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	updateTag: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description Resource ID */
				id: string;
			};
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["TagsUpdateTagRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["TagsTagEnvelope"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	deleteTag: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description Resource ID */
				id: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description No content */
			204: {
				headers: {
					[name: string]: unknown;
				};
				content?: never;
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	runCleanup: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["UserCleanupRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserCleanupResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	previewCleanup: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserCountResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	deleteAllGitHubData: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserStatusResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getGitHubStatus: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserGitHubStatusResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	setGitHubToken: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["UserSetGitHubTokenRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserSetGitHubTokenResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	clearGitHubToken: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserGitHubStatusResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getInstalledVersion: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserVersionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getCurrentUser: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserUserResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	setMute: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["UserSetMuteRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserMuteStatusResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	clearMute: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserMuteStatusResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getMuteStatus: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserMuteStatusResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	restartApp: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserRestartResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getRetentionSettings: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserRetentionSettingsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	updateRetentionSettings: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["UserRetentionSettingsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserRetentionSettingsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getStorageStats: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserStorageStatsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	syncOlder: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["UserSyncOlderRequest"];
			};
		};
		responses: {
			/** @description Queued */
			202: {
				headers: {
					[name: string]: unknown;
				};
				content?: never;
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getSyncSettings: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserSyncSettingsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	updateSyncSettings: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["UserSyncSettingsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserSyncSettingsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getSyncState: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserSyncStateResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	checkForUpdates: {
		parameters: {
			query?: {
				/** @description Check even when update checks are disabled (true) */
				force?: boolean;
			};
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserUpdateCheckResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getUpdateSettings: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserUpdateSettingsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	updateUpdateSettings: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["UserUpdateSettingsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserUpdateSettingsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	getVersion: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["UserVersionResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	listViews: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["ViewsListViewsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	createView: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["ViewsCreateViewRequest"];
			};
		};
		responses: {
			/** @description Created */
			201: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["ViewsViewEnvelope"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	reorderViews: {
		parameters: {
			query?: never;
			header?: never;
			path?: never;
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["ViewsReorderViewsRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["ViewsListViewsResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	updateView: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description Resource ID */
				id: string;
			};
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["ViewsUpdateViewRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["ViewsViewEnvelope"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	deleteView: {
		parameters: {
			query?: {
				/** @description Also delete linked rules (true) */
				force?: boolean;
			};
			header?: never;
			path: {
				/** @description Resource ID */
				id: string;
			};
			cookie?: never;
		};
		requestBody?: never;
		responses: {
			/** @description No content */
			204: {
				headers: {
					[name: string]: unknown;
				};
				content?: never;
			};
			/** @description The view has linked rules; retry with force=true */
			409: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["ViewsDeleteViewConflictResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
	setViewRepositoryDefault: {
		parameters: {
			query?: never;
			header?: never;
			path: {
				/** @description View key: a view ID, a system view slug, or tag-<tagId> */
				key: string;
			};
			cookie?: never;
		};
		requestBody?: {
			content: {
				"application/json": components["schemas"]["ViewsSetViewRepositoryDefaultRequest"];
			};
		};
		responses: {
			/** @description OK */
			200: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["ViewsViewRepositoryDefaultResponse"];
				};
			};
			/** @description Error */
			default: {
				headers: {
					[name: string]: unknown;
				};
				content: {
					"application/json": components["schemas"]["HelpersErrorResponse"];
				};
			};
		};
	};
}
