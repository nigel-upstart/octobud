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
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/octobud-hq/octobud/backend/internal/github/types"
)

const (
	githubDeviceCodeURL  = "https://github.com/login/device/code"
	githubAccessTokenURL = "https://github.com/login/oauth/access_token"
	githubUserURL        = "https://api.github.com/user"
)

// DeviceFlowClient sends GitHub's OAuth device-flow requests. It implements the
// core/github DeviceFlowClient port.
type DeviceFlowClient struct {
	httpClient     *http.Client
	deviceCodeURL  string
	accessTokenURL string
}

// NewDeviceFlowClient creates a device-flow client for github.com.
func NewDeviceFlowClient() *DeviceFlowClient {
	return &DeviceFlowClient{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		deviceCodeURL:  githubDeviceCodeURL,
		accessTokenURL: githubAccessTokenURL,
	}
}

// RequestDeviceCode initiates the Device Flow by requesting a device code.
func (c *DeviceFlowClient) RequestDeviceCode(
	ctx context.Context,
	clientID, scope string,
) (*types.DeviceCodeResponse, error) {
	data := url.Values{}
	data.Set("client_id", clientID)
	data.Set("scope", scope)

	resp, err := c.postForm(ctx, c.deviceCodeURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to request device code: %w", err)
	}
	defer func() {
		//nolint:errcheck // Read-only response body.
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub returned status %d: %s", resp.StatusCode, string(body))
	}

	var deviceCode types.DeviceCodeResponse
	if err := json.Unmarshal(body, &deviceCode); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &deviceCode, nil
}

// RequestAccessToken asks GitHub for the access token of an authorized device
// code. GitHub reports pending, denied, and expired authorizations in the
// response's Error field, which is returned as-is.
func (c *DeviceFlowClient) RequestAccessToken(
	ctx context.Context,
	clientID, deviceCode string,
) (*types.AccessTokenResponse, error) {
	data := url.Values{}
	data.Set("client_id", clientID)
	data.Set("device_code", deviceCode)
	data.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")

	resp, err := c.postForm(ctx, c.accessTokenURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to poll for token: %w", err)
	}
	defer func() {
		//nolint:errcheck // Read-only response body.
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var tokenResp types.AccessTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &tokenResp, nil
}

func (c *DeviceFlowClient) postForm(
	ctx context.Context,
	endpoint string,
	data url.Values,
) (*http.Response, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	return c.httpClient.Do(req)
}

// TokenValidator checks tokens against GitHub's /user endpoint. It implements
// the core/github TokenValidator port.
type TokenValidator struct {
	httpClient *http.Client
	userURL    string
}

// NewTokenValidator creates a validator for api.github.com.
func NewTokenValidator() *TokenValidator {
	return &TokenValidator{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		userURL: githubUserURL,
	}
}

// ValidateToken validates a GitHub token and returns the user ID and username.
func (v *TokenValidator) ValidateToken(
	ctx context.Context,
	token string,
) (userID, username string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.userURL, http.NoBody)
	if err != nil {
		return "", "", err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("failed to connect to GitHub: %w", err)
	}
	defer func() {
		//nolint:errcheck // Read-only response body.
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized {
		return "", "", fmt.Errorf("invalid token: unauthorized")
	}

	if resp.StatusCode == http.StatusForbidden {
		// Check for rate limiting
		if strings.Contains(string(body), "rate limit") {
			return "", "", fmt.Errorf("GitHub API rate limit exceeded")
		}
		return "", "", fmt.Errorf("token does not have required permissions")
	}

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf(
			"GitHub API returned status %d: %s",
			resp.StatusCode,
			string(body),
		)
	}

	// Parse response to get user info
	var userResponse struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
	}
	if err := json.Unmarshal(body, &userResponse); err != nil {
		return "", "", fmt.Errorf("failed to parse GitHub response: %w", err)
	}

	if userResponse.Login == "" {
		return "", "", fmt.Errorf("GitHub response missing username")
	}

	if userResponse.ID == 0 {
		return "", "", fmt.Errorf("GitHub response missing user ID")
	}

	return strconv.FormatInt(userResponse.ID, 10), userResponse.Login, nil
}
