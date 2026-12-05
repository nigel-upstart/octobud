package github

import (
	"encoding/json"
	"testing"

	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/stretchr/testify/require"
)

func TestCheckSummary(t *testing.T) {
	for _, tc := range []struct {
		name, payload string
		want          *types.CheckSummary
	}{
		{"mixed", `{"state":"FAILURE","contexts":{"totalCount":9,"nodes":[
			{"__typename":"CheckRun","status":"COMPLETED","conclusion":"SUCCESS"},
			{"__typename":"StatusContext","state":"SUCCESS"},
			{"__typename":"CheckRun","status":"IN_PROGRESS"},
			{"__typename":"CheckRun","status":"IN_PROGRESS"},
			{"__typename":"CheckRun","status":"COMPLETED","conclusion":"FAILURE"},
			{"__typename":"CheckRun","status":"COMPLETED","conclusion":"TIMED_OUT"},
			{"__typename":"StatusContext","state":"ERROR"},
			{"__typename":"CheckRun","status":"QUEUED"},
			{"__typename":"StatusContext","state":"PENDING"}
		]}}`, &types.CheckSummary{Passed: 2, Running: 2, Failed: 3, Waiting: 2, Total: 9}},
		{"no checks", `{"contexts":{"totalCount":0,"nodes":[]}}`, &types.CheckSummary{}},
		{"rollup only", `{"state":"SUCCESS"}`, nil},
		{"missing", `null`, nil},
		{"truncated", `{"contexts":{"totalCount":200,"pageInfo":{"hasNextPage":true},"nodes":[{"__typename":"CheckRun","status":"IN_PROGRESS"}]}}`, &types.CheckSummary{Running: 1, Total: 1, Partial: true}},
		{"inaccessible", `{"contexts":{"totalCount":1,"nodes":[null]}}`, &types.CheckSummary{Partial: true}},
		{"unknown conclusion", `{"contexts":{"totalCount":1,"nodes":[{"__typename":"CheckRun","status":"COMPLETED","conclusion":"NEW_STATE"}]}}`, &types.CheckSummary{Partial: true}},
		{"nonblocking", `{"contexts":{"totalCount":2,"nodes":[{"__typename":"CheckRun","status":"COMPLETED","conclusion":"SKIPPED"},{"__typename":"CheckRun","status":"COMPLETED","conclusion":"NEUTRAL"}]}}`, &types.CheckSummary{Passed: 2, Total: 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var r *checkRollup
			require.NoError(t, json.Unmarshal([]byte(tc.payload), &r))
			got := r.summary()
			require.Equal(t, tc.want, got)
			if got != nil {
				require.Equal(t, got.Total, got.Passed+got.Running+got.Failed+got.Waiting)
			}
		})
	}
}
