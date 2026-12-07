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

package db

import "github.com/octobud-hq/octobud/backend/internal/models"

// ErrNotFound is returned (possibly wrapped) by Store methods when the requested
// record doesn't exist. Check it with errors.Is. It is the domain's
// models.ErrNotFound, so the error means the same thing on both sides of the
// port and services don't have to translate it.
var ErrNotFound = models.ErrNotFound
