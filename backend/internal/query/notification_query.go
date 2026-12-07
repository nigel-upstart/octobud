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
	"slices"
	"strings"

	"github.com/octobud-hq/octobud/backend/internal/query/parse"
)

// Defaults are the lifecycle filters a query gets unless it handles them itself.
type Defaults int

const (
	// NoDefaults applies no lifecycle filters: the query uses in: or asks for muted.
	NoDefaults Defaults = iota
	// InboxDefaults exclude archived, actively snoozed, muted and filtered notifications.
	InboxDefaults
	// MutedOnlyDefaults exclude muted notifications.
	MutedOnlyDefaults
)

// NotificationQuery is a parsed and validated notification query, ready for a
// store to run. Stores translate it into their own query language.
type NotificationQuery struct {
	// Filter is the query's syntax tree; nil matches every notification.
	Filter Node
	// Defaults are the lifecycle filters added to Filter.
	Defaults Defaults
	// RepositoryIDs, when non-empty, restricts results to these repositories.
	RepositoryIDs []int64
	// NotificationID, when non-zero, restricts results to that notification.
	NotificationID int64
	Limit          int32
	Offset         int32
	// IncludeSubject asks for each notification's raw subject.
	IncludeSubject bool
}

// ApplyRepositoryFilter restricts a query to notifications belonging to the given repositories.
// It is applied after the query language is compiled so the list UI can scope any view or
// query to a set of repositories without changing the query text. Empty input is a no-op.
func ApplyRepositoryFilter(query NotificationQuery, repositoryIDs []int64) NotificationQuery {
	if len(repositoryIDs) == 0 {
		return query
	}
	query.RepositoryIDs = slices.Clone(repositoryIDs)
	return query
}

// checkValues reports field values that parse and validate but that no store
// can run (the validator doesn't check merged: and draft: values).
func checkValues(node Node) error {
	switch n := node.(type) {
	case *parse.BinaryExpr:
		if err := checkValues(n.Left); err != nil {
			return err
		}
		return checkValues(n.Right)
	case *parse.NotExpr:
		return checkValues(n.Expr)
	case *parse.ParenExpr:
		return checkValues(n.Expr)
	case *parse.Term:
		for _, value := range n.Values {
			var err error
			switch strings.ToLower(strings.TrimSpace(n.Field)) {
			case "merged":
				_, err = parse.ParseMerged(value)
			case "draft":
				_, err = parse.ParseBool(value)
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}
