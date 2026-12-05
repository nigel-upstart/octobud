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

package github

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/github/types"
)

type fakeDeviceFlow struct {
	clientID, scope, deviceCode string
	token                       *types.AccessTokenResponse
	err                         error
}

func (f *fakeDeviceFlow) RequestDeviceCode(
	_ context.Context,
	clientID, scope string,
) (*types.DeviceCodeResponse, error) {
	f.clientID, f.scope = clientID, scope
	return &types.DeviceCodeResponse{DeviceCode: "dc", UserCode: "UC"}, f.err
}

func (f *fakeDeviceFlow) RequestAccessToken(
	_ context.Context,
	clientID, deviceCode string,
) (*types.AccessTokenResponse, error) {
	f.clientID, f.deviceCode = clientID, deviceCode
	return f.token, f.err
}

func TestOAuthClientRequestDeviceCode(t *testing.T) {
	flow := &fakeDeviceFlow{}
	code, err := NewOAuthClient(flow).RequestDeviceCode(context.Background())
	require.NoError(t, err)
	require.Equal(t, "UC", code.UserCode)
	require.Equal(t, OAuthClientID, flow.clientID)
	require.Equal(t, "notifications repo", flow.scope)
}

func TestOAuthClientPollForAccessToken(t *testing.T) {
	transport := errors.New("connection reset")
	for _, tt := range []struct {
		name    string
		token   *types.AccessTokenResponse
		err     error
		wantErr error
		wantMsg string
	}{
		{name: "pending", token: &types.AccessTokenResponse{Error: "authorization_pending"}, wantErr: ErrAuthorizationPending},
		{name: "slow down", token: &types.AccessTokenResponse{Error: "slow_down"}, wantErr: ErrSlowDown},
		{name: "expired", token: &types.AccessTokenResponse{Error: "expired_token"}, wantErr: ErrExpiredToken},
		{name: "denied", token: &types.AccessTokenResponse{Error: "access_denied"}, wantErr: ErrAccessDenied},
		{name: "unknown", token: &types.AccessTokenResponse{Error: "bad"}, wantMsg: "OAuth error: bad"},
		{name: "empty token", token: &types.AccessTokenResponse{}, wantMsg: "received empty access token"},
		{name: "transport", err: transport, wantErr: transport},
		{name: "complete", token: &types.AccessTokenResponse{AccessToken: "gho_x"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			flow := &fakeDeviceFlow{token: tt.token, err: tt.err}
			got, err := NewOAuthClient(flow).PollForAccessToken(context.Background(), "dc")
			require.Equal(t, "dc", flow.deviceCode)
			switch {
			case tt.wantErr != nil:
				require.ErrorIs(t, err, tt.wantErr)
			case tt.wantMsg != "":
				require.EqualError(t, err, tt.wantMsg)
			default:
				require.NoError(t, err)
				require.Equal(t, "gho_x", got.AccessToken)
			}
		})
	}
}
