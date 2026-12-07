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

package tray

import "context"

// Navigator tells the open GUI to navigate to a path, such as
// "/views/starred". It's the tray's port to the GUI: the composition root
// passes the API's navigation broadcaster, which streams the path to the
// browser tab over server-sent events.
type Navigator interface {
	Broadcast(ctx context.Context, path string)
}
