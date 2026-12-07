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

// Package change is the application's port for telling connected clients
// that data they display changed.
//
// Application services and jobs publish after a write that changed data
// (notifications, tags, views, rules, the global mute), so clients can
// reconcile instead of polling. Reads never publish. The change stream
// (internal/changes) implements Publisher and coalesces bursts.
package change

// Publisher is told when persisted data changed. Changed must not block and
// must be safe for concurrent use; signals carry no payload, because clients
// re-read whatever they display.
type Publisher interface {
	Changed()
}

// Discard is a Publisher that ignores changes. Services use it until a
// publisher is configured.
var Discard Publisher = discard{}

type discard struct{}

func (discard) Changed() {}

// Or returns p, or Discard if p is nil.
func Or(p Publisher) Publisher {
	if p == nil {
		return Discard
	}
	return p
}
