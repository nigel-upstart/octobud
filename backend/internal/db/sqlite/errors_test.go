package sqlite

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/models"
	"github.com/octobud-hq/octobud/backend/internal/query"
)

// Missing rows surface as the port's db.ErrNotFound (the domain's
// models.ErrNotFound), never as database/sql's sql.ErrNoRows.
func TestMissingRowsAreNotFound(t *testing.T) {
	ctx := t.Context()
	store := migratedStore(t)

	_, err := store.GetNotificationByGithubID(ctx, "user-1", "missing")
	require.ErrorIs(t, err, db.ErrNotFound)
	require.ErrorIs(t, err, models.ErrNotFound)
	require.NotErrorIs(t, err, sql.ErrNoRows)
	require.Equal(t, sql.ErrNoRows.Error(), err.Error(), "the driver's message is kept")

	_, err = store.GetUser(ctx)
	require.ErrorIs(t, err, db.ErrNotFound)

	// Methods with an optional result still treat a missing row as none.
	ids, err := store.GetViewRepositoryDefault(ctx, "user-1", "missing")
	require.NoError(t, err)
	require.Nil(t, ids)

	require.NoError(t, mapError(nil))
	other := errors.New("boom")
	require.Equal(t, other, mapError(other))
}

// Port null values map to SQLite columns and back.
func TestNullValuesRoundTrip(t *testing.T) {
	ctx := t.Context()
	store := migratedStore(t)
	const user = "user-1"
	pushed := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)

	repo, err := store.UpsertRepository(ctx, user, db.UpsertRepositoryParams{
		GithubID:   db.NullInt64{Int64: 42, Valid: true},
		Name:       "hello",
		FullName:   "octo/hello",
		OwnerLogin: db.NullString{String: "octo", Valid: true},
		Private:    db.NullBool{Bool: true, Valid: true},
		Archived:   db.NullBool{Bool: true, Valid: true},
		PushedAt:   db.NullTime{Time: pushed, Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, db.NullInt64{Int64: 42, Valid: true}, repo.GithubID)
	require.Equal(t, db.NullString{String: "octo", Valid: true}, repo.OwnerLogin)
	require.Equal(t, db.NullBool{Bool: true, Valid: true}, repo.Private)
	require.Equal(t, db.NullBool{Bool: true, Valid: true}, repo.Archived)
	require.Equal(t, db.NullTime{Time: pushed, Valid: true}, repo.PushedAt)
	require.False(t, repo.Description.Valid)
	require.False(t, repo.Fork.Valid)

	n, err := store.UpsertNotification(ctx, user, db.UpsertNotificationParams{
		GithubID:      "n-1",
		RepositoryID:  repo.ID,
		SubjectType:   "PullRequest",
		SubjectTitle:  "Add a feature",
		SubjectNumber: db.NullInt32{Int32: 7, Valid: true},
		SubjectState:  db.NullString{String: "open", Valid: true},
		SubjectDraft:  db.NullBool{Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, db.NullInt32{Int32: 7, Valid: true}, n.SubjectNumber)
	require.Equal(t, db.NullBool{Valid: true}, n.SubjectDraft)
	require.False(t, n.SubjectMerged.Valid)
	require.False(t, n.SnoozedUntil.Valid)

	// The lifecycle update compares the stored nullable columns with the snapshot.
	updated, err := store.UpdatePullRequestLifecycle(ctx, &n, "closed", true, false)
	require.NoError(t, err)
	require.True(t, updated)
	stale, err := store.UpdatePullRequestLifecycle(ctx, &n, "closed", true, false)
	require.NoError(t, err)
	require.False(t, stale)

	counts, err := store.CountNotificationsByRepository(ctx, user, query.NotificationQuery{})
	require.NoError(t, err)
	require.Len(t, counts, 1)
	require.Equal(t, db.NullString{String: "octo", Valid: true}, counts[0].OwnerLogin)
	require.False(t, counts[0].HTMLURL.Valid)
}
