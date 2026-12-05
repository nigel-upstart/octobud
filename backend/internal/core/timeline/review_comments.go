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

package timeline

import (
	"context"
	"fmt"
	"strconv"

	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

const (
	// reviewCommentsPerPage bounds the review comments fetched: the first page
	// only, so pull requests with more inline comments are truncated.
	reviewCommentsPerPage = 100
	// maxReviewReplies is the number of latest replies kept per thread.
	maxReviewReplies = 6
)

// ReviewComments implements TimelineService.
func (s *Service) ReviewComments(
	ctx context.Context,
	userID, githubID string,
) (map[string][]models.ReviewComment, error) {
	n, err := s.loadNotification(ctx, userID, githubID)
	if err != nil {
		return nil, err
	}
	if !isPullRequest(n.SubjectType) {
		return map[string][]models.ReviewComment{}, nil
	}
	info, err := s.locate(n)
	if err != nil {
		return nil, err
	}
	comments, err := s.github.FetchPullRequestComments(
		ctx, info.Owner, info.Repo, info.Number, reviewCommentsPerPage, 1,
	)
	if err != nil {
		return nil, fmt.Errorf("fetch review comments of %s/%s#%d: %w", info.Owner, info.Repo,
			info.Number, err)
	}
	return threadReviewComments(comments), nil
}

// threadReviewComments groups PR review comments by review ID and threads
// replies under their parent comment (including cross-review replies).
// Reply threads are trimmed to the last maxReviewReplies entries.
func threadReviewComments(comments []types.PullRequestComment) map[string][]models.ReviewComment {
	// Convert all comments, indexed by their own ID.
	allComments := make(map[string]*models.ReviewComment, len(comments))
	commentReviewKey := make(map[string]string, len(comments)) // comment ID → review key

	for i := range comments {
		c := &comments[i]
		id := strconv.FormatInt(c.ID, 10)
		allComments[id] = &models.ReviewComment{
			ID:              id,
			Body:            c.Body,
			Path:            c.Path,
			DiffHunk:        c.DiffHunk,
			Outdated:        c.Position == nil,
			AuthorLogin:     c.User.Login,
			AuthorAvatarURL: c.User.AvatarURL,
			CreatedAt:       c.CreatedAt,
			HTMLURL:         c.HTMLURL,
		}
		commentReviewKey[id] = strconv.FormatInt(c.PullRequestReviewID, 10)
	}

	// Thread replies under their parent comment.
	// Replies from different reviews are moved to the parent's review group.
	topLevel := make(map[string][]string) // review key → ordered top-level comment IDs
	for i := range comments {
		c := &comments[i]
		id := strconv.FormatInt(c.ID, 10)

		if c.InReplyToID != nil {
			parentID := strconv.FormatInt(*c.InReplyToID, 10)
			if parent, ok := allComments[parentID]; ok {
				parent.Replies = append(parent.Replies, *allComments[id])
				delete(allComments, id) // consumed as a reply
				continue
			}
		}

		// Top-level comment: add to its review group
		reviewKey := commentReviewKey[id]
		topLevel[reviewKey] = append(topLevel[reviewKey], id)
	}

	// Trim reply threads to the last maxReviewReplies entries
	for _, c := range allComments {
		if len(c.Replies) > maxReviewReplies {
			c.Replies = c.Replies[len(c.Replies)-maxReviewReplies:]
		}
	}

	// Build the result grouped by review key
	result := make(map[string][]models.ReviewComment, len(topLevel))
	for reviewKey, ids := range topLevel {
		for _, id := range ids {
			if c, ok := allComments[id]; ok {
				result[reviewKey] = append(result[reviewKey], *c)
			}
		}
	}

	return result
}
