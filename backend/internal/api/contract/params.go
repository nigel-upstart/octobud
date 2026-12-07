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
package contract

// Query parameter documentation. Handlers read these with r.URL.Query(); the
// structs exist only to describe them in the contract.

// NotificationListQuery selects a page of notifications.
type NotificationListQuery struct {
	Query          string `query:"query" description:"Query in the Octobud query language"`
	Page           int    `query:"page" description:"1-based page number"`
	PageSize       int    `query:"pageSize" description:"Page size"`
	IncludeSubject bool   `query:"includeSubject" description:"Include the raw subject (true, 1 or yes)"`
	Repos          string `query:"repos" description:"Comma-separated repository IDs to narrow to"`
}

// RepositoryCountsQuery selects repository counts.
type RepositoryCountsQuery struct {
	Query   string `query:"query" description:"Query in the Octobud query language"`
	Include string `query:"include" description:"Comma-separated repository IDs to return even without matches"`
}

// NotificationQuery passes the active query so the response's action hints
// reflect it.
type NotificationQuery struct {
	Query string `query:"query" description:"Active query, used to compute action hints"`
}

// TimelineQuery pages through a subject's timeline.
type TimelineQuery struct {
	Page    int `query:"page" description:"1-based page number"`
	PerPage int `query:"per_page" description:"Items per page"`
}

// DeleteViewQuery confirms deleting a view together with its linked rules.
type DeleteViewQuery struct {
	Force bool `query:"force" description:"Also delete linked rules (true)"`
}

// UpdateCheckQuery bypasses the update check cache.
type UpdateCheckQuery struct {
	Force bool `query:"force" description:"Check even when update checks are disabled (true)"`
}

// LogsQuery filters log entries.
type LogsQuery struct {
	Level  string `query:"level" description:"Minimum level: debug, info, warn or error"`
	Since  string `query:"since" description:"Only entries after this RFC 3339 time"`
	Search string `query:"search" description:"Substring filter"`
	Limit  int    `query:"limit" description:"Maximum entries to return"`
}
