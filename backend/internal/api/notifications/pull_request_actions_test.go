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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/core/pullrequest"
	pullrequestmocks "github.com/octobud-hq/octobud/backend/internal/core/pullrequest/mocks"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

func callPullRequestAction(
	h *Handler,
	handler func(*Handler, http.ResponseWriter, *http.Request),
	githubID string,
) *httptest.ResponseRecorder {
	req := createRequest(http.MethodPost, "/notifications/"+githubID, nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("githubID", githubID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req = req.WithContext(helpers.ContextWithUserID(req.Context(), "test-user-id"))
	w := httptest.NewRecorder()
	handler(h, w, req)
	return w
}

func setupPullRequestActions(t *testing.T) (*Handler, *pullrequestmocks.MockActionRunner) {
	ctrl := gomock.NewController(t)
	h, _, _, auth := setupTestHandler(ctrl)
	auth.EXPECT().GetUser(gomock.Any()).
		Return(&models.User{GithubUserID: "test-user-id"}, nil).AnyTimes()
	actions := pullrequestmocks.NewMockActionRunner(ctrl)
	h.prActions = actions
	return h, actions
}

func TestHandlerPullRequestActions(t *testing.T) {
	h, actions := setupPullRequestActions(t)
	actions.EXPECT().Approve(gomock.Any(), "test-user-id", "a/b").Return("approved", nil)
	actions.EXPECT().Merge(gomock.Any(), "test-user-id", "id").Return("queued", nil)
	actions.EXPECT().SetDraft(gomock.Any(), "test-user-id", "id", false).
		Return("ready_for_review", nil)
	actions.EXPECT().SetDraft(gomock.Any(), "test-user-id", "id", true).
		Return("converted_to_draft", nil)

	for _, tt := range []struct {
		handler  func(*Handler, http.ResponseWriter, *http.Request)
		githubID string
		result   string
	}{
		{(*Handler).handleApprovePullRequest, "a%2Fb", "approved"},
		{(*Handler).handleMergePullRequest, "id", "queued"},
		{(*Handler).handleReadyPullRequest, "id", "ready_for_review"},
		{(*Handler).handleDraftPullRequest, "id", "converted_to_draft"},
	} {
		w := callPullRequestAction(h, tt.handler, tt.githubID)
		require.Equal(t, http.StatusOK, w.Code)
		var response PullRequestActionResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		require.Equal(t, tt.result, response.Result)
	}
}

func TestHandlerPullRequestActionErrors(t *testing.T) {
	for _, tt := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{
			"unavailable", pullrequest.ErrActionsUnavailable, http.StatusServiceUnavailable,
			"GitHub pull request actions unavailable",
		},
		{
			"not found", fmt.Errorf("load: %w", models.ErrNotFound), http.StatusNotFound,
			"notification not found",
		},
		{
			"not a pull request", pullrequest.ErrNotPullRequest, http.StatusBadRequest,
			"notification is not a pull request",
		},
		// The service keeps GitHub's message on declined changes.
		{
			"already ready",
			fmt.Errorf("%w: pull request is already ready for review", models.ErrDraftStateUnchanged),
			http.StatusConflict, "pull request is already ready for review",
		},
		{
			"merge queue", fmt.Errorf("%w: %w", pullrequest.ErrGitHubActionFailed,
				models.ErrMergeQueueUnavailable),
			http.StatusConflict, "",
		},
		{
			"GitHub failed", fmt.Errorf("%w: %w", pullrequest.ErrGitHubActionFailed,
				errors.New("boom")), http.StatusBadGateway,
			"GitHub could not complete the pull request action",
		},
		{
			"store failed", errors.New("disk"), http.StatusInternalServerError,
			"failed to load notification",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h, actions := setupPullRequestActions(t)
			actions.EXPECT().SetDraft(gomock.Any(), "test-user-id", "id", false).
				Return("", tt.err)
			w := callPullRequestAction(h, (*Handler).handleReadyPullRequest, "id")
			require.Equal(t, tt.status, w.Code)
			var response helpers.ErrorResponse
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
			if tt.message != "" {
				require.Equal(t, tt.message, response.Error)
			}
		})
	}

	h, _ := setupPullRequestActions(t)
	h.prActions = nil
	require.Equal(t, http.StatusServiceUnavailable,
		callPullRequestAction(h, (*Handler).handleMergePullRequest, "id").Code)
	require.Equal(t, http.StatusBadRequest,
		callPullRequestAction(h, (*Handler).handleMergePullRequest, "").Code)
}
