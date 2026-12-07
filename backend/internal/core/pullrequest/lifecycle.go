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
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/core/change"
	"github.com/octobud-hq/octobud/backend/internal/core/retry"
	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
)

const (
	lifecycleFreshFor = 5 * time.Minute
	lifecycleMinGap   = 2 * time.Second
	lifecycleTimeout  = 8 * time.Second
	lifecycleCacheMax = 4096
	// lifecycleErrorBackoff is the least time to wait after GitHub fails.
	lifecycleErrorBackoff = time.Minute
)

// ErrGitHubUnavailable means GitHub isn't configured, so pull requests can't
// be read or changed.
var ErrGitHubUnavailable = errors.New("GitHub client unavailable")

// LifecycleFetcher is the GitHub port for reading the status of several pull
// requests in one request. Missing refs are unknown or inaccessible.
type LifecycleFetcher interface {
	FetchPullRequestLifecycles(
		ctx context.Context,
		refs []types.PullRequestRef,
	) (map[types.PullRequestRef]types.PullRequestLifecycle, error)
}

// LifecycleRefresh is the result of refreshing pull request statuses.
type LifecycleRefresh struct {
	// Statuses maps GitHub notification IDs to their pull request status. IDs
	// that aren't the user's pull requests, or whose status is unknown, are
	// missing.
	Statuses map[string]types.PullRequestLifecycle
	// RetryAfter, when positive, is how long to wait before asking again: the
	// refresh was rate limited or GitHub failed, so some statuses may be stale.
	RetryAfter time.Duration
	// Changed reports that a status was saved, in which case the change was
	// published. It is false when GitHub only confirmed what was stored.
	Changed bool
}

type lifecycleKey struct {
	userID   string
	githubID string
}

// LifecycleService refreshes PR status and preview metadata for notifications.
// It is shared by every client and tab: one refresh runs at a time, GitHub is
// asked at most once per lifecycleMinGap, and each status is rechecked at most
// once per lifecycleFreshFor, so scrolling can't run overlapping GitHub queries.
type LifecycleService struct {
	store   NotificationStore
	github  LifecycleFetcher
	logger  *zap.Logger
	now     func() time.Time
	changes change.Publisher

	// gate serializes refreshes. Callers that can't take it are told to retry
	// rather than wait. It guards the fields below.
	gate             sync.Mutex
	checkedUntil     map[lifecycleKey]time.Time
	checkStates      map[lifecycleKey]string
	checkSummaries   map[lifecycleKey]*types.CheckSummary
	commentSummaries map[lifecycleKey]*types.CommentSummary
	mergeConflicts   map[lifecycleKey]bool
	nextRequest      time.Time
}

// NewLifecycleService returns a LifecycleService. github may be nil when
// GitHub isn't configured; Refresh then returns ErrGitHubUnavailable.
func NewLifecycleService(
	store NotificationStore,
	github LifecycleFetcher,
	logger *zap.Logger,
) *LifecycleService {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &LifecycleService{
		store:            store,
		github:           github,
		logger:           logger,
		now:              time.Now,
		changes:          change.Discard,
		checkedUntil:     make(map[lifecycleKey]time.Time),
		checkStates:      make(map[lifecycleKey]string),
		checkSummaries:   make(map[lifecycleKey]*types.CheckSummary),
		commentSummaries: make(map[lifecycleKey]*types.CommentSummary),
		mergeConflicts:   make(map[lifecycleKey]bool),
	}
}

// WithChanges sets the publisher told when Refresh saves a status. Clients
// refresh statuses after every reload, so Refresh publishes only when it
// saved a change; publishing otherwise would make them reload forever.
func (s *LifecycleService) WithChanges(p change.Publisher) *LifecycleService {
	s.changes = change.Or(p)
	return s
}

type lifecycleCandidate struct {
	previous db.Notification
	ref      types.PullRequestRef
}

