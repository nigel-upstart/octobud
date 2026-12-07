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
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/core/change/changetest"
	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
)

// The store port implements the narrow port these use cases depend on.
var _ NotificationStore = db.Store(nil)

// fakeStore is an in-memory NotificationStore. UpdatePullRequestLifecycle
// applies only when previous is still the stored snapshot, like the adapter.
type fakeStore struct {
	mu            sync.Mutex
	notifications map[string]db.Notification // by GitHub ID, all owned by "user"
	updates       []string
	updateErr     error
}

func newFakeStore(ns ...db.Notification) *fakeStore {
	s := &fakeStore{notifications: make(map[string]db.Notification)}
	for _, n := range ns {
		s.notifications[n.GithubID] = n
	}
	return s
}

func (s *fakeStore) GetNotificationByGithubID(
	_ context.Context,
	userID, githubID string,
) (db.Notification, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.notifications[githubID]
	if !ok || userID != "user" {
		return db.Notification{}, db.ErrNotFound
	}
	return n, nil
}

func (s *fakeStore) UpdatePullRequestLifecycle(
	_ context.Context,
	previous *db.Notification,
	state string,
	merged, draft bool,
) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.updateErr != nil {
		return false, s.updateErr
	}
	current := s.notifications[previous.GithubID]
	if current.SubjectState != previous.SubjectState ||
		current.SubjectMerged != previous.SubjectMerged ||
		current.SubjectDraft != previous.SubjectDraft {
		return false, nil
	}
	current.SubjectState = db.NullString{String: state, Valid: true}
	current.SubjectMerged = db.NullBool{Bool: merged, Valid: true}
	current.SubjectDraft = db.NullBool{Bool: draft, Valid: true}
	s.notifications[previous.GithubID] = current
	s.updates = append(s.updates, previous.GithubID)
	return true, nil
}

func (s *fakeStore) set(n db.Notification) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notifications[n.GithubID] = n
}

func (s *fakeStore) updated() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.updates...)
}

// fakeLifecycles answers FetchPullRequestLifecycles with fetch and counts calls.
type fakeLifecycles struct {
	mu    sync.Mutex
	calls [][]types.PullRequestRef
	fetch func(context.Context, []types.PullRequestRef) (map[types.PullRequestRef]types.PullRequestLifecycle, error)
}

func (f *fakeLifecycles) FetchPullRequestLifecycles(
	ctx context.Context,
	refs []types.PullRequestRef,
) (map[types.PullRequestRef]types.PullRequestLifecycle, error) {
	f.mu.Lock()
	f.calls = append(f.calls, refs)
	fetch := f.fetch
	f.mu.Unlock()
	if fetch == nil {
		return nil, nil
	}
	return fetch(ctx, refs)
}

func (f *fakeLifecycles) returns(
	statuses map[types.PullRequestRef]types.PullRequestLifecycle,
	err error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fetch = func(context.Context, []types.PullRequestRef) (map[types.PullRequestRef]types.PullRequestLifecycle, error) {
		return statuses, err
	}
}

func (f *fakeLifecycles) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

// clock is a manual clock for the service.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func pullRequestNotification(githubID string, number string) db.Notification {
	return db.Notification{
		GithubID:    githubID,
		UserID:      "user",
		SubjectType: "PullRequest",
		SubjectURL: db.NullString{
			String: "https://api.github.com/repos/Owner/Name/pulls/" + number,
			Valid:  true,
		},
		SubjectState:  db.NullString{String: "open", Valid: true},
		SubjectMerged: db.NullBool{Valid: true},
		SubjectDraft:  db.NullBool{Valid: true},
	}
}

func newLifecycleTest(
	ns ...db.Notification,
) (*LifecycleService, *fakeStore, *fakeLifecycles, *clock) {
	store := newFakeStore(ns...)
	github := &fakeLifecycles{}
	c := &clock{now: time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)}
	s := NewLifecycleService(store, github, nil)
	s.now = c.Now
	return s, store, github, c
}

var ref42 = types.PullRequestRef{Owner: "owner", Repo: "name", Number: 42}

