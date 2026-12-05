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
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/changes"
	"github.com/octobud-hq/octobud/backend/internal/core/pullrequest"
	pullrequestmocks "github.com/octobud-hq/octobud/backend/internal/core/pullrequest/mocks"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

func postLifecycle(h *Handler, body any) *httptest.ResponseRecorder {
	req := createRequest(http.MethodPost, "/notifications/pull-request-lifecycle", body)
	req = req.WithContext(helpers.ContextWithUserID(req.Context(), "user"))
	w := httptest.NewRecorder()
	h.handleRefreshPullRequestLifecycles(w, req)
	return w
}

// The handler signals a change only when the service saved one, and reports
// when to retry.
func TestHandleRefreshPullRequestLifecycles(t *testing.T) {
	ctrl := gomock.NewController(t)
	h, _, _, auth := setupTestHandler(ctrl)
	auth.EXPECT().GetUser(gomock.Any()).Return(&models.User{GithubUserID: "user"}, nil).AnyTimes()
	refresher := pullrequestmocks.NewMockLifecycleRefresher(ctrl)
	h.prLifecycle = refresher
	notifier := changes.New(time.Millisecond)
	signals, cancel := notifier.Subscribe()
	defer cancel()
	h.WithChanges(notifier)
	signaled := func() bool {
		select {
		case <-signals:
			return true
		case <-time.After(50 * time.Millisecond):
			return false
		}
	}
	merged := types.PullRequestLifecycle{State: "closed", Merged: true}

	refresher.EXPECT().Refresh(gomock.Any(), "user", []string{"11", "12"}).
		Return(pullrequest.LifecycleRefresh{
			Statuses: map[string]types.PullRequestLifecycle{"11": merged},
			Changed:  true,
		}, nil)
	w := postLifecycle(h, PullRequestLifecycleRequest{IDs: []string{"11", "12"}})
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"statuses":{"11":{"state":"closed","merged":true,"draft":false}}}`,
		w.Body.String())
	require.True(t, signaled(), "a persisted change tells clients to reconcile")

	refresher.EXPECT().Refresh(gomock.Any(), "user", []string{"11"}).
		Return(pullrequest.LifecycleRefresh{
			Statuses:   map[string]types.PullRequestLifecycle{"11": merged},
			RetryAfter: 1500 * time.Millisecond,
		}, nil)
	w = postLifecycle(h, PullRequestLifecycleRequest{IDs: []string{"11"}})
	require.Equal(t, http.StatusOK, w.Code)
	var response PullRequestLifecycleResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	require.Equal(t, int64(1500), response.RetryAfterMS)
	require.False(t, signaled(), "an unchanged refresh doesn't signal, so clients don't loop")
}

func TestHandleRefreshPullRequestLifecyclesErrors(t *testing.T) {
	ctrl := gomock.NewController(t)
	h, _, _, auth := setupTestHandler(ctrl)
	auth.EXPECT().GetUser(gomock.Any()).Return(&models.User{GithubUserID: "user"}, nil).AnyTimes()
	require.Equal(t, http.StatusServiceUnavailable,
		postLifecycle(h, PullRequestLifecycleRequest{IDs: []string{"11"}}).Code)

	refresher := pullrequestmocks.NewMockLifecycleRefresher(ctrl)
	h.prLifecycle = refresher
	for _, body := range []any{
		PullRequestLifecycleRequest{},
		PullRequestLifecycleRequest{IDs: make([]string, 31)},
		"not an object",
	} {
		require.Equal(t, http.StatusBadRequest, postLifecycle(h, body).Code)
	}

	refresher.EXPECT().Refresh(gomock.Any(), "user", []string{"11"}).
		Return(pullrequest.LifecycleRefresh{}, pullrequest.ErrGitHubUnavailable)
	require.Equal(t, http.StatusServiceUnavailable,
		postLifecycle(h, PullRequestLifecycleRequest{IDs: []string{"11"}}).Code)
}
