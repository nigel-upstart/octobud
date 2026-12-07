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
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/octobud-hq/octobud/backend/internal/db"
	githubmocks "github.com/octobud-hq/octobud/backend/internal/github/mocks"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

// The store port implements the narrow port these use cases depend on.
var _ NotificationStore = db.Store(nil)

// fakeStore holds notifications owned by "user", by GitHub ID.
type fakeStore map[string]db.Notification

func (s fakeStore) GetNotificationByGithubID(
	_ context.Context,
	userID, githubID string,
) (db.Notification, error) {
	n, ok := s[githubID]
	if !ok || userID != "user" {
		return db.Notification{}, db.ErrNotFound
	}
	return n, nil
}

var testNotifications = fakeStore{
	"pr": {GithubID: "pr", SubjectType: "PullRequest", SubjectURL: db.NullString{
		String: "https://api.github.com/repos/owner/repo/pulls/42", Valid: true,
	}},
	"issue": {GithubID: "issue", SubjectType: "Issue", SubjectURL: db.NullString{
		String: "https://api.github.com/repos/owner/repo/issues/7", Valid: true,
	}},
	"discussion": {GithubID: "discussion", SubjectType: "Discussion", SubjectRaw: db.NullRawMessage{
		RawMessage: []byte(`{"number":3,"html_url":"https://github.com/owner/repo/discussions/3"}`),
		Valid:      true,
	}},
	"release":  {GithubID: "release", SubjectType: "Release"},
	"no-place": {GithubID: "no-place", SubjectType: "PullRequest"},
}

func newTestService(t *testing.T) (*Service, *githubmocks.MockClient) {
	client := githubmocks.NewMockClient(gomock.NewController(t))
	return NewService(nil, testNotifications, client), client
}

// Every use case loads the user's notification first and checks its subject
// before asking GitHub.
func TestUseCaseErrors(t *testing.T) {
	ctx := t.Context()
	s, _ := newTestService(t)
	offline := NewService(nil, testNotifications, nil)
	for name, call := range map[string]func(s *Service, githubID string) error{
		"timeline": func(s *Service, id string) error {
			_, err := s.NotificationTimeline(ctx, "user", id, 5, 1)
			return err
		},
		"review comments": func(s *Service, id string) error {
			_, err := s.ReviewComments(ctx, "user", id)
			return err
		},
		"commits": func(s *Service, id string) error {
			_, err := s.CommitAuthors(ctx, "user", id)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := call(s, "missing")
			require.ErrorIs(t, err, models.ErrNotFound)
			require.ErrorIs(t, err, ErrLoadNotification)
			require.ErrorIs(t, call(s, "no-place"), ErrInvalidSubject)
			require.ErrorIs(t, call(offline, "pr"), ErrGitHubUnavailable)
			require.ErrorIs(t, call(offline, "missing"), models.ErrNotFound,
				"a missing notification is reported before GitHub's absence")
		})
	}
}

