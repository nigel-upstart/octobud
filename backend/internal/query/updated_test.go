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

package query

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpdatedQueryValidation(t *testing.T) {
	valid := []string{
		"updated:>30m",
		"updated:<2h",
		"UPDATED:>7d",
		"updated: <30m",
		`updated:">30m"`,
		"in:inbox (updated:>2h OR -updated:<30m,<7d)",
	}
	for _, input := range valid {
		t.Run(input, func(t *testing.T) {
			_, err := BuildQuery(input, 50, 0)
			require.NoError(t, err)
		})
	}

	invalid := []string{
		"updated:",
		"updated:30m",
		"updated:>",
		"updated:>0m",
		"updated:>1.5h",
		"updated:>-30m",
		"updated:>1w",
		"updated:>1h30m",
		"updated:<30m-ago",
		"updated:>=30m",
		"updated:>106752d",
		"updated:>999999999999999999999d",
		"updated:>30m,invalid",
		"updated:>30m,",
		"title:>30m",
		">30m",
	}
	for _, input := range invalid {
		t.Run(input, func(t *testing.T) {
			_, err := ParseAndValidate(input)
			require.Error(t, err)
		})
	}
}
