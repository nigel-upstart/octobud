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

package notifications

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/core/retry"
	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

const (
	lifecycleFreshFor = 5 * time.Minute
	lifecycleMinGap   = 2 * time.Second
	lifecycleTimeout  = 8 * time.Second
	lifecycleCacheMax = 4096
)

type lifecycleKey struct {
	userID   string
	githubID string
}

// Shared between tabs. A scroll storm must not run overlapping GitHub queries.
type pullRequestLifecycleRefresh struct {
	sync.Mutex
	checkedUntil     map[lifecycleKey]time.Time
	checkStates      map[lifecycleKey]string
	checkSummaries   map[lifecycleKey]*types.CheckSummary
	commentSummaries map[lifecycleKey]*types.CommentSummary
	nextRequest      time.Time
}

// PullRequestLifecycleRequest lists the notifications whose pull request status to refresh.
type PullRequestLifecycleRequest struct {
	IDs []string `json:"githubIds"`
}

// PullRequestLifecycleResponse maps GitHub notification IDs to their pull request status.
type PullRequestLifecycleResponse struct {
	Statuses     map[string]types.PullRequestLifecycle `json:"statuses"`
	RetryAfterMS int64                                 `json:"retryAfterMs,omitempty"`
}

type lifecycleCandidate struct {
	previous db.Notification
	ref      types.PullRequestRef
}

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

func storedLifecycle(n *db.Notification) (types.PullRequestLifecycle, bool) {
	return types.PullRequestLifecycle{
		State: n.SubjectState.String, Merged: n.SubjectMerged.Bool, Draft: n.SubjectDraft.Bool,
	}, n.SubjectState.Valid && n.SubjectMerged.Valid && n.SubjectDraft.Valid
}

func (h *Handler) handleRefreshPullRequestLifecycles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := helpers.RequireUserID(ctx, w, h.authSvc)
	if !ok {
		return
	}
	var input PullRequestLifecycleRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&input); err != nil ||
		len(input.IDs) == 0 || len(input.IDs) > models.MaxPullRequestLifecycleBatch {
		helpers.WriteError(w, http.StatusBadRequest, "expected 1–30 GitHub notification IDs")
		return
	}
	if h.githubClient == nil {
		helpers.WriteError(w, http.StatusServiceUnavailable, "GitHub client unavailable")
		return
	}
	helpers.WriteJSON(w, http.StatusOK, h.refreshPullRequestLifecycles(ctx, userID, input.IDs))
}

//nolint:gocyclo // One locked, bounded batch preserves cache and conditional-write consistency.
func (h *Handler) refreshPullRequestLifecycles(
	ctx context.Context, userID string, ids []string,
) PullRequestLifecycleResponse {
	result := PullRequestLifecycleResponse{Statuses: make(map[string]types.PullRequestLifecycle)}
	gate := &h.prLifecycle
	if !gate.TryLock() {
		result.RetryAfterMS = lifecycleMinGap.Milliseconds()
		return result
	}
	defer gate.Unlock()

	now := time.Now()
	if gate.checkedUntil == nil {
		gate.checkedUntil = make(map[lifecycleKey]time.Time)
	}
	if gate.checkStates == nil {
		gate.checkStates = make(map[lifecycleKey]string)
	}
	if gate.checkSummaries == nil {
		gate.checkSummaries = make(map[lifecycleKey]*types.CheckSummary)
	}
	if gate.commentSummaries == nil {
		gate.commentSummaries = make(map[lifecycleKey]*types.CommentSummary)
	}
	for key, expiry := range gate.checkedUntil {
		if !now.Before(expiry) {
			delete(gate.checkedUntil, key)
			delete(gate.checkStates, key)
			delete(gate.checkSummaries, key)
			delete(gate.commentSummaries, key)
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
		n, err := h.notifications.GetByGithubID(ctx, userID, id)
		if err != nil {
			continue // IDs are scoped to the current user; never request client-supplied PR URLs.
		}
		ref, ok := pullRequestRef(&n)
		if !ok {
			continue
		}
		if cached, ok := storedLifecycle(&n); ok {
			result.Statuses[id] = cached
		}
		key := lifecycleKey{userID: userID, githubID: id}
		if _, fresh := gate.checkedUntil[key]; fresh {
			if cached, found := result.Statuses[id]; found {
				cached.ChecksState = gate.checkStates[key]
				cached.Checks = gate.checkSummaries[key]
				cached.Comments = gate.commentSummaries[key]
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
		return result
	}
	if now.Before(gate.nextRequest) {
		result.RetryAfterMS = gate.nextRequest.Sub(now).Milliseconds() + 1
		return result
	}

	fetchCtx, cancel := context.WithTimeout(ctx, lifecycleTimeout)
	statuses, err := h.githubClient.FetchPullRequestLifecycles(fetchCtx, refs)
	cancel()
	gate.nextRequest = time.Now().Add(lifecycleMinGap)
	if err != nil {
		delay := time.Minute
		if suggested := retry.Delay(err); suggested != nil {
			delay = max(delay, *suggested)
		}
		gate.nextRequest = time.Now().Add(delay)
		result.RetryAfterMS = delay.Milliseconds()
		h.logger.Debug("PR lifecycle refresh unavailable", zap.Error(err))
		return result
	}

	for _, candidate := range candidates {
		previous := &candidate.previous
		fresh, found := statuses[candidate.ref]
		key := lifecycleKey{userID: userID, githubID: previous.GithubID}
		if found {
			cached, complete := storedLifecycle(previous)
			// Check rollups are short-lived response metadata, not persisted lifecycle fields.
			cached.ChecksState = fresh.ChecksState
			cached.Checks = fresh.Checks
			cached.Comments = fresh.Comments
			if !complete || cached != fresh {
				updated, err := h.store.UpdatePullRequestLifecycle(
					ctx,
					previous,
					fresh.State,
					fresh.Merged,
					fresh.Draft,
				)
				if err != nil || !updated {
					delete(
						result.Statuses,
						previous.GithubID,
					) // A newer subject refresh may have won the race.
					continue
				}
				h.changes.Changed()
			}
			result.Statuses[previous.GithubID] = fresh
		}
		// Also cool down missing/inaccessible PRs, without overwriting cached state.
		if len(gate.checkedUntil) < lifecycleCacheMax {
			gate.checkedUntil[key] = time.Now().Add(lifecycleFreshFor)
			if found {
				gate.checkStates[key] = fresh.ChecksState
				gate.checkSummaries[key] = fresh.Checks
				gate.commentSummaries[key] = fresh.Comments
			}
		}
	}
	return result
}