func TestNotificationTimeline(t *testing.T) {
	ctx := t.Context()
	now := time.Now()

	t.Run("subjects without a timeline return an empty page", func(t *testing.T) {
		s := NewService(nil, testNotifications, nil)
		result, err := s.NotificationTimeline(ctx, "user", "release", 5, 2)
		require.NoError(t, err)
		require.Equal(t, &models.TimelineResult{Items: []models.TimelineItem{}, Page: 2, PerPage: 5},
			result)
	})

	t.Run("issues read the REST timeline", func(t *testing.T) {
		s, client := newTestService(t)
		client.EXPECT().FetchTimeline(gomock.Any(), "owner", "repo", 7, 30, 1).
			Return([]types.TimelineEvent{{Event: "commented", CreatedAt: &now}}, 1, nil)
		result, err := s.NotificationTimeline(ctx, "user", "issue", 5, 1)
		require.NoError(t, err)
		require.Len(t, result.Items, 1)
		require.Equal(t, 1, result.Total)
	})

	t.Run("discussions are located from the raw subject", func(t *testing.T) {
		s, client := newTestService(t)
		client.EXPECT().FetchDiscussionComments(gomock.Any(), "owner", "repo", 3, 100, "").
			Return([]types.TimelineEvent{{Event: "commented", CreatedAt: &now}}, false, "", nil)
		result, err := s.NotificationTimeline(ctx, "user", "discussion", 5, 1)
		require.NoError(t, err)
		require.Len(t, result.Items, 1)
	})

	t.Run("GitHub refusals are ErrForbidden", func(t *testing.T) {
		s, client := newTestService(t)
		client.EXPECT().FetchTimeline(gomock.Any(), "owner", "repo", 42, 30, 1).
			Return(nil, 0, errors.New("github: status 403"))
		_, err := s.NotificationTimeline(ctx, "user", "pr", 5, 1)
		require.ErrorIs(t, err, ErrForbidden)

		client.EXPECT().FetchDiscussionComments(gomock.Any(), "owner", "repo", 3, 100, "").
			Return(nil, false, "", errors.New("graphql errors: FORBIDDEN"))
		_, err = s.NotificationTimeline(ctx, "user", "discussion", 5, 1)
		require.ErrorIs(t, err, ErrForbidden)

		client.EXPECT().FetchTimeline(gomock.Any(), "owner", "repo", 42, 30, 1).
			Return(nil, 0, errors.New("github: status 500"))
		_, err = s.NotificationTimeline(ctx, "user", "pr", 5, 1)
		require.Error(t, err)
		require.NotErrorIs(t, err, ErrForbidden)
	})
}

func TestReviewComments(t *testing.T) {
	ctx := t.Context()
	now := time.Now()
	pos := 10

	t.Run("other subjects have none", func(t *testing.T) {
		s, _ := newTestService(t)
		comments, err := s.ReviewComments(ctx, "user", "issue")
		require.NoError(t, err)
		require.Empty(t, comments)
		require.NotNil(t, comments)
	})

	t.Run("groups comments by review ID", func(t *testing.T) {
		s, client := newTestService(t)
		client.EXPECT().FetchPullRequestComments(gomock.Any(), "owner", "repo", 42, 100, 1).
			Return([]types.PullRequestComment{
				{
					ID: 1, PullRequestReviewID: 100, Body: "comment on review 100", Path: "file.go",
					DiffHunk: "@@ -1,3 +1,3 @@", Position: &pos,
					User: types.SimpleUser{Login: "alice", AvatarURL: "a.png"}, CreatedAt: &now,
					HTMLURL: "https://github.com/c/1",
				},
				{
					ID: 2, PullRequestReviewID: 100, Body: "another on review 100", Path: "file2.go",
					Position: &pos, User: types.SimpleUser{Login: "alice"}, CreatedAt: &now,
				},
				{
					ID: 3, PullRequestReviewID: 200, Body: "comment on review 200", Path: "main.go",
					Position: nil, User: types.SimpleUser{Login: "bob"}, CreatedAt: &now,
				},
			}, nil)
		comments, err := s.ReviewComments(ctx, "user", "pr")
		require.NoError(t, err)
		require.Len(t, comments["100"], 2)
		require.Equal(t, models.ReviewComment{
			ID: "1", Body: "comment on review 100", Path: "file.go", DiffHunk: "@@ -1,3 +1,3 @@",
			AuthorLogin: "alice", AuthorAvatarURL: "a.png", CreatedAt: &now,
			HTMLURL: "https://github.com/c/1",
		}, comments["100"][0])
		require.Len(t, comments["200"], 1)
		require.True(t, comments["200"][0].Outdated)
	})

	t.Run("threads replies under parent comment across reviews", func(t *testing.T) {
		s, client := newTestService(t)
		parentID := int64(1)
		client.EXPECT().FetchPullRequestComments(gomock.Any(), "owner", "repo", 42, 100, 1).
			Return([]types.PullRequestComment{
				{ID: 1, PullRequestReviewID: 100, Body: "parent comment", Position: &pos},
				{
					ID: 2, PullRequestReviewID: 100, InReplyToID: &parentID,
					Body: "same-review reply", Position: &pos,
				},
				{ID: 3, PullRequestReviewID: 200, InReplyToID: &parentID, // different review
					Body: "cross-review reply", Position: &pos},
			}, nil)
		comments, err := s.ReviewComments(ctx, "user", "pr")
		require.NoError(t, err)
		// Parent's review group has 1 top-level comment with 2 replies
		require.Len(t, comments["100"], 1)
		require.Equal(t, "parent comment", comments["100"][0].Body)
		require.Len(t, comments["100"][0].Replies, 2)
		require.Equal(t, "same-review reply", comments["100"][0].Replies[0].Body)
		require.Equal(t, "cross-review reply", comments["100"][0].Replies[1].Body)
		// The cross-review reply's original review group has no entries
		require.Empty(t, comments["200"])
	})

	t.Run("trims reply threads to the latest replies", func(t *testing.T) {
		parentID := int64(1)
		comments := []types.PullRequestComment{
			{ID: 1, PullRequestReviewID: 100, Body: "parent", Position: &pos},
		}
		for i := int64(2); i <= 9; i++ {
			comments = append(comments, types.PullRequestComment{
				ID: i, PullRequestReviewID: 100, InReplyToID: &parentID,
				Body: "reply " + strconv.FormatInt(i, 10), Position: &pos,
			})
		}
		result := threadReviewComments(comments)
		require.Len(t, result["100"], 1)
		parent := result["100"][0]
		require.Equal(t, "parent", parent.Body)
		// 8 replies trimmed to the last 6: IDs 4-9
		require.Len(t, parent.Replies, maxReviewReplies)
		require.Equal(t, "reply 4", parent.Replies[0].Body)
		require.Equal(t, "reply 9", parent.Replies[5].Body)
	})

	t.Run("GitHub errors are returned", func(t *testing.T) {
		s, client := newTestService(t)
		client.EXPECT().FetchPullRequestComments(gomock.Any(), "owner", "repo", 42, 100, 1).
			Return(nil, errors.New("API rate limit exceeded"))
		_, err := s.ReviewComments(ctx, "user", "pr")
		require.ErrorContains(t, err, "API rate limit exceeded")
	})
}

