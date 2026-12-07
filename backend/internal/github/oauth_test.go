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
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDeviceFlowClient(t *testing.T) {
	var forms []url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		form, err := url.ParseQuery(string(body))
		require.NoError(t, err)
		forms = append(forms, form)
		switch r.URL.Path {
		case "/device":
			_, _ = io.WriteString(w, `{"device_code":"dc","user_code":"UC","verification_uri":"https://github.com/login/device","expires_in":900,"interval":5}`)
		case "/token":
			_, _ = io.WriteString(w, `{"error":"authorization_pending"}`)
		default:
			http.Error(w, "nope", http.StatusTeapot)
		}
	}))
	defer server.Close()

	client := NewDeviceFlowClient()
	client.deviceCodeURL = server.URL + "/device"
	client.accessTokenURL = server.URL + "/token"

	code, err := client.RequestDeviceCode(context.Background(), "client", "notifications repo")
	require.NoError(t, err)
	require.Equal(t, "dc", code.DeviceCode)
	require.Equal(t, "UC", code.UserCode)
	require.Equal(t, 900, code.ExpiresIn)
	require.Equal(t, 5, code.Interval)
	require.Equal(t, "client", forms[0].Get("client_id"))
	require.Equal(t, "notifications repo", forms[0].Get("scope"))

	token, err := client.RequestAccessToken(context.Background(), "client", "dc")
	require.NoError(t, err)
	require.Equal(t, "authorization_pending", token.Error)
	require.Equal(t, "dc", forms[1].Get("device_code"))
	require.Equal(t, "urn:ietf:params:oauth:grant-type:device_code", forms[1].Get("grant_type"))

	client.deviceCodeURL = server.URL + "/missing"
	_, err = client.RequestDeviceCode(context.Background(), "client", "scope")
	require.ErrorContains(t, err, "GitHub returned status 418")
}

func TestTokenValidator(t *testing.T) {
	for _, tt := range []struct {
		name              string
		status            int
		body              string
		wantID, wantLogin string
		wantErr           string
	}{
		{name: "valid", status: http.StatusOK, body: `{"id":42,"login":"octocat"}`, wantID: "42", wantLogin: "octocat"},
		{name: "unauthorized", status: http.StatusUnauthorized, wantErr: "invalid token: unauthorized"},
		{name: "rate limited", status: http.StatusForbidden, body: "API rate limit exceeded", wantErr: "GitHub API rate limit exceeded"},
		{name: "forbidden", status: http.StatusForbidden, wantErr: "token does not have required permissions"},
		{name: "server error", status: http.StatusBadGateway, body: "bad", wantErr: "GitHub API returned status 502: bad"},
		{name: "missing login", status: http.StatusOK, body: `{"id":42}`, wantErr: "GitHub response missing username"},
		{name: "missing id", status: http.StatusOK, body: `{"login":"octocat"}`, wantErr: "GitHub response missing user ID"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, "Bearer secret", r.Header.Get("Authorization"))
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()

			validator := NewTokenValidator()
			validator.userURL = server.URL
			id, login, err := validator.ValidateToken(context.Background(), "secret")
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.wantID, id)
			require.Equal(t, tt.wantLogin, login)
		})
	}
}
