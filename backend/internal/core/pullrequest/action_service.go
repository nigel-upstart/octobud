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
	"errors"

	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/core/change"
	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
)

// Results of pull request actions, as reported to clients. Merge results come
// from models.PullRequestMergeResult.Result.
const (
	ResultApproved         = "approved"
	ResultMerged           = "merged"
	ResultReadyForReview   = "ready_for_review"
	ResultConvertedToDraft = "converted_to_draft"
)

// Errors returned by ActionService. A change GitHub declined for a reason
// callers can show also matches models.ErrAutoMergeUnavailable,
// models.ErrMergeQueueUnavailable or models.ErrDraftStateUnchanged; a missing
// notification matches models.ErrNotFound.
var (
	// ErrActionsUnavailable means GitHub isn't configured to change pull requests.
	ErrActionsUnavailable = errors.New("GitHub pull request actions unavailable")
	// ErrNotPullRequest means the notification isn't about a pull request.
	ErrNotPullRequest = errors.New("notification is not a pull request")
	// ErrGitHubActionFailed marks every error GitHub returned for the action.
	ErrGitHubActionFailed = errors.New("GitHub could not complete the pull request action")
)

// actionError is a GitHub failure. It keeps GitHub's message and matches both
// ErrGitHubActionFailed and the error GitHub returned.
type actionError struct{ err error }

func (e actionError) Error() string   { return e.err.Error() }
func (e actionError) Unwrap() []error { return []error{ErrGitHubActionFailed, e.err} }

// ActionService changes the pull request behind a user's notification on
// GitHub: approve, merge (or queue, or enable auto-merge), mark ready, or
// convert to a draft. Outcomes GitHub confirms synchronously are saved on the
// notification right away, and saving them publishes a change.
type ActionService struct {
	store   NotificationStore
	github  GitHubActions
	logger  *zap.Logger
	changes change.Publisher
}

// NewActionService returns an ActionService. github may be nil when GitHub
// isn't configured; actions then return ErrActionsUnavailable.
func NewActionService(store NotificationStore, github GitHubActions, logger *zap.Logger) *ActionService {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &ActionService{store: store, github: github, logger: logger, changes: change.Discard}
}

// WithChanges sets the publisher told when an action saves a confirmed
// outcome (merged, ready for review, draft). Approving, queueing and enabling
// auto-merge change nothing stored, so they don't publish.
func (s *ActionService) WithChanges(p change.Publisher) *ActionService {
	s.changes = change.Or(p)
	return s
}

// Approve submits an approving review.
func (s *ActionService) Approve(ctx context.Context, userID, githubID string) (string, error) {
	return s.run(ctx, userID, githubID, func(ref types.PullRequestRef) (string, error) {
		return ResultApproved, s.github.ApprovePullRequest(ctx, ref.Owner, ref.Repo, ref.Number)
	})
}

// Merge merges the pull request, adds it to the merge queue, or enables
// auto-merge, as the repository allows.
func (s *ActionService) Merge(ctx context.Context, userID, githubID string) (string, error) {
	return s.run(ctx, userID, githubID, func(ref types.PullRequestRef) (string, error) {
		result, err := s.github.MergeOrEnableAutoMerge(ctx, ref.Owner, ref.Repo, ref.Number)
		return result.Result(), err
	})
}

// SetDraft converts the pull request to a draft (draft true) or marks it
// ready for review (draft false).
func (s *ActionService) SetDraft(
	ctx context.Context,
	userID, githubID string,
	draft bool,
) (string, error) {
	result := ResultReadyForReview
	if draft {
		result = ResultConvertedToDraft
	}
	return s.run(ctx, userID, githubID, func(ref types.PullRequestRef) (string, error) {
		return result, s.github.SetPullRequestDraft(ctx, ref.Owner, ref.Repo, ref.Number, draft)
	})
}

func (s *ActionService) run(
	ctx context.Context,
	userID, githubID string,
	action func(types.PullRequestRef) (string, error),
) (string, error) {
	if s.github == nil {
		return "", ErrActionsUnavailable
	}
	notification, err := s.store.GetNotificationByGithubID(ctx, userID, githubID)
	if err != nil {
		return "", err
	}
	ref, ok := pullRequestRef(&notification)
	if !ok {
		return "", ErrNotPullRequest
	}
	result, err := action(ref)
	if err != nil {
		return "", actionError{err: err}
	}
	s.recordConfirmedChange(ctx, &notification, result)
	return result, nil
}

// recordConfirmedChange saves outcomes GitHub confirmed synchronously, so
// filters such as merged:false or draft:false apply on the next refresh instead
// of after the next sync. Queued and auto-merge outcomes finish later and
// arrive via sync. Failing to save doesn't fail the action.
func (s *ActionService) recordConfirmedChange(
	ctx context.Context,
	n *db.Notification,
	result string,
) {
	var state string
	merged, draft := n.SubjectMerged.Bool, n.SubjectDraft.Bool
	switch result {
	case ResultMerged:
		state, merged = "closed", true
	case ResultReadyForReview:
		state, draft = "open", false
	case ResultConvertedToDraft:
		state, draft = "open", true
	default:
		return
	}
	updated, err := s.store.UpdatePullRequestLifecycle(ctx, n, state, merged, draft)
	if err != nil {
		s.logger.Warn(
			"failed to record pull request change",
			zap.String("github_id", n.GithubID),
			zap.String("result", result),
			zap.Error(err),
		)
		return
	}
	if updated {
		s.changes.Changed()
	}
}
