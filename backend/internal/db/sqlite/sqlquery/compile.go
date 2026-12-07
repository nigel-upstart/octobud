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
	"strings"

	"github.com/octobud-hq/octobud/backend/internal/query"
)

// Compile translates a notification query into SQL fragments for the
// notifications table aliased as n: the query's filter, then its default
// filters, then the repository and notification restrictions.
func Compile(q query.NotificationQuery) (Query, error) {
	compiled, err := NewBuilder().Build(q.Filter)
	if err != nil {
		return Query{}, err
	}

	switch q.Defaults {
	case query.InboxDefaults:
		compiled = applyInboxDefaults(compiled)
	case query.MutedOnlyDefaults:
		compiled = applyMutedOnlyDefaults(compiled)
	case query.NoDefaults:
	}

	compiled = applyRepositoryFilter(compiled, q.RepositoryIDs)

	if q.NotificationID != 0 {
		compiled.Where = append(compiled.Where, "n.id = ?")
		compiled.Args = append(compiled.Args, q.NotificationID)
	}

	return compiled, nil
}

// applyInboxDefaults adds default inbox filters to a query
// (excludes archived, snoozed, muted, and filtered notifications)
func applyInboxDefaults(query Query) Query {
	defaultFilters := []string{
		"n.archived = 0",
		"(n.snoozed_until IS NULL OR n.snoozed_until <= " + sqliteNowFunc + ")",
		"n.muted = 0",
		"n.filtered = 0",
	}

	query.Where = append(query.Where, defaultFilters...)
	return query
}

// applyMutedOnlyDefaults adds default filters to exclude muted only
// (allows archived, snoozed, and filtered notifications)
func applyMutedOnlyDefaults(query Query) Query {
	query.Where = append(query.Where, "n.muted = 0")
	return query
}

// applyRepositoryFilter restricts a query to notifications belonging to the
// given repositories. Empty input is a no-op.
func applyRepositoryFilter(query Query, repositoryIDs []int64) Query {
	if len(repositoryIDs) == 0 {
		return query
	}

	placeholders := make([]string, len(repositoryIDs))
	for i, id := range repositoryIDs {
		placeholders[i] = "?"
		query.Args = append(query.Args, id)
	}

	query.Where = append(
		query.Where,
		"n.repository_id IN ("+strings.Join(placeholders, ", ")+")",
	)
	return query
}
