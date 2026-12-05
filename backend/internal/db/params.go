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

// Package db provides the database layer for the application.
package db

// NotificationQuery represents a complete notification query ready for SQL execution
type NotificationQuery struct {
	Joins          []string      // SQL JOIN clauses needed
	Where          []string      // SQL WHERE conditions
	Args           []interface{} // Query parameters for prepared statements
	Limit          int32
	Offset         int32
	IncludeSubject bool // Whether to include subject_raw in SELECT (default: true for backward compatibility)
}

// ListNotificationsFromQueryResult contains the notifications and total count
type ListNotificationsFromQueryResult struct {
	Notifications []Notification
	Total         int64
}

// RepositoryNotificationCount is the number of notifications matching a query,
// grouped by repository, together with the repository's display identity.
type RepositoryNotificationCount struct {
	RepositoryID   int64
	Name           string
	FullName       string
	OwnerLogin     NullString
	OwnerAvatarURL NullString
	HTMLURL        NullString
	Total          int64
	Unread         int64
}

// BulkSnoozeNotificationsByQueryParams contains the parameters for snoozing by query
type BulkSnoozeNotificationsByQueryParams struct {
	Query        NotificationQuery
	SnoozedUntil NullTime
}

// BulkSnoozeNotificationsParams contains the parameters for bulk snooze
type BulkSnoozeNotificationsParams struct {
	GithubIDs    []string
	SnoozedUntil NullTime
}

// SnoozeNotificationParams contains the parameters for snoozing a notification
type SnoozeNotificationParams struct {
	GithubID     string
	SnoozedUntil NullTime
}

// UpsertTagParams contains the parameters for upserting a tag
type UpsertTagParams struct {
	Name        string
	Slug        string
	Color       NullString
	Description NullString
}

// UpdateTagParams contains the parameters for updating a tag
type UpdateTagParams struct {
	ID          string // UUID
	Name        string
	Slug        string
	Color       NullString
	Description NullString
}

// UpdateTagDisplayOrderParams contains the parameters for updating tag display order
type UpdateTagDisplayOrderParams struct {
	ID           string // UUID
	DisplayOrder int32
}

// ListTagsForEntityParams contains the parameters for listing tags for an entity
type ListTagsForEntityParams struct {
	EntityType string
	EntityID   int64
}

// AssignTagToEntityParams contains the parameters for assigning a tag to an entity
type AssignTagToEntityParams struct {
	TagID      string // UUID
	EntityType string
	EntityID   int64
}

// RemoveTagAssignmentParams contains the parameters for removing a tag assignment
type RemoveTagAssignmentParams struct {
	TagID      string // UUID
	EntityType string
	EntityID   int64
}

// CreateViewParams contains the parameters for creating a view
type CreateViewParams struct {
	Name        string
	Slug        string
	Description NullString
	IsDefault   interface{}
	Icon        NullString
	Query       NullString
}

// UpdateViewParams contains the parameters for updating a view
type UpdateViewParams struct {
	ID          string // UUID
	Name        NullString
	Slug        NullString
	Description NullString
	Icon        NullString
	Query       NullString
	IsDefault   NullBool
}

// UpdateViewOrderParams contains the parameters for updating view display order
type UpdateViewOrderParams struct {
	ID           string // UUID
	DisplayOrder int32
}

// CreateRuleParams contains the parameters for creating a rule
type CreateRuleParams struct {
	Name         string
	Description  NullString
	Query        NullString
	ViewID       NullString // UUID
	Enabled      bool
	Actions      []byte
	DisplayOrder int32
}

// UpdateRuleParams contains the parameters for updating a rule
type UpdateRuleParams struct {
	ID          string // UUID
	Name        NullString
	Description NullString
	Query       NullString
	ClearQuery  NullBool
	ViewID      NullString // UUID
	ClearViewID NullBool
	Enabled     NullBool
	Actions     NullRawMessage
}

// UpdateRuleOrderParams contains the parameters for updating rule display order
type UpdateRuleOrderParams struct {
	ID           string // UUID
	DisplayOrder int32
}

