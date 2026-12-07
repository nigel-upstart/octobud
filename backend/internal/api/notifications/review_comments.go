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
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

// ReviewCommentsResponse is the response structure for the review comments endpoint.
type ReviewCommentsResponse struct {
	ReviewComments map[string][]ThreadReviewComment `json:"reviewComments"`
}

func (h *Handler) handleGetReviewComments(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	userID, ok := helpers.RequireUserID(ctx, w, h.authSvc)
	if !ok {
		return
	}
	githubID := chi.URLParam(r, "githubID")
	if h.timeline == nil {
		helpers.WriteError(w, http.StatusInternalServerError, "GitHub client not configured")
		return
	}
	comments, err := h.timeline.ReviewComments(ctx, userID, githubID)
	if err != nil {
		h.writeTimelineError(w, githubID, "review comments", err)
		return
	}
	reviewComments := make(map[string][]ThreadReviewComment, len(comments))
	for review, thread := range comments {
		reviewComments[review] = threadReviewComments(thread)
	}
	helpers.WriteJSON(w, http.StatusOK, ReviewCommentsResponse{ReviewComments: reviewComments})
}

// threadReviewComments converts review comments and their replies to the API format.
func threadReviewComments(comments []models.ReviewComment) []ThreadReviewComment {
	if comments == nil {
		return nil
	}
	thread := make([]ThreadReviewComment, len(comments))
	for i, c := range comments {
		thread[i] = ThreadReviewComment{
			ID:       c.ID,
			Body:     c.Body,
			Path:     c.Path,
			DiffHunk: c.DiffHunk,
			Outdated: c.Outdated,
			Author: ThreadAuthor{
				Login:     c.AuthorLogin,
				AvatarURL: c.AuthorAvatarURL,
			},
			HTMLURL: c.HTMLURL,
			Replies: threadReviewComments(c.Replies),
		}
		if c.CreatedAt != nil {
			ts := c.CreatedAt.Format(time.RFC3339)
			thread[i].CreatedAt = &ts
		}
	}
	return thread
}
