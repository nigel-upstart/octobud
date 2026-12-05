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
	"strings"
	"time"

	"github.com/octobud-hq/octobud/backend/internal/models"
)

// Mapping between the store port's records and domain types. The domain
// (internal/models) doesn't know about the store, so the port converts.

// Ptr returns the string, or nil if it is null.
func (n NullString) Ptr() *string {
	if !n.Valid {
		return nil
	}
	v := n.String
	return &v
}

// Ptr returns the int64, or nil if it is null.
func (n NullInt64) Ptr() *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

// Int64Ptr returns the value widened to int64, or nil if it is null.
func (n NullInt32) Int64Ptr() *int64 {
	if !n.Valid {
		return nil
	}
	v := int64(n.Int32)
	return &v
}

// Ptr returns the bool, or nil if it is null.
func (n NullBool) Ptr() *bool {
	if !n.Valid {
		return nil
	}
	v := n.Bool
	return &v
}

// Ptr returns the time, or nil if it is null.
func (n NullTime) Ptr() *time.Time {
	if !n.Valid {
		return nil
	}
	v := n.Time
	return &v
}

// OrEmpty returns the string, or "" if it is null.
func (n NullString) OrEmpty() string {
	if !n.Valid {
		return ""
	}
	return n.String
}

// Raw returns the message, or nil if it is null.
func (n NullRawMessage) Raw() json.RawMessage {
	if !n.Valid {
		return nil
	}
	return n.RawMessage
}

// NonBlankString returns value as a NullString that is null when value is blank.
func NonBlankString(value string) NullString {
	if strings.TrimSpace(value) == "" {
		return NullString{}
	}
	return NullString{String: value, Valid: true}
}

// NonBlankStringPtr is NonBlankString for an optional value; nil is null.
func NonBlankStringPtr(value *string) NullString {
	if value == nil {
		return NullString{}
	}
	return NonBlankString(*value)
}

// TrimmedStringPtr trims value; nil or blank is null.
func TrimmedStringPtr(value *string) NullString {
	if value == nil {
		return NullString{}
	}
	return NonBlankString(strings.TrimSpace(*value))
}

// NonZeroInt64 returns value as a NullInt64 that is null when value is zero.
func NonZeroInt64(value int64) NullInt64 {
	if value == 0 {
		return NullInt64{}
	}
	return NullInt64{Int64: value, Valid: true}
}

// Int64Ptr converts an optional int64; nil is null.
func Int64Ptr(value *int64) NullInt64 {
	if value == nil {
		return NullInt64{}
	}
	return NullInt64{Int64: *value, Valid: true}
}

// BoolPtr converts an optional bool; nil is null.
func BoolPtr(value *bool) NullBool {
	if value == nil {
		return NullBool{}
	}
	return NullBool{Bool: *value, Valid: true}
}

// TimePtr converts an optional time to UTC; nil is null.
func TimePtr(value *time.Time) NullTime {
	if value == nil {
		return NullTime{}
	}
	return NullTime{Time: value.UTC(), Valid: true}
}

