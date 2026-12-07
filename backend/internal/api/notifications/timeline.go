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

package notifications

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/core/timeline"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

func (h *Handler) handleGetNotificationTimeline(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	userID, ok := helpers.RequireUserID(ctx, w, h.authSvc)
	if !ok {
		return
	}
	githubID := chi.URLParam(r, "githubID")

	// Parse query parameters
	perPageStr := r.URL.Query().Get("per_page")
	pageStr := r.URL.Query().Get("page")

	perPage := 5
	page := 1

	if perPageStr != "" {
		if val, err := strconv.Atoi(perPageStr); err == nil && val > 0 {
			perPage = val
			if perPage > 100 {
				perPage = 100
			}
		}
	}

	if pageStr != "" {
		if val, err := strconv.Atoi(pageStr); err == nil && val > 0 {
			page = val
		}
	}

	if h.timeline == nil {
		helpers.WriteError(w, http.StatusInternalServerError, "GitHub client not configured")
		return
	}
	result, err := h.timeline.NotificationTimeline(ctx, userID, githubID, perPage, page)
	if err != nil {
		h.writeTimelineError(w, githubID, "timeline", err)
		return
	}

	// Convert timeline items to API response format
	items := make([]ThreadItem, len(result.Items))
	for i, item := range result.Items {
		items[i] = convertTimelineItemToThreadItem(item)
	}

	helpers.WriteJSON(w, http.StatusOK, TimelineResponse{
		Items:   items,
		Total:   result.Total,
		Page:    result.Page,
		PerPage: result.PerPage,
		HasMore: result.HasMore,
	})
}

// writeTimelineError maps an error from the timeline service to a response.
// what names the data that couldn't be fetched, as in "failed to fetch <what>".
func (h *Handler) writeTimelineError(w http.ResponseWriter, githubID, what string, err error) {
	switch {
	case errors.Is(err, models.ErrNotFound):
		h.logger.Debug("notification not found", zap.String("github_id", githubID),
			zap.String("for", what))
		helpers.WriteError(w, http.StatusNotFound, "notification not found")
	case errors.Is(err, timeline.ErrLoadNotification):
		h.logger.Error("failed to fetch notification", zap.String("github_id", githubID),
			zap.String("for", what), zap.Error(errors.Join(ErrFailedToFetchNotification, err)))
		helpers.WriteError(w, http.StatusInternalServerError, "failed to fetch notification")
	case errors.Is(err, timeline.ErrInvalidSubject):
		h.logger.Error("failed to parse subject info", zap.String("github_id", githubID),
			zap.String("for", what), zap.Error(errors.Join(ErrFailedToParseSubjectInfo, err)))
		helpers.WriteError(w, http.StatusBadRequest, "invalid notification subject")
	case errors.Is(err, timeline.ErrGitHubUnavailable):
		h.logger.Error("GitHub client not configured", zap.String("github_id", githubID),
			zap.Error(ErrGitHubClientNotConfigured))
		helpers.WriteError(w, http.StatusInternalServerError, "GitHub client not configured")
	case errors.Is(err, timeline.ErrForbidden):
		h.logger.Warn("permission error fetching "+what, zap.String("github_id", githubID),
			zap.Error(err))
		helpers.WriteError(w, http.StatusForbidden, "permission denied to fetch "+what)
	default:
		h.logger.Error("failed to fetch "+what, zap.String("github_id", githubID), zap.Error(err))
		helpers.WriteError(w, http.StatusInternalServerError, "failed to fetch "+what)
	}
}

// convertTimelineItemToThreadItem converts a core timeline item to an API thread item
func convertTimelineItemToThreadItem(item models.TimelineItem) ThreadItem {
	threadItem := ThreadItem{
		Type: item.Event,
		ID:   item.ID,
		Body: item.Body,
		Author: ThreadAuthor{
			Login:     item.AuthorLogin,
			AvatarURL: item.AuthorAvatarURL,
		},
		HTMLURL: item.HTMLURL,
	}

	// Set timestamps
	if item.CreatedAt != nil {
		createdAt := item.CreatedAt.Format(time.RFC3339)
		threadItem.CreatedAt = &createdAt
	}
	if item.UpdatedAt != nil {
		updatedAt := item.UpdatedAt.Format(time.RFC3339)
		threadItem.UpdatedAt = &updatedAt
	}
	if item.SubmittedAt != nil {
		submittedAt := item.SubmittedAt.Format(time.RFC3339)
		threadItem.SubmittedAt = &submittedAt
	}

	// Set type-specific fields
	if item.State != "" {
		threadItem.State = &item.State
	}
	if item.Message != "" {
		threadItem.Message = &item.Message
	}
	if item.SHA != "" {
		threadItem.SHA = &item.SHA
	}

	// Set event-specific metadata
	if item.AssigneeLogin != "" {
		threadItem.Assignee = &item.AssigneeLogin
	}
	if item.RequestedReviewerLogin != "" {
		threadItem.RequestedReviewer = &item.RequestedReviewerLogin
	}
	if item.LabelName != "" {
		threadItem.Label = &ThreadLabel{
			Name:  item.LabelName,
			Color: item.LabelColor,
		}
	}
	if item.MilestoneTitle != "" {
		threadItem.Milestone = &item.MilestoneTitle
	}
	if item.RenameFrom != "" || item.RenameTo != "" {
		threadItem.Rename = &ThreadRename{
			From: item.RenameFrom,
			To:   item.RenameTo,
		}
	}

	// Cross-reference source
	if item.SourceNumber != 0 {
		threadItem.Source = &ThreadCrossReference{
			Type:    item.SourceType,
			Number:  item.SourceNumber,
			Title:   item.SourceTitle,
			HTMLURL: item.SourceHTMLURL,
		}
	}

	// Discussion replies
	if len(item.Replies) > 0 {
		threadItem.ReplyCount = &item.ReplyCount
		threadItem.HasMoreReplies = &item.HasMoreReplies
		for _, r := range item.Replies {
			tr := ThreadReply{
				ID:   r.ID,
				Body: r.Body,
				Author: ThreadAuthor{
					Login:     r.AuthorLogin,
					AvatarURL: r.AuthorAvatarURL,
				},
				HTMLURL: r.HTMLURL,
			}
			if r.CreatedAt != nil {
				ts := r.CreatedAt.Format(time.RFC3339)
				tr.CreatedAt = &ts
			}
			if r.UpdatedAt != nil {
				ts := r.UpdatedAt.Format(time.RFC3339)
				tr.UpdatedAt = &ts
			}
			threadItem.Replies = append(threadItem.Replies, tr)
		}
	}

	return threadItem
}
