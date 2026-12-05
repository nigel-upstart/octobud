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

package db

import (
	"encoding/json"
	"time"
)

// Notification represents a notification
type Notification struct {
	ID                      int64
	UserID                  string
	GithubID                string
	RepositoryID            int64
	PullRequestID           NullInt64
	SubjectType             string
	SubjectTitle            string
	SubjectURL              NullString
	SubjectLatestCommentURL NullString
	Reason                  NullString
	Archived                bool
	GithubUnread            NullBool
	GithubUpdatedAt         NullTime
	GithubLastReadAt        NullTime
	GithubURL               NullString
	GithubSubscriptionURL   NullString
	ImportedAt              time.Time
	Payload                 NullRawMessage
	SubjectRaw              NullRawMessage
	SubjectFetchedAt        NullTime
	AuthorLogin             NullString
	AuthorID                NullInt64
	IsRead                  bool
	Muted                   bool
	SnoozedUntil            NullTime
	EffectiveSortDate       time.Time
	SnoozedAt               NullTime
	Starred                 bool
	Filtered                bool
	TagIDs                  []string // Changed from []int64 to []string for UUID tags
	SubjectNumber           NullInt32
	SubjectState            NullString
	SubjectMerged           NullBool
	SubjectStateReason      NullString
	SubjectDraft            NullBool
	TimelineLastSeenAt      NullTime
}

// NotificationLabel represents a GitHub label associated with a notification's subject.
type NotificationLabel struct {
	Name  string
	Color string
}

// NotificationAssignee represents a GitHub user assigned to a notification's subject.
type NotificationAssignee struct {
	Login     string
	GithubID  int64
	AvatarURL string
}

// NotificationReviewer represents a GitHub user involved in reviewing a notification's PR subject.
type NotificationReviewer struct {
	Login     string
	GithubID  int64
	Status    string // pending, approved, changes_requested, commented, dismissed
	AvatarURL string
}

// NotificationTeamReviewer represents a GitHub team requested as reviewer on a notification's PR subject.
type NotificationTeamReviewer struct {
	Slug     string
	GithubID int64
}

// NotificationMetadata holds the extracted junction table data for a notification.
type NotificationMetadata struct {
	Labels        []NotificationLabel
	Assignees     []NotificationAssignee
	Reviewers     []NotificationReviewer
	TeamReviewers []NotificationTeamReviewer
}

// EnrichmentRow represents a notification needing enrichment.
type EnrichmentRow struct {
	ID                int64
	GithubID          string
	SubjectType       string
	SubjectURL        string
	SubjectRaw        NullRawMessage
	EnrichmentVersion int32
}

// PullRequest represents a pull request
type PullRequest struct {
	ID           int64
	UserID       string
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

// Repository represents a repository
type Repository struct {
	ID             int64
	UserID         string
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
	Archived       NullBool
	Disabled       NullBool
	PushedAt       NullTime
	CreatedAt      NullTime
	UpdatedAt      NullTime
	Raw            NullRawMessage
	OwnerAvatarURL NullString
	OwnerHTMLURL   NullString
}

// Rule represents a rule
type Rule struct {
	ID           string // UUID
	UserID       string
	Name         string
	Description  NullString
	Query        NullString
	Enabled      bool
	Actions      json.RawMessage
	DisplayOrder int32
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ViewID       NullString // References views.id (UUID)
}

// SyncState represents a sync state
type SyncState struct {
	ID                         int64
	UserID                     string
	LastSuccessfulPoll         NullTime
	LastNotificationEtag       NullString
	CreatedAt                  time.Time
	UpdatedAt                  time.Time
	LatestNotificationAt       NullTime
	InitialSyncCompletedAt     NullTime
	OldestNotificationSyncedAt NullTime
}

// Tag represents a tag
type Tag struct {
	ID           string // UUID
	UserID       string
	Name         string
	Color        NullString
	Description  NullString
	CreatedAt    time.Time
	DisplayOrder int32
	Slug         string
}

// TagAssignment represents a tag assignment
type TagAssignment struct {
	ID         string // UUID
	UserID     string
	TagID      string // References tags.id (UUID)
	EntityType string
	EntityID   int64
	CreatedAt  time.Time
}

// User represents a user
type User struct {
	ID                   int64
	GithubUserID         NullString
	GithubUsername       NullString
	GithubTokenEncrypted NullString
	CreatedAt            time.Time
	UpdatedAt            time.Time
	SyncSettings         NullRawMessage
	RetentionSettings    NullRawMessage
	UpdateSettings       NullRawMessage
	MutedUntil           NullTime
}

// View represents a view
type View struct {
	ID           string // UUID
	UserID       string
	Name         string
	Description  NullString
	IsDefault    bool
	CreatedAt    time.Time
	Icon         NullString
	Slug         string
	Query        NullString
	DisplayOrder int32
}
