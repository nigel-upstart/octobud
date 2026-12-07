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
	"strconv"

	"github.com/octobud-hq/octobud/backend/internal/db"
)

func (s *Store) UpdatePullRequestLifecycle(
	ctx context.Context, previous *db.Notification, state string, merged, draft bool,
) (bool, error) {
	return retry(ctx, func() (bool, error) {
		result, err := s.dbConn.ExecContext(ctx, `
			UPDATE notifications SET
				subject_state = ?, subject_merged = ?, subject_draft = ?,
				subject_raw = CASE WHEN json_valid(CAST(subject_raw AS TEXT))
					THEN json_set(CAST(subject_raw AS TEXT), '$.state', ?, '$.merged', json(?), '$.draft', json(?))
					ELSE subject_raw END
			WHERE user_id = ? AND id = ? AND subject_fetched_at IS ?
				AND subject_state IS ? AND subject_merged IS ? AND subject_draft IS ?`,
			state, merged, draft, state, strconv.FormatBool(merged), strconv.FormatBool(draft),
			previous.UserID, previous.ID, formatNullTime(previous.SubjectFetchedAt),
			fromNullString(previous.SubjectState), fromNullBool(previous.SubjectMerged),
			fromNullBool(previous.SubjectDraft))
		if err != nil {
			return false, err
		}
		count, err := result.RowsAffected()
		return count > 0, err
	})
}