func TestCommitAuthors(t *testing.T) {
	ctx := t.Context()

	t.Run("other subjects have none", func(t *testing.T) {
		s, _ := newTestService(t)
		authors, err := s.CommitAuthors(ctx, "user", "issue")
		require.NoError(t, err)
		require.Empty(t, authors)
		require.NotNil(t, authors)
	})

	t.Run("maps SHAs to authors, skipping unknown authors", func(t *testing.T) {
		s, client := newTestService(t)
		client.EXPECT().FetchPRCommits(gomock.Any(), "owner", "repo", 42).
			Return([]types.PRCommit{
				{SHA: "abc1234", Author: &types.SimpleUser{
					Login: "alice", AvatarURL: "https://avatars.githubusercontent.com/u/1",
				}},
				{SHA: "def5678", Author: &types.SimpleUser{Login: "bob"}},
				// nil author (e.g. bot or unlinked git identity)
				{SHA: "0123456"},
				{Author: &types.SimpleUser{Login: "no-sha"}},
			}, nil)
		authors, err := s.CommitAuthors(ctx, "user", "pr")
		require.NoError(t, err)
		require.Equal(t, map[string]models.CommitAuthor{
			"abc1234": {Login: "alice", AvatarURL: "https://avatars.githubusercontent.com/u/1"},
			"def5678": {Login: "bob"},
		}, authors)
	})

	t.Run("GitHub errors are returned", func(t *testing.T) {
		s, client := newTestService(t)
		client.EXPECT().FetchPRCommits(gomock.Any(), "owner", "repo", 42).
			Return(nil, errors.New("API rate limit exceeded"))
		_, err := s.CommitAuthors(ctx, "user", "pr")
		require.ErrorContains(t, err, "API rate limit exceeded")
	})
}
