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
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/core/timeline"
	timelinemocks "github.com/octobud-hq/octobud/backend/internal/core/timeline/mocks"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

func setupTimelineHandler(t *testing.T) (*Handler, *timelinemocks.MockTimelineService) {
	ctrl := gomock.NewController(t)
	h, _, _, auth := setupTestHandler(ctrl)
	auth.EXPECT().GetUser(gomock.Any()).
		Return(&models.User{GithubUserID: "test-user-id"}, nil).AnyTimes()
	svc := timelinemocks.NewMockTimelineService(ctrl)
	h.timeline = svc
	return h, svc
}

func getThread(
	h *Handler,
	handler func(*Handler, http.ResponseWriter, *http.Request),
	target string,
) *httptest.ResponseRecorder {
	req := createRequest(http.MethodGet, target, nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("githubID", "12345")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req = req.WithContext(helpers.ContextWithUserID(req.Context(), "test-user-id"))
	w := httptest.NewRecorder()
	handler(h, w, req)
	return w
}

func TestHandleGetNotificationTimeline(t *testing.T) {
	h, svc := setupTimelineHandler(t)
	created := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	// Paging is clamped: per_page at most 100, both at least 1.
	svc.EXPECT().NotificationTimeline(gomock.Any(), "test-user-id", "12345", 100, 1).
		Return(&models.TimelineResult{
			Items: []models.TimelineItem{{
				Event: "commented", ID: 7, Body: "hi", AuthorLogin: "alice", CreatedAt: &created,
				LabelName: "bug", LabelColor: "red",
			}},
			Total: 1, Page: 1, PerPage: 100, HasMore: true,
		}, nil)
	w := getThread(h, (*Handler).handleGetNotificationTimeline,
		"/notifications/12345/timeline?per_page=500&page=0")
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"items":[{"type":"commented","id":7,"body":"hi",
		"author":{"login":"alice","avatarUrl":""},"createdAt":"2025-01-02T03:04:05Z",
		"htmlUrl":"","label":{"name":"bug","color":"red"}}],
		"total":1,"page":1,"perPage":100,"hasMore":true}`, w.Body.String())

	svc.EXPECT().NotificationTimeline(gomock.Any(), "test-user-id", "12345", 5, 1).
		Return(&models.TimelineResult{Items: []models.TimelineItem{}, Page: 1, PerPage: 5}, nil)
	w = getThread(h, (*Handler).handleGetNotificationTimeline, "/notifications/12345/timeline")
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"items":[],"total":0,"page":1,"perPage":5,"hasMore":false}`,
		w.Body.String())
}

func TestTimelineErrors(t *testing.T) {
	for _, tt := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{
			"not found", fmt.Errorf("%w: %w", timeline.ErrLoadNotification, models.ErrNotFound),
			http.StatusNotFound, "notification not found",
		},
		{
			"load failed", fmt.Errorf("%w: disk", timeline.ErrLoadNotification),
			http.StatusInternalServerError, "failed to fetch notification",
		},
		{
			"invalid subject", fmt.Errorf("%w: no number", timeline.ErrInvalidSubject),
			http.StatusBadRequest, "invalid notification subject",
		},
		{
			"no GitHub", timeline.ErrGitHubUnavailable,
			http.StatusInternalServerError, "GitHub client not configured",
		},
		{
			"forbidden", fmt.Errorf("%w: status 403", timeline.ErrForbidden),
			http.StatusForbidden, "permission denied to fetch %s",
		},
		{
			"GitHub failed", errors.New("API rate limit exceeded"),
			http.StatusInternalServerError, "failed to fetch %s",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h, svc := setupTimelineHandler(t)
			svc.EXPECT().NotificationTimeline(gomock.Any(), "test-user-id", "12345", 5, 1).
				Return(nil, tt.err)
			svc.EXPECT().ReviewComments(gomock.Any(), "test-user-id", "12345").Return(nil, tt.err)
			svc.EXPECT().CommitAuthors(gomock.Any(), "test-user-id", "12345").Return(nil, tt.err)
			for what, handler := range map[string]func(*Handler, http.ResponseWriter, *http.Request){
				"timeline":        (*Handler).handleGetNotificationTimeline,
				"review comments": (*Handler).handleGetReviewComments,
				"PR commits":      (*Handler).handleGetPRCommits,
			} {
				w := getThread(h, handler, "/notifications/12345/x")
				require.Equal(t, tt.status, w.Code, what)
				var response helpers.ErrorResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
				message := tt.message
				if tt.name == "forbidden" || tt.name == "GitHub failed" {
					message = fmt.Sprintf(tt.message, what)
				}
				require.Equal(t, message, response.Error, what)
			}
		})
	}
}

