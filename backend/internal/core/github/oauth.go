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
	"fmt"

	"github.com/octobud-hq/octobud/backend/internal/github/types"
)

// OAuthClientID is the OAuth client ID for Octobud - this is public and safe to embed
const OAuthClientID = "Ov23ct48TupzSLIkHEzO"

// oauthScope is the scope requested by the device flow.
const oauthScope = "notifications repo"

// Error definitions.
var (
	ErrAuthorizationPending = errors.New("authorization_pending")
	ErrSlowDown             = errors.New("slow_down")
	ErrExpiredToken         = errors.New("expired_token")
	ErrAccessDenied         = errors.New("access_denied")
)

// OAuthClient runs GitHub's OAuth Device Flow for Octobud's OAuth app. The
// HTTP requests go through a DeviceFlowClient port.
type OAuthClient struct {
	flow     DeviceFlowClient
	clientID string
}

// NewOAuthClient creates a new OAuth client that sends requests through flow.
func NewOAuthClient(flow DeviceFlowClient) *OAuthClient {
	return &OAuthClient{
		flow:     flow,
		clientID: OAuthClientID,
	}
}

// RequestDeviceCode initiates the Device Flow by requesting a device code
func (c *OAuthClient) RequestDeviceCode(ctx context.Context) (*types.DeviceCodeResponse, error) {
	return c.flow.RequestDeviceCode(ctx, c.clientID, oauthScope)
}

// PollForAccessToken polls GitHub for the access token after user authorizes
// Returns the access token, or an error indicating the current state
func (c *OAuthClient) PollForAccessToken(
	ctx context.Context,
	deviceCode string,
) (*types.AccessTokenResponse, error) {
	tokenResp, err := c.flow.RequestAccessToken(ctx, c.clientID, deviceCode)
	if err != nil {
		return nil, err
	}

	// Check for error responses
	switch tokenResp.Error {
	case "authorization_pending":
		return nil, ErrAuthorizationPending
	case "slow_down":
		return nil, ErrSlowDown
	case "expired_token":
		return nil, ErrExpiredToken
	case "access_denied":
		return nil, ErrAccessDenied
	case "":
		// Success - we have a token
		if tokenResp.AccessToken == "" {
			return nil, errors.New("received empty access token")
		}
		return tokenResp, nil
	default:
		return nil, fmt.Errorf("OAuth error: %s", tokenResp.Error)
	}
}
