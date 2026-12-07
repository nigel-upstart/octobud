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

// Package changetest provides a change.Publisher for tests.
package changetest

import "sync/atomic"

// Recorder counts published changes. The zero value is ready to use and
// safe for concurrent use.
type Recorder struct {
	n atomic.Int64
}

// Changed records a change.
func (r *Recorder) Changed() { r.n.Add(1) }

// Count returns how many changes were published.
func (r *Recorder) Count() int { return int(r.n.Load()) }

// Take returns how many changes were published since the last Take and
// resets the count.
func (r *Recorder) Take() int { return int(r.n.Swap(0)) }
