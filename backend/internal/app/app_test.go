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

package app_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/octobud-hq/octobud/backend/internal/app"
	"github.com/octobud-hq/octobud/backend/internal/core/change"
	"github.com/octobud-hq/octobud/backend/internal/core/change/changetest"
	dbmocks "github.com/octobud-hq/octobud/backend/internal/db/mocks"
	githubmocks "github.com/octobud-hq/octobud/backend/internal/github/mocks"
)

func TestNewCoreRequiresAPublisher(t *testing.T) {
	require.PanicsWithValue(t,
		"app.NewCore: nil change.Publisher; pass change.Discard to publish nothing",
		func() { app.NewCore(nil, nil, nil, nil) })
	require.NotPanics(t, func() { app.NewCore(nil, nil, nil, change.Discard) })
}

func TestCoreWithoutGitHub(t *testing.T) {
	core := app.NewCore(nil, nil, nil, change.Discard)
	require.Nil(t, core.Sync)
	services := core.API()
	require.Nil(t, services.Sync, "no typed nil: the route reports sync unavailable")
	require.Nil(t, services.RateLimits)
	require.NotNil(t, services.PRLifecycle)
	require.NotNil(t, services.Notifications)
}

func TestCoreServicesPublishToThePublisher(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := dbmocks.NewMockStore(ctrl)
	changes := &changetest.Recorder{}
	core := app.NewCore(store, githubmocks.NewMockClient(ctrl), nil, changes)
	services := core.API()
	require.NotNil(t, services.Sync)
	require.NotNil(t, services.RateLimits)

	store.EXPECT().DeleteTag(gomock.Any(), "user", "tag").Return(nil)
	store.EXPECT().SetViewRepositoryDefault(gomock.Any(), "user", gomock.Any(), nil).Return(nil)
	require.NoError(t, services.Tags.DeleteTag(t.Context(), "user", "tag"))
	require.Equal(t, 1, changes.Take())

	store.EXPECT().DeleteRule(gomock.Any(), "user", "rule").Return(nil)
	require.NoError(t, services.Rules.DeleteRule(t.Context(), "user", "rule"))
	require.Equal(t, 1, changes.Take())
}
