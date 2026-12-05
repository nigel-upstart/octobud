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

// Package api provides the API handling logic for the service.
package models

import (
	"testing"
)

// The TUI derives slugs with its own copy of these rules
// (clients/tui/internal/tui/saveview_test.go has the same table); keep them in sync.
func TestSlugify(t *testing.T) {
	for _, tc := range []struct{ name, slug string }{
		{"", ""},
		{"   ", ""},
		{"Inbox", "inbox"},
		{"  My Reviews  ", "my-reviews"},
		{"Team: Platform / Infra", "team-platform-infra"},
		{"a--b__c", "a-b-c"},
		{"--edge--", "edge"},
		{"PRs 2024 Q3", "prs-2024-q3"},
		{"Café Résumé", "caf-r-sum"},
		{"修正🌿", ""},
		{"tabs\tand\nnewlines", "tabs-and-newlines"},
		{"KELVIN \u212a", "kelvin-k"},
		{"already-a-slug", "already-a-slug"},
		{"!!!", ""},
	} {
		if got := Slugify(tc.name); got != tc.slug {
			t.Errorf("Slugify(%q) = %q, want %q", tc.name, got, tc.slug)
		}
	}
}