// UpsertRepositoryParams contains the parameters for upserting a repository
type UpsertRepositoryParams struct {
	GithubID       NullInt64
	NodeID         NullString
	Name           string
	FullName       string
	OwnerLogin     NullString
	OwnerID        NullInt64
	Private        NullBool
	Description    NullString
	HTMLURL        NullString
	Fork           NullBool
	Visibility     NullString
	DefaultBranch  NullString
	Archived       interface{}
	Disabled       NullBool
	PushedAt       NullTime
	CreatedAt      NullTime
	UpdatedAt      NullTime
	Raw            NullRawMessage
	OwnerAvatarURL NullString
	OwnerHTMLURL   NullString
}

// UpsertPullRequestParams contains the parameters for upserting a pull request
type UpsertPullRequestParams struct {
	RepositoryID int64
	GithubID     NullInt64
	NodeID       NullString
	Number       int32
	Title        NullString
	State        NullString
	Draft        NullBool
	Merged       NullBool
	AuthorLogin  NullString
	AuthorID     NullInt64
	CreatedAt    NullTime
	UpdatedAt    NullTime
	ClosedAt     NullTime
	MergedAt     NullTime
	Raw          NullRawMessage
}

// GetSyncStateRow contains the result of getting sync state
type GetSyncStateRow struct {
	ID                         int64
	UserID                     string
	LastSuccessfulPoll         NullTime
	LastNotificationEtag       NullString
	CreatedAt                  interface{}
	UpdatedAt                  interface{}
	LatestNotificationAt       NullTime
	InitialSyncCompletedAt     NullTime
	OldestNotificationSyncedAt NullTime
}

// UpsertSyncStateParams contains the parameters for upserting sync state
type UpsertSyncStateParams struct {
	LastSuccessfulPoll         NullTime
	LastNotificationEtag       NullString
	LatestNotificationAt       NullTime
	InitialSyncCompletedAt     NullTime
	OldestNotificationSyncedAt NullTime
}

// UpsertSyncStateRow contains the result of upserting sync state
type UpsertSyncStateRow struct {
	ID                         int64
	UserID                     string
	LastSuccessfulPoll         NullTime
	LastNotificationEtag       NullString
	CreatedAt                  interface{}
	UpdatedAt                  interface{}
	LatestNotificationAt       NullTime
	InitialSyncCompletedAt     NullTime
	OldestNotificationSyncedAt NullTime
}

// UpsertNotificationParams contains the parameters for upserting a notification
type UpsertNotificationParams struct {
	GithubID                string
	RepositoryID            int64
	PullRequestID           NullInt64
	SubjectType             string
	SubjectTitle            string
	SubjectURL              NullString
	SubjectLatestCommentURL NullString
	Reason                  NullString
	GithubUnread            NullBool
	GithubUpdatedAt         NullTime
	GithubLastReadAt        NullTime
	GithubURL               NullString
	GithubSubscriptionURL   NullString
	Payload                 NullRawMessage
	SubjectRaw              NullRawMessage
	SubjectFetchedAt        NullTime
	AuthorLogin             NullString
	AuthorID                NullInt64
	SubjectNumber           NullInt32
	SubjectState            NullString
	SubjectMerged           NullBool
	SubjectStateReason      NullString
	SubjectDraft            NullBool
}

// UpdateNotificationSubjectParams contains the parameters for updating notification subject
type UpdateNotificationSubjectParams struct {
	GithubID           string
	SubjectTitle       string // Updated title from subject JSON
	SubjectRaw         NullRawMessage
	SubjectFetchedAt   NullTime
	PullRequestID      NullInt64
	SubjectNumber      NullInt32
	SubjectState       NullString
	SubjectMerged      NullBool
	SubjectStateReason NullString
	SubjectDraft       NullBool
	AuthorLogin        NullString
	AuthorID           NullInt64
}

// UpdateUserGitHubIdentityParams contains the parameters for updating user's GitHub identity
type UpdateUserGitHubIdentityParams struct {
	GithubUserID   NullString
	GithubUsername NullString
}