func TestLifecycleRefreshWithoutGitHub(t *testing.T) {
	s := NewLifecycleService(newFakeStore(), nil, nil)
	_, err := s.Refresh(t.Context(), "user", []string{"11"})
	require.ErrorIs(t, err, ErrGitHubUnavailable)
}

func TestLifecycleCheckRollupCachedWithoutWrite(t *testing.T) {
	s, store, github, c := newLifecycleTest(pullRequestNotification("11", "42"))
	failed := types.PullRequestLifecycle{
		State: "open", ChecksState: "FAILURE",
		Checks: &types.CheckSummary{Passed: 2, Failed: 1, Total: 3},
	}
	github.returns(map[types.PullRequestRef]types.PullRequestLifecycle{ref42: failed}, nil)
	changes := &changetest.Recorder{}
	s.WithChanges(changes)

	for range 2 {
		got, err := s.Refresh(t.Context(), "user", []string{"11"})
		require.NoError(t, err)
		require.Equal(t, failed, got.Statuses["11"])
		require.False(t, got.Changed, "only the ephemeral check state changed")
	}
	require.Equal(t, 1, github.callCount(), "the second refresh is served from the cache")
	require.Empty(t, store.updated(), "check rollups aren't persisted")
	require.Zero(t, changes.Count(), "nothing saved, nothing published")

	c.advance(lifecycleFreshFor)
	github.returns(nil, nil)
	got, err := s.Refresh(t.Context(), "user", []string{"11"})
	require.NoError(t, err)
	require.Empty(t, got.Statuses["11"].ChecksState, "expired check failures must not stick")
	require.Nil(t, got.Statuses["11"].Checks, "expired counts must not stick")
	require.Equal(t, "open", got.Statuses["11"].State, "the stored state is still reported")
}

func TestLifecycleRefreshPersistsMergedAndSkipsFresh(t *testing.T) {
	s, store, github, c := newLifecycleTest(pullRequestNotification("11", "42"))
	merged := types.PullRequestLifecycle{State: "closed", Merged: true}
	github.returns(map[types.PullRequestRef]types.PullRequestLifecycle{ref42: merged}, nil)
	changes := &changetest.Recorder{}
	s.WithChanges(changes)

	got, err := s.Refresh(t.Context(), "user", []string{"11", "11", "not-owned", ""})
	require.NoError(t, err)
	require.Equal(t, map[string]types.PullRequestLifecycle{"11": merged}, got.Statuses)
	require.True(t, got.Changed)
	require.Equal(t, 1, changes.Take(), "a persisted change tells clients to reconcile")
	require.Equal(t, []string{"11"}, store.updated())
	require.Equal(t, [][]types.PullRequestRef{{ref42}}, github.calls,
		"duplicates and unknown IDs aren't fetched")

	got, err = s.Refresh(t.Context(), "user", []string{"11"})
	require.NoError(t, err)
	require.Equal(t, merged, got.Statuses["11"])
	require.False(t, got.Changed)
	require.Zero(t, changes.Take(), "a cached status changes nothing, so clients don't reload in a loop")
	require.Equal(t, 1, github.callCount())

	// Expiring the status TTL permits an independent recheck, even with no new notification.
	c.advance(lifecycleFreshFor)
	github.returns(nil, nil)
	got, err = s.Refresh(t.Context(), "user", []string{"11"})
	require.NoError(t, err)
	// A missing partial result must not erase the last known state.
	require.Equal(t, merged, got.Statuses["11"])
	require.False(t, got.Changed)
	require.Zero(t, changes.Take(), "an unchanged recheck doesn't publish")
	require.Equal(t, 2, github.callCount())
}

func TestLifecycleRefreshIgnoresOtherSubjects(t *testing.T) {
	issue := pullRequestNotification("issue", "1")
	issue.SubjectType = "Issue"
	foreign := pullRequestNotification("foreign", "1")
	foreign.SubjectURL.String = "https://example.com/repos/owner/name/pulls/1"
	s, _, github, _ := newLifecycleTest(issue, foreign)

	got, err := s.Refresh(t.Context(), "user", []string{"issue", "foreign"})
	require.NoError(t, err)
	require.Empty(t, got.Statuses)
	require.Zero(t, github.callCount(), "only GitHub API pull request URLs are fetched")
}

