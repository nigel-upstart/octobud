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

import "strings"

// MaskToken returns a masked version of a token for display purposes.
func MaskToken(token string) string {
	if token == "" {
		return ""
	}

	// Handle GitHub PAT formats
	if strings.HasPrefix(token, "ghp_") && len(token) > 8 {
		return "ghp_****" + token[len(token)-4:]
	}
	if strings.HasPrefix(token, "github_pat_") && len(token) > 15 {
		return "github_pat_****" + token[len(token)-4:]
	}

	// Generic masking for other tokens
	if len(token) <= 8 {
		return "****"
	}
	return token[:4] + "****" + token[len(token)-4:]
}
