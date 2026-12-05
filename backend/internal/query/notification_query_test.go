package query

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/query/parse"
)

func TestBuildQueryDefaults(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  Defaults
	}{
		{"", InboxDefaults},
		{"repo:cli", MutedOnlyDefaults},
		{"repo:cli is:muted", NoDefaults},
		{"in:archive", NoDefaults},
	} {
		q, err := BuildQueryWithOptions(tc.query, 20, 40, false)
		require.NoError(t, err, tc.query)
		require.Equal(t, tc.want, q.Defaults, tc.query)
		require.Equal(t, int32(20), q.Limit)
		require.Equal(t, int32(40), q.Offset)
		require.False(t, q.IncludeSubject)
		require.Equal(t, tc.query == "", q.Filter == nil, tc.query)
	}
}

// Values the validator accepts but no store can run fail when building, as
// they did when building also generated SQL.
func TestBuildQueryRejectsValuesStoresCantRun(t *testing.T) {
	_, err := BuildQuery("repo:cli AND merged:maybe", 1, 0)
	require.ErrorIs(t, err, ErrSQLGenerationFailed)
	require.ErrorIs(t, err, parse.ErrInvalidMergedValue)

	_, err = BuildQuery("NOT (draft:perhaps)", 1, 0)
	require.ErrorIs(t, err, ErrSQLGenerationFailed)
	require.ErrorIs(t, err, parse.ErrInvalidBooleanValue)

	_, err = BuildQuery("merged:Unmerged draft:YES", 1, 0)
	require.NoError(t, err)
}

func TestApplyRepositoryFilter(t *testing.T) {
	q := NotificationQuery{Limit: 5}
	require.Equal(t, q, ApplyRepositoryFilter(q, nil))

	ids := []int64{7, 42}
	got := ApplyRepositoryFilter(q, ids)
	require.Equal(t, []int64{7, 42}, got.RepositoryIDs)
	ids[0] = 1
	require.Equal(t, []int64{7, 42}, got.RepositoryIDs, "the filter copies its input")
}
