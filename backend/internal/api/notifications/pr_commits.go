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

	"github.com/go-chi/chi/v5"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
)

// PRCommitAuthor represents a commit author for the pr-commits response.
type PRCommitAuthor struct {
	Login     string `json:"login"`
	AvatarURL string `json:"avatarUrl"`
}

// PRCommitsResponse is the response structure for the pr-commits endpoint.
type PRCommitsResponse struct {
	// Commits maps SHA to the GitHub user who authored the commit.
	Commits map[string]PRCommitAuthor `json:"commits"`
}

func (h *Handler) handleGetPRCommits(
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
	authors, err := h.timeline.CommitAuthors(ctx, userID, githubID)
	if err != nil {
		h.writeTimelineError(w, githubID, "PR commits", err)
		return
	}
	commits := make(map[string]PRCommitAuthor, len(authors))
	for sha, author := range authors {
		commits[sha] = PRCommitAuthor{Login: author.Login, AvatarURL: author.AvatarURL}
	}
	helpers.WriteJSON(w, http.StatusOK, PRCommitsResponse{Commits: commits})
}
