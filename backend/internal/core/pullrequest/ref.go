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

package pullrequest

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
)

// NotificationStore is the part of the store the pull request use cases need:
// finding a user's notification and saving the pull request status GitHub
// reported. db.Store implements it.
type NotificationStore interface {
	GetNotificationByGithubID(ctx context.Context, userID, githubID string) (db.Notification, error)
	// UpdatePullRequestLifecycle saves the status only if previous is still the
	// stored snapshot, and reports whether it did.
	UpdatePullRequestLifecycle(
		ctx context.Context,
		previous *db.Notification,
		state string,
		merged, draft bool,
	) (bool, error)
}

// pullRequestRef returns the pull request a notification is about. It only
// accepts GitHub API pull request URLs, so callers never act on arbitrary URLs.
func pullRequestRef(n *db.Notification) (types.PullRequestRef, bool) {
	if !strings.EqualFold(strings.ReplaceAll(n.SubjectType, "_", ""), "PullRequest") ||
		!n.SubjectURL.Valid {
		return types.PullRequestRef{}, false
	}
	u, err := url.Parse(n.SubjectURL.String)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "api.github.com") {
		return types.PullRequestRef{}, false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 5 || parts[0] != "repos" || parts[3] != "pulls" || parts[1] == "" ||
		parts[2] == "" {
		return types.PullRequestRef{}, false
	}
	number, err := strconv.ParseInt(parts[4], 10, 32)
	if err != nil || number < 1 {
		return types.PullRequestRef{}, false
	}
	return types.PullRequestRef{
		Owner:  strings.ToLower(parts[1]),
		Repo:   strings.ToLower(parts[2]),
		Number: int(number),
	}, true
}

// storedLifecycle returns the pull request status saved on a notification, and
// whether all of it is known.
func storedLifecycle(n *db.Notification) (types.PullRequestLifecycle, bool) {
	return types.PullRequestLifecycle{
		State: n.SubjectState.String, Merged: n.SubjectMerged.Bool, Draft: n.SubjectDraft.Bool,
	}, n.SubjectState.Valid && n.SubjectMerged.Valid && n.SubjectDraft.Valid
}