// ToModel converts the notification to the domain type, without the
// repository, tags, metadata and action hints that callers add.
func (n Notification) ToModel() models.Notification {
	return models.Notification{
		ID:                      n.ID,
		GithubID:                n.GithubID,
		RepositoryID:            n.RepositoryID,
		PullRequestID:           n.PullRequestID.Ptr(),
		SubjectType:             n.SubjectType,
		SubjectTitle:            n.SubjectTitle,
		SubjectURL:              n.SubjectURL.Ptr(),
		SubjectLatestCommentURL: n.SubjectLatestCommentURL.Ptr(),
		Reason:                  n.Reason.Ptr(),
		Archived:                n.Archived,
		IsRead:                  n.IsRead,
		Muted:                   n.Muted,
		SnoozedUntil:            n.SnoozedUntil.Ptr(),
		SnoozedAt:               n.SnoozedAt.Ptr(),
		EffectiveSortDate:       n.EffectiveSortDate,
		Starred:                 n.Starred,
		Filtered:                n.Filtered,
		GithubUnread:            n.GithubUnread.Ptr(),
		GithubUpdatedAt:         n.GithubUpdatedAt.Ptr(),
		GithubLastReadAt:        n.GithubLastReadAt.Ptr(),
		GithubURL:               n.GithubURL.Ptr(),
		GithubSubscriptionURL:   n.GithubSubscriptionURL.Ptr(),
		ImportedAt:              n.ImportedAt,
		Payload:                 n.Payload.Raw(),
		AuthorLogin:             n.AuthorLogin.Ptr(),
		SubjectRaw:              n.SubjectRaw.Raw(),
		SubjectFetchedAt:        n.SubjectFetchedAt.Ptr(),
		SubjectNumber:           n.SubjectNumber.Int64Ptr(),
		SubjectState:            n.SubjectState.Ptr(),
		SubjectMerged:           n.SubjectMerged.Ptr(),
		SubjectDraft:            n.SubjectDraft.Ptr(),
		SubjectStateReason:      n.SubjectStateReason.Ptr(),
		TimelineLastSeenAt:      n.TimelineLastSeenAt.Ptr(),
	}
}

// ToModel converts the repository to the domain type.
func (r Repository) ToModel() models.Repository {
	return models.Repository{
		ID:             r.ID,
		GithubID:       r.GithubID.Ptr(),
		NodeID:         r.NodeID.Ptr(),
		Name:           r.Name,
		FullName:       r.FullName,
		OwnerLogin:     r.OwnerLogin.Ptr(),
		OwnerID:        r.OwnerID.Ptr(),
		Private:        r.Private.Ptr(),
		Description:    r.Description.Ptr(),
		HTMLURL:        r.HTMLURL.Ptr(),
		Fork:           r.Fork.Ptr(),
		Visibility:     r.Visibility.Ptr(),
		DefaultBranch:  r.DefaultBranch.Ptr(),
		Archived:       r.Archived.Ptr(),
		Disabled:       r.Disabled.Ptr(),
		PushedAt:       r.PushedAt.Ptr(),
		CreatedAt:      r.CreatedAt.Ptr(),
		UpdatedAt:      r.UpdatedAt.Ptr(),
		Raw:            r.Raw.Raw(),
		OwnerAvatarURL: r.OwnerAvatarURL.Ptr(),
		OwnerHTMLURL:   r.OwnerHTMLURL.Ptr(),
	}
}

// ToModel converts the rule to the domain type. Actions that don't parse
// become empty actions.
func (r Rule) ToModel() models.Rule {
	var actions models.RuleActions
	if len(r.Actions) > 0 {
		if err := json.Unmarshal(r.Actions, &actions); err != nil {
			actions = models.RuleActions{}
		}
	}

	return models.Rule{
		ID:           r.ID,
		Name:         r.Name,
		Description:  r.Description.Ptr(),
		Query:        r.Query.OrEmpty(),
		ViewID:       r.ViewID.Ptr(),
		Actions:      actions,
		Enabled:      r.Enabled,
		DisplayOrder: int(r.DisplayOrder),
		CreatedAt:    r.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    r.UpdatedAt.Format(time.RFC3339),
	}
}

// ToModel converts the tag to the domain type.
func (t Tag) ToModel() models.Tag {
	return models.Tag{
		ID:          t.ID,
		Name:        t.Name,
		Slug:        t.Slug,
		Color:       t.Color.Ptr(),
		Description: t.Description.Ptr(),
	}
}

// ToModel converts the view to the domain type.
func (v View) ToModel() models.View {
	return models.View{
		ID:           v.ID,
		Name:         v.Name,
		Slug:         v.Slug,
		Description:  v.Description.Ptr(),
		Icon:         v.Icon.Ptr(),
		IsDefault:    v.IsDefault,
		Query:        v.Query.OrEmpty(),
		DisplayOrder: int(v.DisplayOrder),
	}
}
