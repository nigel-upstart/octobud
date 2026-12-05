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

package views

import (
	"github.com/octobud-hq/octobud/backend/internal/models"
)

// ViewResponse is the response type for a view.
type ViewResponse = models.View

// ListViewsResponse is the response type for a list of views.
type ListViewsResponse struct {
	Views []ViewResponse `json:"views"`
}

// DeleteViewConflictResponse is returned with 409 when deleting a view that has
// linked rules without force=true.
type DeleteViewConflictResponse struct {
	Error           string `json:"error"`
	LinkedRuleCount int    `json:"linkedRuleCount"`
}

// ViewEnvelope is the envelope type for a view.
type ViewEnvelope struct {
	View ViewResponse `json:"view"`
}
