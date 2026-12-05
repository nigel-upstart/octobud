package tui

import (
	"fmt"
	"slices"
	"strings"
)

func (m *model) reviewerLine(n notification) string {
	people := slices.Clone(n.Reviewers)
	slices.SortFunc(people, func(a, b reviewer) int { return strings.Compare(a.Login, b.Login) })
	var parts []string
	for _, r := range people {
		mark, label, style := "○", "awaiting response", m.styles.muted
		switch strings.ToLower(r.State) {
		case stateApproved:
			mark, label, style = "✓", stateApproved, m.styles.success
		case "changes_requested":
			mark, label, style = "✗", "changes requested", m.styles.failure
		case "commented":
			mark, label, style = "◇", "commented", m.styles.ready
		case "dismissed":
			mark, label = "○", "dismissed"
		}
		parts = append(parts, "@"+cleanText(r.Login)+" "+style.Render(mark+" "+label))
	}
	for _, team := range n.TeamReviewers {
		parts = append(parts, cleanText(team.Slug)+" "+m.styles.muted.Render("○ team requested"))
	}
	if len(parts) == 0 {
		parts = append(parts, "—")
	}
	if n.Comments != nil && n.Comments.Total > 0 {
		// Unresolved threads need attention: bold (and amber when the terminal
		// background is known), so the cue doesn't rely on color alone.
		unresolved := fmt.Sprintf("%d unresolved", n.Comments.Unresolved)
		if n.Comments.Unresolved > 0 {
			unresolved = m.styles.attention.Bold(true).Render(unresolved)
		} else {
			unresolved = m.styles.muted.Render(unresolved)
		}
		summary := m.styles.muted.Render(
			fmt.Sprintf("%d comments / ", n.Comments.Total),
		) + unresolved
		if n.Comments.Partial {
			summary += m.styles.muted.Render(" (partial)")
		}
		parts = append(parts, summary)
	}
	return "Reviewers: " + strings.Join(parts, " · ")
}

func (m *model) checkLine(n notification) string {
	s := n.Checks
	if s == nil {
		return "Checks: unknown"
	}
	var parts []string
	if s.Passed > 0 {
		parts = append(
			parts,
			m.styles.success.Render(fmt.Sprintf("%d/%d passed", s.Passed, s.Total)),
		)
	}
	if s.Running > 0 {
		parts = append(parts, m.styles.ready.Render(fmt.Sprintf("%d running", s.Running)))
	}
	if s.Failed > 0 {
		parts = append(parts, m.styles.failure.Render(fmt.Sprintf("%d failed", s.Failed)))
	}
	if s.Waiting > 0 {
		parts = append(parts, m.styles.muted.Render(fmt.Sprintf("%d waiting", s.Waiting)))
	}
	if len(parts) == 0 {
		label := "none"
		if s.Partial {
			label = "no counts available"
		}
		parts = append(parts, label)
	}
	if s.Partial {
		parts = append(parts, "partial counts")
	}
	return "Checks: " + strings.Join(parts, " · ")
}
