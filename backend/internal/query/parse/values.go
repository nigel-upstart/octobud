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
	"errors"
	"fmt"
	"strings"
)

// Errors for field values that don't parse.
var (
	ErrInvalidBooleanValue = errors.New("invalid boolean value")
	ErrInvalidMergedValue  = errors.New("invalid value for merged field")
)

// ParseBool parses a boolean field value: true, yes or 1, or false, no or 0,
// ignoring case and surrounding space.
func ParseBool(value string) (bool, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "true", "yes", "1":
		return true, nil
	case "false", "no", "0":
		return false, nil
	default:
		return false, errors.Join(ErrInvalidBooleanValue, fmt.Errorf("value: %s", value))
	}
}

// ParseMerged parses a merged: value, a boolean or "merged"/"unmerged".
func ParseMerged(value string) (bool, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "merged":
		return true, nil
	case "unmerged":
		return false, nil
	}
	merged, err := ParseBool(value)
	if err != nil {
		return false, errors.Join(ErrInvalidMergedValue, fmt.Errorf("value: %s", value))
	}
	return merged, nil
}
