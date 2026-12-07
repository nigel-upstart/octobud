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

package user

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

func TestHandler_HandleDeleteAllGitHubData(t *testing.T) {
	for _, tt := range []struct {
		name   string
		err    error
		status int
	}{
		{"deletes the user's GitHub data", nil, http.StatusOK},
		{"failure returns 500", errors.New("disk"), http.StatusInternalServerError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			handler, auth := setupTestHandler(gomock.NewController(t))
			auth.EXPECT().GetUser(gomock.Any()).
				Return(&models.User{GithubUserID: "user-1"}, nil).AnyTimes()
			auth.EXPECT().DeleteAllGitHubData(gomock.Any(), "user-1").Return(tt.err)

			req := createRequest(http.MethodDelete, "/user/github-data", nil)
			req = req.WithContext(helpers.ContextWithUserID(req.Context(), "user-1"))
			w := httptest.NewRecorder()
			handler.HandleDeleteAllGitHubData(w, req)
			require.Equal(t, tt.status, w.Code)
			if tt.err == nil {
				require.JSONEq(t, `{"status":"success"}`, w.Body.String())
			}
		})
	}
}
