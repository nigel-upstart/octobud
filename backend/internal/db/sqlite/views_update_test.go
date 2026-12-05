package sqlite

import (
	"database/sql"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/db"
)

func migratedStore(t *testing.T) *Store {
	t.Helper()
	conn, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	conn.SetMaxOpenConns(1) // Each :memory: connection is its own database.
	t.Cleanup(func() { _ = conn.Close() })
	require.NoError(t, goose.SetDialect("sqlite3"))
	goose.SetBaseFS(MigrationsFS)
	require.NoError(t, goose.Up(conn, "migrations"))
	return NewStore(conn)
}

// Partial updates must only change the fields they set. Previously, unset
// name and slug were written as "" and an unset default flag as false.
func TestUpdateViewLeavesUnsetFieldsUnchanged(t *testing.T) {
	ctx := t.Context()
	store := migratedStore(t)
	const user = "user-1"
	created, err := store.CreateView(ctx, user, db.CreateViewParams{
		Name:      "My PRs",
		Slug:      "my-prs",
		IsDefault: int64(1),
		Icon:      sql.NullString{String: "✨", Valid: true},
		Query:     sql.NullString{String: "author:me", Valid: true},
	})
	require.NoError(t, err)
	require.True(t, created.IsDefault)

	// Changing only the query (e.g. an overwrite or edit) keeps the default.
	updated, err := store.UpdateView(ctx, user, db.UpdateViewParams{
		ID:    created.ID,
		Query: sql.NullString{String: "author:me is:unread", Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, "My PRs", updated.Name)
	require.Equal(t, "my-prs", updated.Slug)
	require.True(t, updated.IsDefault, "editing the query must not clear the default")
	require.Equal(t, "✨", updated.Icon.String)
	require.Equal(t, "author:me is:unread", updated.Query.String)

	// Changing only the default flag keeps the name, slug, icon, and query.
	updated, err = store.UpdateView(ctx, user, db.UpdateViewParams{
		ID:        created.ID,
		IsDefault: sql.NullBool{Bool: false, Valid: true},
	})
	require.NoError(t, err)
	require.False(t, updated.IsDefault)
	require.Equal(t, "My PRs", updated.Name)
	require.Equal(t, "my-prs", updated.Slug)
	require.Equal(t, "✨", updated.Icon.String)
	require.Equal(t, "author:me is:unread", updated.Query.String)

	// A second view can be updated the same way without name collisions.
	other, err := store.CreateView(ctx, user, db.CreateViewParams{
		Name: "open", Slug: "open", IsDefault: int64(0),
		Query: sql.NullString{String: "state:open", Valid: true},
	})
	require.NoError(t, err)
	other, err = store.UpdateView(ctx, user, db.UpdateViewParams{
		ID:        other.ID,
		IsDefault: sql.NullBool{Bool: true, Valid: true},
	})
	require.NoError(t, err)
	require.True(t, other.IsDefault)
	require.Equal(t, "open", other.Name)

	// Explicit values still apply.
	renamed, err := store.UpdateView(ctx, user, db.UpdateViewParams{
		ID:   created.ID,
		Name: sql.NullString{String: "Mine", Valid: true},
		Slug: sql.NullString{String: "mine", Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, "Mine", renamed.Name)
	require.Equal(t, "mine", renamed.Slug)
	require.False(t, renamed.IsDefault)
}
