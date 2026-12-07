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

	githubinterfaces "github.com/octobud-hq/octobud/backend/internal/github/interfaces"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
)

// Ports the GitHub token services depend on. Adapters implement them:
// internal/github for GitHub HTTP calls and internal/xcrypto for encryption and
// the OS keychain. cmd/octobud wires them together.

// ClientAuthenticator is the part of the GitHub client the token manager
// configures: the token it sends and the observer of token health.
type ClientAuthenticator interface {
	SetToken(ctx context.Context, token string) error
	SetTokenObserver(observer githubinterfaces.TokenObserverFunc)
}

// TokenValidator checks a token with GitHub and returns the identity it
// belongs to. Errors describe why the token was rejected.
type TokenValidator interface {
	ValidateToken(ctx context.Context, token string) (userID, username string, err error)
}

// TokenCipher encrypts tokens stored in SQLite (the fallback when the OS
// keychain is unavailable).
type TokenCipher interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(ciphertext string) (string, error)
}

// Keychain stores tokens in the OS keychain under a service and account.
type Keychain interface {
	StoreToken(service, account, token string) error
	GetToken(service, account string) (string, error)
	DeleteToken(service, account string) error
}

// DeviceFlowClient performs the HTTP requests of GitHub's OAuth device flow.
// RequestAccessToken returns GitHub's response as-is, including OAuth error
// codes; OAuthClient interprets them.
type DeviceFlowClient interface {
	RequestDeviceCode(ctx context.Context, clientID, scope string) (*types.DeviceCodeResponse, error)
	RequestAccessToken(
		ctx context.Context,
		clientID, deviceCode string,
	) (*types.AccessTokenResponse, error)
}

// ClientFactory returns a new, unauthenticated GitHub client.
type ClientFactory func() githubinterfaces.Client

// keychainService is the default keychain service for GitHub tokens.
const keychainService = "io.octobud"

// keychainAccount returns the keychain account name for a GitHub username.
// This namespaces tokens by username to support future multi-account profiles.
func keychainAccount(username string) string {
	return "github_" + username
}
