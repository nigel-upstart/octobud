package tui

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/stretchr/testify/require"
)

func TestPreviewSummary(t *testing.T) {
	m := newModel(t.Context(), nil, nil)
	m.width, m.height, m.previewFocus = 80, 24, true
	n := notification{
		GitHubID: "1",
		Type:     typePullRequest,
		Title:    "PR",
		Checks:   &types.CheckSummary{Passed: 4, Running: 2, Failed: 3, Waiting: 1, Total: 10},
		Comments: &types.CommentSummary{Total: 7, Unresolved: 2},
		Reviewers: []reviewer{
			{Login: "zoe", State: "approved"},
			{Login: "alex", State: "changes_requested"},
			{Login: "sam", State: "pending"},
			{Login: "cam", State: "commented"},
		},
	}
	m.page.Items = []notification{n}
	m.detail = n
	body := strings.Join(strings.Fields(ansi.Strip(m.View().Content)), " ")
	for _, text := range []string{"Reviewers:", "@zoe ✓ approved", "@alex ✗ changes requested", "@sam ○ awaiting response", "@cam ◇ commented", "7 comments / 2 unresolved", "Checks: 4/10 passed · 2 running · 3 failed · 1 waiting"} {
		require.Contains(t, body, text)
	}
	n.Checks = &types.CheckSummary{Failed: 3, Total: 3}
	require.Equal(t, "Checks: 3 failed", ansi.Strip(m.checkLine(n)))
	n.Checks = &types.CheckSummary{Partial: true}
	require.Contains(t, m.checkLine(n), "partial counts")
	n.Checks = nil
	require.Equal(t, "Checks: unknown", m.checkLine(n))
	require.Equal(t, "Reviewers: —", m.reviewerLine(notification{}))
	require.Contains(
		t,
		ansi.Strip(
			m.reviewerLine(
				notification{
					Comments: &types.CommentSummary{Total: 1, Unresolved: 1, Partial: true},
				},
			),
		),
		"1 comments / 1 unresolved (partial)",
	)
}

func TestUnresolvedThreadsAreBold(t *testing.T) {
	m := newModel(t.Context(), nil, nil)
	m.background = color.Black
	m.updateTheme()
	bold := func(c *types.CommentSummary) bool {
		line := m.reviewerLine(notification{Type: typePullRequest, Comments: c})
		count := fmt.Sprintf("%d unresolved", c.Unresolved)
		i := strings.Index(line, count)
		require.GreaterOrEqual(t, i, 0, line)
		// The SGR sequence opening the count's style is just before it.
		start := strings.LastIndex(line[:i], "\x1b[")
		require.GreaterOrEqual(t, start, 0, line)
		params := strings.Split(strings.TrimSuffix(line[start+2:i], "m"), ";")
		return slices.Contains(params, "1")
	}
	require.True(t, bold(&types.CommentSummary{Total: 7, Unresolved: 3}))
	require.False(
		t,
		bold(&types.CommentSummary{Total: 7, Unresolved: 0}),
		"nothing to flag when all resolved",
	)
}
