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

package xcrypto

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type recordingKeychain struct {
	calls [][2]string
}

func (k *recordingKeychain) StoreToken(service, account, _ string) error {
	k.calls = append(k.calls, [2]string{service, account})
	return nil
}

func (k *recordingKeychain) GetToken(service, account string) (string, error) {
	k.calls = append(k.calls, [2]string{service, account})
	return "test-token", nil
}

func (k *recordingKeychain) DeleteToken(service, account string) error {
	k.calls = append(k.calls, [2]string{service, account})
	return nil
}

func (k *recordingKeychain) TokenExists(service, account string) (bool, error) {
	k.calls = append(k.calls, [2]string{service, account})
	return true, nil
}

func TestWithKeychainService(t *testing.T) {
	raw := &recordingKeychain{}
	require.Same(t, raw, WithKeychainService(raw, ""))
	require.Nil(t, WithKeychainService(nil, "io.octobud.preview"))

	preview := WithKeychainService(raw, "io.octobud.preview")
	const service = "io.octobud"
	const account = "github_test-user"
	require.NoError(t, preview.StoreToken(service, account, "test-token"))
	token, err := preview.GetToken(service, account)
	require.NoError(t, err)
	require.Equal(t, "test-token", token)
	exists, err := preview.TokenExists(service, account)
	require.NoError(t, err)
	require.True(t, exists)
	require.NoError(t, preview.DeleteToken(service, account))

	require.Len(t, raw.calls, 4)
	for _, call := range raw.calls {
		require.Equal(t, [2]string{"io.octobud.preview", account}, call)
	}
}
