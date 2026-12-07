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

package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/octobud-hq/octobud/backend/internal/db"
)

// notFoundError reports a missing row. It matches only db.ErrNotFound, the
// port's error: database/sql's sql.ErrNoRows stays inside the adapter. Its
// message is the driver's.
type notFoundError struct{ err error }

func (e notFoundError) Error() string { return e.err.Error() }

func (e notFoundError) Is(target error) bool { return target == db.ErrNotFound }

// mapError translates database/sql errors into the store port's errors.
func mapError(err error) error {
	if err != nil && errors.Is(err, sql.ErrNoRows) && !errors.Is(err, db.ErrNotFound) {
		return notFoundError{err: err}
	}
	return err
}

// retry runs a store operation with db.RetryOnBusy and maps its error to the port's errors.
func retry[T any](ctx context.Context, operation func() (T, error)) (T, error) {
	result, err := db.RetryOnBusy(ctx, operation)
	return result, mapError(err)
}

// retryVoid is retry for operations that only return an error.
func retryVoid(ctx context.Context, operation func() error) error {
	return mapError(db.RetryVoidOnBusy(ctx, operation))
}