func TestLifecycleRefreshLosingTheWriteRaceDropsTheStatus(t *testing.T) {
	s, store, github, _ := newLifecycleTest(pullRequestNotification("11", "42"))
	merged := types.PullRequestLifecycle{State: "closed", Merged: true}
	github.fetch = func(context.Context, []types.PullRequestRef) (map[types.PullRequestRef]types.PullRequestLifecycle, error) {
		// A subject refresh saves a newer state while GitHub is being asked.
		n := pullRequestNotification("11", "42")
		n.SubjectDraft.Bool = true
		store.set(n)
		return map[types.PullRequestRef]types.PullRequestLifecycle{ref42: merged}, nil
	}
	changes := &changetest.Recorder{}
	s.WithChanges(changes)

	got, err := s.Refresh(t.Context(), "user", []string{"11"})
	require.NoError(t, err)
	require.NotContains(t, got.Statuses, "11", "the newer local state wins")
	require.False(t, got.Changed)
	require.Empty(t, store.updated())

	store.updateErr = errors.New("disk full")
	s.checkedUntil = map[lifecycleKey]time.Time{}
	s.nextRequest = time.Time{}
	got, err = s.Refresh(t.Context(), "user", []string{"11"})
	require.NoError(t, err)
	require.NotContains(t, got.Statuses, "11", "unsaved statuses aren't reported")
	require.False(t, got.Changed)
	require.Zero(t, changes.Count(), "lost races and failed writes don't publish")
}

func TestLifecycleRefreshSpacesGitHubRequests(t *testing.T) {
	s, _, github, c := newLifecycleTest(
		pullRequestNotification("11", "42"),
		pullRequestNotification("12", "43"),
	)
	open := types.PullRequestLifecycle{State: "open"}
	github.returns(map[types.PullRequestRef]types.PullRequestLifecycle{ref42: open}, nil)
	_, err := s.Refresh(t.Context(), "user", []string{"11"})
	require.NoError(t, err)

	c.advance(500 * time.Millisecond)
	got, err := s.Refresh(t.Context(), "user", []string{"11", "12"})
	require.NoError(t, err)
	require.Equal(t, 1, github.callCount(), "GitHub is asked at most once per gap")
	require.Equal(t, lifecycleMinGap-500*time.Millisecond+time.Millisecond, got.RetryAfter)
	require.Equal(t, open, got.Statuses["11"], "known statuses are still reported")

	c.advance(lifecycleMinGap)
	got, err = s.Refresh(t.Context(), "user", []string{"11", "12"})
	require.NoError(t, err)
	require.Zero(t, got.RetryAfter)
	require.Equal(t, [][]types.PullRequestRef{{ref42}, {{Owner: "owner", Repo: "name", Number: 43}}},
		github.calls, "only the unchecked pull request is fetched")
}

type delayError struct{ delay time.Duration }

func (e delayError) Error() string              { return "rate limited" }
func (e delayError) RetryDelay() *time.Duration { return &e.delay }

func TestLifecycleRefreshBacksOffAfterGitHubFails(t *testing.T) {
	s, store, github, c := newLifecycleTest(pullRequestNotification("11", "42"))
	github.returns(nil, errors.New("boom"))
	got, err := s.Refresh(t.Context(), "user", []string{"11"})
	require.NoError(t, err)
	require.Equal(t, lifecycleErrorBackoff, got.RetryAfter)
	require.Equal(t, types.PullRequestLifecycle{State: "open"}, got.Statuses["11"],
		"the stored status is still reported")
	require.Empty(t, store.updated())

	c.advance(lifecycleErrorBackoff - time.Second)
	got, err = s.Refresh(t.Context(), "user", []string{"11"})
	require.NoError(t, err)
	require.Equal(t, time.Second+time.Millisecond, got.RetryAfter)
	require.Equal(t, 1, github.callCount(), "failed refreshes aren't cached but are spaced out")

	// GitHub's own retry hint wins when it's longer.
	c.advance(time.Second)
	github.returns(nil, delayError{delay: 5 * time.Minute})
	got, err = s.Refresh(t.Context(), "user", []string{"11"})
	require.NoError(t, err)
	require.Equal(t, 5*time.Minute, got.RetryAfter)
}

