package tui

import "strings"

type subjectStatus uint8

const (
	statusUnknown subjectStatus = iota
	statusMerged
	statusClosed
	statusDraft
	statusReady
	statusFailed
)

func (n notification) statusKind() subjectStatus {
	if n.Type != typePullRequest {
		return statusUnknown
	}
	switch {
	case n.Merged || strings.EqualFold(n.State, "merged"):
		return statusMerged
	case strings.EqualFold(n.State, "closed"):
		return statusClosed
	case n.Draft:
		return statusDraft
	case strings.EqualFold(n.ChecksState, "FAILURE"), strings.EqualFold(n.ChecksState, "ERROR"):
		return statusFailed
	case strings.EqualFold(n.State, "open"):
		return statusReady
	default:
		return statusUnknown
	}
}

func (n notification) statusLabel() string {
	switch n.statusKind() {
	case statusMerged:
		return "Merged"
	case statusClosed:
		return "Closed"
	case statusDraft:
		return "Draft"
	case statusFailed:
		return "Checks failed"
	case statusReady:
		return "Ready for review"
	default:
		if n.Type == typePullRequest {
			return "Status unknown"
		}
		return cleanText(n.State)
	}
}

func (n notification) checkLabel() string {
	if n.Type != typePullRequest || n.statusKind() == statusMerged ||
		n.statusKind() == statusClosed {
		return ""
	}
	switch strings.ToUpper(n.ChecksState) {
	case "SUCCESS":
		return "checks passed"
	case "PENDING", "EXPECTED":
		return "checks pending"
	case "FAILURE", "ERROR":
		return "checks failed"
	default:
		return "checks unknown"
	}
}

func (m *model) statusDot(n notification) string {
	dot := "●"
	if n.Read {
		dot = "○"
	}
	style := m.styles.muted
	switch n.statusKind() {
	case statusMerged:
		style = m.styles.merged
	case statusDraft, statusClosed:
		style = m.styles.draft
	case statusReady:
		style = m.styles.ready
	case statusFailed:
		style = m.styles.failure
	}
	return style.Render(dot)
}
