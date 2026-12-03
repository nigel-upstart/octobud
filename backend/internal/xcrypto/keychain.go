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

// Package xcrypto provides encryption utilities for sensitive data storage.
package xcrypto

// Keychain provides an interface for storing and retrieving tokens securely.
// On macOS, this uses the system keychain. On other platforms, it falls back
// to encrypted storage in SQLite.
type Keychain interface {
	// StoreToken stores a token in the keychain using the given service and account.
	StoreToken(service, account, token string) error

	// GetToken retrieves a token from the keychain using the given service and account.
	GetToken(service, account string) (string, error)

	// DeleteToken removes a token from the keychain using the given service and account.
	DeleteToken(service, account string) error

	// TokenExists checks if a token exists in the keychain for the given service and account.
	TokenExists(service, account string) (bool, error)
}

// WithKeychainService directs a keychain client to a separate service namespace.
// An empty override preserves the default service supplied by the caller.
func WithKeychainService(keychain Keychain, service string) Keychain {
	if keychain == nil || service == "" {
		return keychain
	}
	return &keychainWithService{keychain: keychain, service: service}
}

type keychainWithService struct {
	keychain Keychain
	service  string
}

func (k *keychainWithService) StoreToken(_, account, token string) error {
	return k.keychain.StoreToken(k.service, account, token)
}

func (k *keychainWithService) GetToken(_, account string) (string, error) {
	return k.keychain.GetToken(k.service, account)
}

func (k *keychainWithService) DeleteToken(_, account string) error {
	return k.keychain.DeleteToken(k.service, account)
}

func (k *keychainWithService) TokenExists(_, account string) (bool, error) {
	return k.keychain.TokenExists(k.service, account)
}

// GetKeychainAccount returns the keychain account name for a GitHub username.
// This namespaces tokens by username to support future multi-account profiles.
func GetKeychainAccount(username string) string {
	return "github_" + username
}
