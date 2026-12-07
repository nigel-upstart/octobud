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
	"fmt"
	"strings"

	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/models"
	"github.com/octobud-hq/octobud/backend/internal/sync"
)

// GitHub is the port the timeline use cases read GitHub through. The GitHub
// adapter (internal/github) implements it.
type GitHub interface {
	// FetchTimeline returns one page of an issue's or pull request's timeline
	// events (oldest first) and the number of the last page.
	FetchTimeline(
		ctx context.Context,
		owner, repo string,
		number, perPage, page int,
	) ([]types.TimelineEvent, int, error)
	// FetchDiscussionComments returns a discussion's comments as timeline
	// events, whether more exist, and the cursor to continue from.
	FetchDiscussionComments(
		ctx context.Context,
		owner, repo string,
		number, first int,
		after string,
	) ([]types.TimelineEvent, bool, string, error)
	// FetchPullRequestComments returns one page of a pull request's inline
	// review comments.
	FetchPullRequestComments(
		ctx context.Context,
		owner, repo string,
		number, perPage, page int,
	) ([]types.PullRequestComment, error)
	// FetchPRCommits returns a pull request's commits.
	FetchPRCommits(ctx context.Context, owner, repo string, number int) ([]types.PRCommit, error)
}

// NotificationStore finds a user's notification. db.Store implements it.
type NotificationStore interface {
	GetNotificationByGithubID(ctx context.Context, userID, githubID string) (db.Notification, error)
}

// TimelineService reads the conversation around a user's notification from
// GitHub. Service implements it.
type TimelineService interface {
	// NotificationTimeline returns a page of the subject's timeline, newest
	// first. Subjects without a timeline return an empty page.
	NotificationTimeline(
		ctx context.Context,
		userID, githubID string,
		perPage, page int,
	) (*models.TimelineResult, error)
	// ReviewComments returns a pull request's inline review comments grouped
	// by review ID, with replies threaded under the comment they answer.
	// Other subjects have none.
	ReviewComments(
		ctx context.Context,
		userID, githubID string,
	) (map[string][]models.ReviewComment, error)
	// CommitAuthors maps the SHAs of a pull request's commits to the GitHub
	// users who authored them. Other subjects have none.
	CommitAuthors(ctx context.Context, userID, githubID string) (map[string]models.CommitAuthor, error)
}

// Errors returned by Service. A missing notification matches
// models.ErrNotFound (and ErrLoadNotification).
var (
	// ErrLoadNotification means the notification couldn't be read.
	ErrLoadNotification = errors.New("failed to fetch notification")
	// ErrInvalidSubject means the notification's subject doesn't identify a
	// repository and number.
	ErrInvalidSubject = errors.New("invalid notification subject")
	// ErrGitHubUnavailable means GitHub isn't configured.
	ErrGitHubUnavailable = errors.New("GitHub client not configured")
	// ErrForbidden means GitHub refused to show the timeline, typically
	// because of organization restrictions.
	ErrForbidden = errors.New("permission denied to fetch timeline")
)

// Service provides the timeline use cases.
type Service struct {
	logger *zap.Logger
	store  NotificationStore
	github GitHub
}

// NewService returns a timeline service. github may be nil when GitHub isn't
// configured; use cases that need it then return ErrGitHubUnavailable.
func NewService(logger *zap.Logger, store NotificationStore, github GitHub) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{logger: logger, store: store, github: github}
}

func (s *Service) loadNotification(
	ctx context.Context,
	userID, githubID string,
) (db.Notification, error) {
	n, err := s.store.GetNotificationByGithubID(ctx, userID, githubID)
	if err != nil {
		return db.Notification{}, fmt.Errorf("%w: %w", ErrLoadNotification, err)
	}
	return n, nil
}

// locate finds the repository and number of a notification's subject and
// checks that GitHub can be asked about it.
func (s *Service) locate(n db.Notification) (*types.SubjectInfo, error) {
	info, err := sync.ExtractSubjectInfo(n.SubjectURL.OrEmpty(), n.SubjectRaw.Raw())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidSubject, err)
	}
	if s.github == nil {
		return nil, ErrGitHubUnavailable
	}
	return info, nil
}

func isPullRequest(subjectType string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(subjectType, "_", ""))
	return normalized == "pullrequest" || normalized == "pr"
}

// NotificationTimeline implements TimelineService.
func (s *Service) NotificationTimeline(
	ctx context.Context,
	userID, githubID string,
	perPage, page int,
) (*models.TimelineResult, error) {
	n, err := s.loadNotification(ctx, userID, githubID)
	if err != nil {
		return nil, err
	}
	// Discussions use GraphQL (no REST timeline endpoint); issues and pull
	// requests use REST. Other subjects have no timeline.
	if !SupportsTimeline(n.SubjectType) {
		return &models.TimelineResult{
			Items:   []models.TimelineItem{},
			Page:    page,
			PerPage: perPage,
		}, nil
	}
	info, err := s.locate(n)
	if err != nil {
		return nil, err
	}
	result, err := s.fetchFilteredTimeline(ctx, info, n.SubjectType, perPage, page)
	if err != nil {
		if isForbidden(err) {
			return nil, fmt.Errorf("%w: %w", ErrForbidden, err)
		}
		return nil, err
	}
	return result, nil
}

// isForbidden reports a 403 from REST or a FORBIDDEN GraphQL error.
func isForbidden(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "403") ||
		(strings.Contains(msg, "graphql errors") && strings.Contains(msg, "FORBIDDEN"))
}

// CommitAuthors implements TimelineService.
func (s *Service) CommitAuthors(
	ctx context.Context,
	userID, githubID string,
) (map[string]models.CommitAuthor, error) {
	n, err := s.loadNotification(ctx, userID, githubID)
	if err != nil {
		return nil, err
	}
	authors := map[string]models.CommitAuthor{}
	if !isPullRequest(n.SubjectType) {
		return authors, nil
	}
	info, err := s.locate(n)
	if err != nil {
		return nil, err
	}
	commits, err := s.github.FetchPRCommits(ctx, info.Owner, info.Repo, info.Number)
	if err != nil {
		return nil, fmt.Errorf("fetch commits of %s/%s#%d: %w", info.Owner, info.Repo,
			info.Number, err)
	}
	for _, c := range commits {
		if c.Author != nil && c.SHA != "" {
			authors[c.SHA] = models.CommitAuthor{Login: c.Author.Login, AvatarURL: c.Author.AvatarURL}
		}
	}
	return authors, nil
}
