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

package sqlquery

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/query"
	"github.com/octobud-hq/octobud/backend/internal/query/parse"
)

func TestApplyRepositoryFilter(t *testing.T) {
	t.Run("no repository IDs leaves query untouched", func(t *testing.T) {
		q := Query{Where: []string{"n.is_read = 0"}, Args: []interface{}{}}
		got := applyRepositoryFilter(q, nil)
		require.Equal(t, []string{"n.is_read = 0"}, got.Where)
		require.Empty(t, got.Args)
	})

	t.Run("appends IN clause and args after existing conditions", func(t *testing.T) {
		q := Query{
			Where: []string{"r.full_name LIKE ?"},
			Args:  []interface{}{"%cli%"},
		}
		got := applyRepositoryFilter(q, []int64{7, 42})
		require.Equal(t, []string{"r.full_name LIKE ?", "n.repository_id IN (?, ?)"}, got.Where)
		require.Equal(t, []interface{}{"%cli%", int64(7), int64(42)}, got.Args)
	})

	t.Run("does not mutate the caller's slices", func(t *testing.T) {
		where := make([]string, 0, 4)
		where = append(where, "n.muted = 0")
		args := make([]interface{}, 0, 4)
		q := Query{Where: where, Args: args}
		_ = applyRepositoryFilter(q, []int64{1})
		require.Equal(t, []string{"n.muted = 0"}, where)
		require.Empty(t, args)
	})
}

func TestCompile(t *testing.T) {
	t.Run("filter, defaults, repositories, then notification", func(t *testing.T) {
		q, err := query.BuildQuery("repo:cli", 10, 0)
		require.NoError(t, err)
		require.Equal(t, query.MutedOnlyDefaults, q.Defaults)
		q = query.ApplyRepositoryFilter(q, []int64{7})
		q.NotificationID = 3

		got, err := Compile(q)
		require.NoError(t, err)
		require.Equal(t, []string{
			"r.full_name LIKE ?", "n.muted = 0", "n.repository_id IN (?)", "n.id = ?",
		}, got.Where)
		require.Equal(t, []interface{}{"%cli%", int64(7), int64(3)}, got.Args)
		require.Equal(t, []string{"LEFT JOIN repositories r ON r.id = n.repository_id"}, got.Joins)
	})

	t.Run("empty query gets the inbox defaults", func(t *testing.T) {
		q, err := query.BuildQuery("", 10, 0)
		require.NoError(t, err)
		got, err := Compile(q)
		require.NoError(t, err)
		require.Equal(t, []string{
			"n.archived = 0",
			"(n.snoozed_until IS NULL OR n.snoozed_until <= strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))",
			"n.muted = 0",
			"n.filtered = 0",
		}, got.Where)
		require.Empty(t, got.Args)
	})

	t.Run("in: queries get no defaults", func(t *testing.T) {
		q, err := query.BuildQuery("in:anywhere", 10, 0)
		require.NoError(t, err)
		got, err := Compile(q)
		require.NoError(t, err)
		require.Equal(t, []string{"1"}, got.Where)
	})

	t.Run("builder errors surface", func(t *testing.T) {
		_, err := Compile(query.NotificationQuery{
			Filter: &parse.Term{Field: "merged", Values: []string{"maybe"}},
		})
		require.ErrorIs(t, err, parse.ErrInvalidMergedValue)
	})
}