// A refresh in progress holds the gate; overlapping callers are told to retry
// instead of waiting or querying GitHub again.
func TestLifecycleRefreshDoesNotOverlap(t *testing.T) {
	s, _, github, _ := newLifecycleTest(pullRequestNotification("11", "42"))
	entered, release := make(chan struct{}), make(chan struct{})
	github.fetch = func(context.Context, []types.PullRequestRef) (map[types.PullRequestRef]types.PullRequestLifecycle, error) {
		close(entered)
		<-release
		return map[types.PullRequestRef]types.PullRequestLifecycle{
			ref42: {State: "closed", Merged: true},
		}, nil
	}

	first := make(chan LifecycleRefresh, 1)
	go func() {
		got, err := s.Refresh(context.Background(), "user", []string{"11"})
		if err != nil {
			t.Error(err)
		}
		first <- got
	}()
	<-entered

	got, err := s.Refresh(t.Context(), "user", []string{"11"})
	require.NoError(t, err)
	require.Equal(t, lifecycleMinGap, got.RetryAfter)
	require.Empty(t, got.Statuses, "the busy gate answers without reading anything")

	close(release)
	got = <-first
	require.True(t, got.Changed)
	require.Equal(t, 1, github.callCount())
}

func TestLifecycleMergeConflictsCachedWithoutWrite(t *testing.T) {
	s, store, github, c := newLifecycleTest(pullRequestNotification("11", "42"))
	conflicting := types.PullRequestLifecycle{State: "open", HasMergeConflicts: true}
	github.returns(map[types.PullRequestRef]types.PullRequestLifecycle{ref42: conflicting}, nil)
	changes := &changetest.Recorder{}
	s.WithChanges(changes)

	for range 2 {
		got, err := s.Refresh(t.Context(), "user", []string{"11"})
		require.NoError(t, err)
		require.Equal(t, conflicting, got.Statuses["11"])
		require.False(t, got.Changed)
	}
	require.Equal(t, 1, github.callCount(), "the second refresh uses the cache")

	c.advance(lifecycleFreshFor)
	github.returns(nil, nil)
	got, err := s.Refresh(t.Context(), "user", []string{"11"})
	require.NoError(t, err)
	require.Equal(t, types.PullRequestLifecycle{State: "open"}, got.Statuses["11"],
		"the expired conflict warning goes away even if GitHub omits the PR")
	require.Empty(t, store.updated(), "merge conflicts aren't persisted")
	require.Zero(t, changes.Count(), "nothing saved, nothing published")
}

// Many concurrent callers (run with -race): GitHub is asked once, every
// caller gets a result, and exactly one reports the change.
func TestLifecycleRefreshConcurrentCallers(t *testing.T) {
	s, store, github, _ := newLifecycleTest(pullRequestNotification("11", "42"))
	github.returns(map[types.PullRequestRef]types.PullRequestLifecycle{
		ref42: {State: "closed", Merged: true},
	}, nil)

	const callers = 32
	var wg sync.WaitGroup
	results := make([]LifecycleRefresh, callers)
	errs := make([]error, callers)
	start := make(chan struct{})
	for i := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results[i], errs[i] = s.Refresh(context.Background(), "user", []string{"11"})
		}()
	}
	close(start)
	wg.Wait()

	changed := 0
	for i, got := range results {
		require.NoError(t, errs[i])
		if got.Changed {
			changed++
		}
		if got.RetryAfter == 0 {
			require.Equal(t, types.PullRequestLifecycle{State: "closed", Merged: true},
				got.Statuses["11"])
		}
	}
	require.Equal(t, 1, changed)
	require.Equal(t, 1, github.callCount())
	require.Equal(t, []string{"11"}, store.updated())
}
