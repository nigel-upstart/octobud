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

package change_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/core/change"
	"github.com/octobud-hq/octobud/backend/internal/core/change/changetest"
)

func TestOr(t *testing.T) {
	require.Equal(t, change.Discard, change.Or(nil), "services without a publisher discard")
	require.NotPanics(t, change.Or(nil).Changed)

	recorder := &changetest.Recorder{}
	change.Or(recorder).Changed()
	require.Equal(t, 1, recorder.Count())
	require.Equal(t, 1, recorder.Take())
	require.Zero(t, recorder.Count())
}
