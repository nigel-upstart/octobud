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

package parse

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// UpdatedFilter compares the age of a GitHub notification's update timestamp.
type UpdatedFilter struct {
	Older bool
	age   time.Duration
}

// ParseUpdatedFilter parses one updated: value, such as >30m or <7d.
func ParseUpdatedFilter(value string) (UpdatedFilter, error) {
	value = strings.TrimSpace(value)
	invalid := func() (UpdatedFilter, error) {
		return UpdatedFilter{}, fmt.Errorf(
			"invalid updated: value %q; use < or > followed by a positive whole number and m, h, or d (e.g. >30m)",
			value,
		)
	}

	if len(value) < 3 || (value[0] != '<' && value[0] != '>') {
		return invalid()
	}

	var unit time.Duration
	switch value[len(value)-1] {
	case 'm':
		unit = time.Minute
	case 'h':
		unit = time.Hour
	case 'd':
		unit = 24 * time.Hour
	default:
		return invalid()
	}

	amount, err := strconv.ParseUint(value[1:len(value)-1], 10, 64)
	if err != nil || amount == 0 || amount > uint64(math.MaxInt64/unit) {
		return invalid()
	}
	return UpdatedFilter{Older: value[0] == '>', age: time.Duration(amount) * unit}, nil
}

// Cutoff returns the timestamp to compare against, at SQLite's storage precision.
func (f UpdatedFilter) Cutoff(now time.Time) time.Time {
	return now.UTC().Truncate(time.Second).Add(-f.age)
}
