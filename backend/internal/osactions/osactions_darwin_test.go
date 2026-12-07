//go:build darwin

// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A GENERAL PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package osactions

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPlistForExecutable(t *testing.T) {
	for _, tc := range []struct {
		executable string
		want       string
	}{
		{"/Applications/Octobud.app/Contents/MacOS/octobud", "/Applications/Octobud.app/Contents/Info.plist"},
		{
			"/Users/test/Applications/Octobud Preview.app/Contents/MacOS/octobud",
			"/Users/test/Applications/Octobud Preview.app/Contents/Info.plist",
		},
		{"/Users/test/repos/octobud/bin/octobud", ""},
		{"/tmp/Contents/MacOS/octobud", ""},
		{"/tmp/Octobud.app/Contents/Resources/octobud", ""},
	} {
		t.Run(tc.executable, func(t *testing.T) {
			require.Equal(t, tc.want, plistForExecutable(tc.executable))
		})
	}
}