// Refresh returns the pull request status of the user's notifications with the
// given GitHub IDs. It reports stored statuses, asks GitHub about those not
// checked recently, and saves the ones that changed. IDs that aren't the
// user's pull request notifications are ignored, so callers can't make it
// fetch arbitrary pull requests. Callers bound the number of IDs.
func (s *LifecycleService) Refresh(
	ctx context.Context,
	userID string,
	ids []string,
) (LifecycleRefresh, error) {
	if s.github == nil {
		return LifecycleRefresh{}, ErrGitHubUnavailable
	}
	result := LifecycleRefresh{Statuses: make(map[string]types.PullRequestLifecycle)}
	if !s.gate.TryLock() {
		result.RetryAfter = lifecycleMinGap
		return result, nil
	}
	defer s.gate.Unlock()

	now := s.now()
	for key, expiry := range s.checkedUntil {
		if !now.Before(expiry) {
			delete(s.checkedUntil, key)
			delete(s.checkStates, key)
			delete(s.checkSummaries, key)
			delete(s.commentSummaries, key)
			delete(s.mergeConflicts, key)
		}
	}

	seen := make(map[string]bool, len(ids))
	var candidates []lifecycleCandidate
	refSeen := make(map[types.PullRequestRef]bool, len(ids))
	var refs []types.PullRequestRef
	for _, id := range ids {
		if seen[id] || id == "" || len(id) > 64 {
			continue
		}
		seen[id] = true
		n, err := s.store.GetNotificationByGithubID(ctx, userID, id)
		if err != nil {
			continue // IDs are scoped to the current user; never request client-supplied PR URLs.
		}
		ref, ok := pullRequestRef(&n)
		if !ok {
			continue
		}
		if cached, stored := storedLifecycle(&n); stored {
			result.Statuses[id] = cached
		}
		key := lifecycleKey{userID: userID, githubID: id}
		if _, fresh := s.checkedUntil[key]; fresh {
			if cached, found := result.Statuses[id]; found {
				cached.ChecksState = s.checkStates[key]
				cached.Checks = s.checkSummaries[key]
				cached.Comments = s.commentSummaries[key]
				cached.HasMergeConflicts = cached.State == "open" && s.mergeConflicts[key]
				result.Statuses[id] = cached
			}
			continue
		}
		candidates = append(candidates, lifecycleCandidate{previous: n, ref: ref})
		if !refSeen[ref] {
			refSeen[ref] = true
			refs = append(refs, ref)
		}
	}
	if len(refs) == 0 {
		return result, nil
	}
	if now.Before(s.nextRequest) {
		result.RetryAfter = s.nextRequest.Sub(now) + time.Millisecond
		return result, nil
	}

	fetchCtx, cancel := context.WithTimeout(ctx, lifecycleTimeout)
	statuses, err := s.github.FetchPullRequestLifecycles(fetchCtx, refs)
	cancel()
	s.nextRequest = s.now().Add(lifecycleMinGap)
	if err != nil {
		delay := lifecycleErrorBackoff
		if suggested := retry.Delay(err); suggested != nil {
			delay = max(delay, *suggested)
		}
		s.nextRequest = s.now().Add(delay)
		result.RetryAfter = delay
		s.logger.Debug("PR lifecycle refresh unavailable", zap.Error(err))
		return result, nil
	}

	for _, candidate := range candidates {
		previous := &candidate.previous
		fresh, found := statuses[candidate.ref]
		key := lifecycleKey{userID: userID, githubID: previous.GithubID}
		if found {
			cached, complete := storedLifecycle(previous)
			// Only the lifecycle fields are persisted, not the short-lived response metadata.
			if !complete || cached.State != fresh.State ||
				cached.Merged != fresh.Merged || cached.Draft != fresh.Draft {
				updated, updateErr := s.store.UpdatePullRequestLifecycle(
					ctx,
					previous,
					fresh.State,
					fresh.Merged,
					fresh.Draft,
				)
				if updateErr != nil || !updated {
					// A newer subject refresh may have won the race.
					delete(result.Statuses, previous.GithubID)
					continue
				}
				result.Changed = true
			}
			result.Statuses[previous.GithubID] = fresh
		}
		// Also cool down missing/inaccessible PRs, without overwriting cached state.
		if len(s.checkedUntil) < lifecycleCacheMax {
			s.checkedUntil[key] = s.now().Add(lifecycleFreshFor)
			if found {
				s.checkStates[key] = fresh.ChecksState
				s.checkSummaries[key] = fresh.Checks
				s.commentSummaries[key] = fresh.Comments
				s.mergeConflicts[key] = fresh.HasMergeConflicts
			}
		}
	}
	if result.Changed {
		s.changes.Changed()
	}
	return result, nil
}
