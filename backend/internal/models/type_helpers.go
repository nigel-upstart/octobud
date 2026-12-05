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

// Package models provides type helpers for the models package.
package models

import (
	"strings"
	"time"

	"github.com/octobud-hq/octobud/backend/internal/db"
)

// NullStringPtr converts db.NullString to *string
func NullStringPtr(value db.NullString) *string {
	if !value.Valid {
		return nil
	}
	v := value.String
	return &v
}

// NullInt64Ptr converts db.NullInt64 to *int64
func NullInt64Ptr(value db.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	v := value.Int64
	return &v
}

// NullInt32ToInt64Ptr converts db.NullInt32 to *int64 (converting int32 to int64)
func NullInt32ToInt64Ptr(value db.NullInt32) *int64 {
	if !value.Valid {
		return nil
	}
	v := int64(value.Int32)
	return &v
}

// NullBoolPtr converts db.NullBool to *bool
func NullBoolPtr(value db.NullBool) *bool {
	if !value.Valid {
		return nil
	}
	v := value.Bool
	return &v
}

// NullTimePtr converts db.NullTime to *time.Time
func NullTimePtr(value db.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	v := value.Time
	return &v
}

// StringPtrToNull converts *string to db.NullString
func StringPtrToNull(value *string) db.NullString {
	if value == nil {
		return db.NullString{Valid: false}
	}
	v := strings.TrimSpace(*value)
	if v == "" {
		return db.NullString{Valid: false}
	}
	return db.NullString{String: v, Valid: true}
}

// IsUniqueViolation checks if an error is a unique constraint violation
// Works with SQLite UNIQUE constraint errors
func IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	// SQLite unique constraint violations
	return strings.Contains(errStr, "UNIQUE constraint failed") ||
		strings.Contains(errStr, "SQLITE_CONSTRAINT_UNIQUE")
}

// StrPtr returns a pointer to the given string
func StrPtr(s string) *string {
	return &s
}

// SQLNullString converts string to db.NullString (empty strings become invalid)
func SQLNullString(value string) db.NullString {
	if strings.TrimSpace(value) == "" {
		return db.NullString{}
	}
	return db.NullString{String: value, Valid: true}
}

// SQLNullStringPtr converts *string to db.NullString
func SQLNullStringPtr(value *string) db.NullString {
	if value == nil || strings.TrimSpace(*value) == "" {
		return db.NullString{}
	}
	return db.NullString{String: *value, Valid: true}
}

// SQLNullInt64 converts int64 to db.NullInt64 (zero values become invalid)
func SQLNullInt64(value int64) db.NullInt64 {
	if value == 0 {
		return db.NullInt64{}
	}
	return db.NullInt64{Int64: value, Valid: true}
}

// SQLNullInt64Ptr converts *int64 to db.NullInt64
func SQLNullInt64Ptr(value *int64) db.NullInt64 {
	if value == nil {
		return db.NullInt64{}
	}
	return db.NullInt64{Int64: *value, Valid: true}
}

// SQLNullBoolPtr converts *bool to db.NullBool
func SQLNullBoolPtr(value *bool) db.NullBool {
	if value == nil {
		return db.NullBool{}
	}
	return db.NullBool{Bool: *value, Valid: true}
}

// SQLNullTime converts *time.Time to db.NullTime
func SQLNullTime(value *time.Time) db.NullTime {
	if value == nil {
		return db.NullTime{}
	}
	return db.NullTime{Time: value.UTC(), Valid: true}
}

// SQLNullTimeFromISO converts an ISO 8601 string to db.NullTime
func SQLNullTimeFromISO(value *string) db.NullTime {
	if value == nil || *value == "" {
		return db.NullTime{}
	}
	t, err := time.Parse(time.RFC3339, *value)
	if err != nil {
		return db.NullTime{}
	}
	return db.NullTime{Time: t.UTC(), Valid: true}
}

// NormalizeRepositoryIDs drops non-positive and duplicate repository ids, preserving order.
// Returns nil when nothing remains. Shared by every input that carries a repository
// selection (list/bulk query params and bodies, view defaults) so they validate alike.
func NormalizeRepositoryIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	result := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	if len(result) == 0 {
		return nil
	}
	return result
}
