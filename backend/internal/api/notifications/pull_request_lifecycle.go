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
	"encoding/json"
	"errors"
	"net/http"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/core/pullrequest"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

// PullRequestLifecycleRequest lists the notifications whose pull request status to refresh.
type PullRequestLifecycleRequest struct {
	IDs []string `json:"githubIds"`
}

// PullRequestLifecycleResponse maps GitHub notification IDs to their pull request status.
type PullRequestLifecycleResponse struct {
	Statuses     map[string]types.PullRequestLifecycle `json:"statuses"`
	RetryAfterMS int64                                 `json:"retryAfterMs,omitempty"`
}

func (h *Handler) handleRefreshPullRequestLifecycles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := helpers.RequireUserID(ctx, w, h.authSvc)
	if !ok {
		return
	}
	var input PullRequestLifecycleRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&input); err != nil ||
		len(input.IDs) == 0 || len(input.IDs) > models.MaxPullRequestLifecycleBatch {
		helpers.WriteError(w, http.StatusBadRequest, "expected 1–30 GitHub notification IDs")
		return
	}
	if h.prLifecycle == nil {
		helpers.WriteError(w, http.StatusServiceUnavailable, "GitHub client unavailable")
		return
	}
	refresh, err := h.prLifecycle.Refresh(ctx, userID, input.IDs)
	if err != nil {
		if errors.Is(err, pullrequest.ErrGitHubUnavailable) {
			helpers.WriteError(w, http.StatusServiceUnavailable, "GitHub client unavailable")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, "failed to refresh pull requests")
		return
	}
	// This route signals changes itself (see api.signalsItself): only when a
	// status was saved, so clients that refresh after every reload don't loop.
	if refresh.Changed {
		h.changes.Changed()
	}
	helpers.WriteJSON(w, http.StatusOK, PullRequestLifecycleResponse{
		Statuses:     refresh.Statuses,
		RetryAfterMS: refresh.RetryAfter.Milliseconds(),
	})
}