func TestHandleGetReviewComments(t *testing.T) {
	h, svc := setupTimelineHandler(t)
	created := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	svc.EXPECT().ReviewComments(gomock.Any(), "test-user-id", "12345").
		Return(map[string][]models.ReviewComment{"100": {{
			ID: "1", Body: "parent", Path: "file.go", DiffHunk: "@@", AuthorLogin: "alice",
			AuthorAvatarURL: "a.png", CreatedAt: &created, HTMLURL: "u1",
			Replies: []models.ReviewComment{{
				ID: "2", Body: "reply", Path: "file.go",
				Outdated: true, AuthorLogin: "bob", HTMLURL: "u2",
			}},
		}}}, nil)
	w := getThread(h, (*Handler).handleGetReviewComments, "/notifications/12345/review-comments")
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"reviewComments":{"100":[{"id":"1","body":"parent","path":"file.go",
		"diffHunk":"@@","outdated":false,"author":{"login":"alice","avatarUrl":"a.png"},
		"createdAt":"2025-01-02T03:04:05Z","htmlUrl":"u1",
		"replies":[{"id":"2","body":"reply","path":"file.go","outdated":true,
			"author":{"login":"bob","avatarUrl":""},"htmlUrl":"u2"}]}]}}`, w.Body.String())

	svc.EXPECT().ReviewComments(gomock.Any(), "test-user-id", "12345").
		Return(map[string][]models.ReviewComment{}, nil)
	w = getThread(h, (*Handler).handleGetReviewComments, "/notifications/12345/review-comments")
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"reviewComments":{}}`, w.Body.String())
}

func TestHandleGetPRCommits(t *testing.T) {
	h, svc := setupTimelineHandler(t)
	svc.EXPECT().CommitAuthors(gomock.Any(), "test-user-id", "12345").
		Return(map[string]models.CommitAuthor{
			"abc1234": {Login: "alice", AvatarURL: "https://avatars.githubusercontent.com/u/1"},
		}, nil)
	w := getThread(h, (*Handler).handleGetPRCommits, "/notifications/12345/pr-commits")
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"commits":{"abc1234":{"login":"alice",
		"avatarUrl":"https://avatars.githubusercontent.com/u/1"}}}`, w.Body.String())

	svc.EXPECT().CommitAuthors(gomock.Any(), "test-user-id", "12345").
		Return(map[string]models.CommitAuthor{}, nil)
	w = getThread(h, (*Handler).handleGetPRCommits, "/notifications/12345/pr-commits")
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"commits":{}}`, w.Body.String())
}

func TestThreadHandlersWithoutService(t *testing.T) {
	h, _ := setupTimelineHandler(t)
	h.timeline = nil
	for _, handler := range []func(*Handler, http.ResponseWriter, *http.Request){
		(*Handler).handleGetNotificationTimeline,
		(*Handler).handleGetReviewComments,
		(*Handler).handleGetPRCommits,
	} {
		require.Equal(t, http.StatusInternalServerError,
			getThread(h, handler, "/notifications/12345/x").Code)
	}
}
