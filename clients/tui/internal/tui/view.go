package tui

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const wideThreshold = 104

func (m *model) wide() bool { return m.width >= wideThreshold }

func (m *model) contentHeight() int { return max(2, m.height-6) }

func (m *model) visibleRows() int { return max(1, (m.contentHeight()-1)/2) }

func (m *model) listWidth() int {
	if m.wide() {
		return m.width * 44 / 100
	}
	return m.width
}

func (m *model) previewWidth() int {
	if m.wide() {
		return m.width - m.listWidth() - 3
	}
	return m.width
}

func (m *model) View() tea.View {
	body := ""
	switch {
	case m.width == 0 || m.height == 0:
	case m.width < 24 || m.height < 10:
		if m.selectingText {
			body = fit("Esc: stop selecting", m.width)
		} else {
			body = fit("Resize pane · q quits", m.width)
		}
	default:
		body = m.render()
	}
	view := tea.NewView(m.readableText(body))
	view.AltScreen = true
	view.ReportFocus = true
	// Let the terminal draw and copy its own selection, using its native clipboard shortcut.
	if !m.selectingText {
		view.MouseMode = tea.MouseModeCellMotion
	}
	return view
}

func (m *model) render() string {
	section := m.scope.Name
	if m.query != m.scope.Query {
		section += " / Search"
	}
	right := ""
	if m.page.Page > 0 && !m.listingViews() && m.screen != helpScreen {
		right = fmt.Sprintf("%d items  ·  %d/%d", m.page.Total, m.page.Page, m.page.lastPage())
	}
	switch m.screen {
	case pickerScreen:
		section = "Views"
	case saveScreen, confirmScreen:
		section = "Save view"
	case helpScreen:
		section = "Help"
	}
	header := twoSides(
		m.styles.brand.Render(
			" octobud",
		)+m.styles.muted.Render(
			"  /  ",
		)+m.styles.heading.Render(
			cleanText(section),
		),
		m.styles.muted.Render(right),
		m.width,
	)
	query := m.styles.muted.Render(" query ") + cleanText(m.query)
	if m.query == "" {
		query += m.styles.muted.Render("(default inbox filter)")
	}
	switch m.screen {
	case searchScreen:
		query = m.styles.brand.Render(" / ") + m.input.View()
	case commandScreen:
		query = m.styles.brand.Render(" : ") + m.input.View()
	case saveScreen:
		query = m.styles.brand.Render(" name ") + m.input.View()
	case confirmScreen:
		query = m.styles.attention.Render(
			" Overwrite \"" + cleanText(m.saveTarget.Name) + "\" with the current query? y/n",
		)
	}
	if m.screen == pickerScreen || m.screen == helpScreen {
		query = ""
	}

	status, first, second := m.footer()
	lines := []string{
		header,
		fit(query, m.width),
		m.styles.muted.Render(strings.Repeat("─", m.width)),
	}
	lines = append(lines, m.content()...)
	lines = append(
		lines,
		status,
		m.styles.muted.Render(fit(first, m.width)),
		m.styles.muted.Render(fit(second, m.width)),
	)
	return strings.Join(lines, "\n")
}

func (m *model) footer() (status, first, second string) {
	if m.selectingText {
		return "", " Drag to highlight text", " ⌘C copy · Esc back"
	}
	if m.screen == pickerScreen {
		switch {
		case m.viewsErr != nil:
			status = m.styles.failure.Render(fit(cleanText(m.viewsErr.Error()), m.width))
		case m.status != "":
			status = m.styles.attention.Render(fit(" "+cleanText(m.status), m.width))
		}
		return status, " ↑/↓ or wheel move · enter select · * set default · esc back",
			" x select text"
	}
	if m.screen == helpScreen {
		return "", " ↑/↓ or wheel scroll · PgUp/PgDn page · esc back", " x select text"
	}
	if m.screen == searchScreen {
		return "", " enter apply query  ·  esc cancel", " ⌘V paste"
	}
	if m.screen == commandScreen {
		return "", " enter run · esc cancel · ⌘V paste",
			" :z24 snooze · :a approve · :merge · :ready · :draft · :view save"
	}
	if m.screen == saveScreen {
		if m.status != "" {
			status = m.styles.attention.Render(fit(" "+cleanText(m.status), m.width))
		}
		return status, " enter save · esc cancel · ⌘V paste", " saves query: " + cleanText(m.query)
	}
	if m.screen == confirmScreen {
		return "", " y overwrite · n rename · esc rename", " saves query: " + cleanText(m.query)
	}
	switch {
	case m.listErr != nil:
		status = m.styles.failure.Render(fit(" "+cleanText(m.listErr.Error()), m.width))
	case m.listCancel != nil && !m.acting && !m.listQuiet:
		status = m.styles.muted.Render(" Loading notifications…")
	case m.statusText() != "":
		status = m.styles.attention.Render(fit(" "+cleanText(m.statusText()), m.width))
	}
	first = " ? help  x select text  v views  / query  : command  r refresh  q quit"
	second = " ↑/↓ move  enter preview  n/p pages"
	if m.previewFocus {
		second = " wheel/↑↓ scroll  Space page  ← back"
	} else if m.wide() {
		second = " ↑/↓ move  tab focus preview  n/p pages"
	}
	if m.width >= 69 {
		second += "  m read  s star  a archive  z snooze  o GitHub"
	} else if m.previewFocus {
		second += "  o GitHub"
	}
	return status, first, second
}

func (m *model) content() []string {
	height := m.contentHeight()
	switch m.screen {
	case pickerScreen, saveScreen, confirmScreen:
		return paddedLines(m.viewPicker(), m.width, height)
	case helpScreen:
		return paddedLines(helpLines[m.helpScroll:], m.width, height)
	}
	if !m.wide() {
		if m.previewFocus {
			return paddedLines(m.preview(), m.width, height)
		}
		return paddedLines(m.list(), m.width, height)
	}
	left := paddedLines(m.list(), m.listWidth(), height)
	right := paddedLines(m.preview(), m.previewWidth(), height)
	for i := range left {
		left[i] = pad(left[i], m.listWidth()) + m.styles.muted.Render(" │ ") + right[i]
	}
	return left
}

func (m *model) list() []string {
	focused := !m.previewFocus
	lines := []string{m.sectionHeading("NOTIFICATIONS", focused)}
	if len(m.page.Items) == 0 {
		message := " No notifications match this view."
		switch {
		case m.listErr != nil:
			message = " Couldn't load notifications. Press r to retry or / to edit the query."
		case m.listCancel != nil || m.listSeq == 0:
			message = " Loading inbox…"
		}
		return append(lines, m.styles.muted.Render(message))
	}
	n := m.visibleRows()
	start := scrollStart(m.cursor, n, len(m.page.Items))
	for i := start; i < min(start+n, len(m.page.Items)); i++ {
		item := m.page.Items[i]
		star, pointer := " ", " "
		if item.Starred {
			star = "★"
		}
		if i == m.cursor {
			pointer = ">"
		}
		title := star + " " + subjectTitle(item)
		meta := "    " + strings.Join(
			nonempty(
				item.statusLabel(),
				item.location(),
				cleanText(item.Reason),
				relativeDate(item.Updated),
			),
			" · ",
		)
		if i == m.cursor && focused {
			title = m.styles.selected.Render(pad(fit(title, m.listWidth()-4), m.listWidth()-4))
			meta = m.styles.selected.Render(pad(fit(meta, m.listWidth()), m.listWidth()))
		} else {
			if !item.Read || i == m.cursor {
				title = m.styles.heading.Render(title)
			}
			meta = m.styles.muted.Render(meta)
		}
		// Keep the colored dot on the terminal background, outside selection's
		// reverse-video span, so its measured contrast remains valid.
		lines = append(lines, pointer+" "+m.statusDot(item)+" "+title, meta)
	}
	return lines
}

func (m *model) preview() []string {
	label := m.sectionHeading("PREVIEW", m.previewFocus)
	lines := m.previewLines()
	rows := m.contentHeight() - 1
	start := min(m.previewScroll, max(0, len(lines)-rows))
	if len(lines) > rows {
		label = twoSides(
			label,
			m.styles.muted.Render(fmt.Sprintf("%d–%d/%d", start+1, start+rows, len(lines))),
			m.previewWidth(),
		)
	}
	return append([]string{label}, lines[start:min(start+rows, len(lines))]...)
}

func (m *model) scrollPreview(delta int) {
	m.previewScroll = min(
		max(0, m.previewScroll+delta),
		max(0, len(m.previewLines())-m.contentHeight()+1),
	)
}

func (m *model) previewLines() []string {
	n := m.selected()
	if n.GitHubID == "" {
		return []string{m.styles.muted.Render(" Select a notification to preview it.")}
	}
	if m.detail.GitHubID == n.GitHubID {
		n = m.detail
	}
	width := max(1, m.previewWidth()-2)
	var lines []string
	add := func(value string, style lipgloss.Style) {
		for line := range strings.SplitSeq(ansi.Wrap(value, width, ""), "\n") {
			lines = append(lines, " "+style.Render(line))
		}
	}
	add(subjectTitle(n), m.styles.heading)
	add(
		strings.Join(nonempty(n.statusLabel(), n.location(), prettyType(n.Type)), " · "),
		m.styles.brand,
	)
	if n.Type == typePullRequest {
		add(m.reviewerLine(n), lipgloss.NewStyle())
		checks := m.checkLine(n)
		if n.MergeConflict {
			checks += " · " + m.styles.failure.Bold(true).Render("Merge conflicts need resolution")
		}
		add(checks, lipgloss.NewStyle())
	}
	author := ""
	if n.Author != "" {
		author = "@" + cleanText(n.Author)
	}
	add(
		strings.Join(
			nonempty(author, cleanText(n.Reason), relativeDate(n.Updated), n.inboxState()),
			" · ",
		),
		m.styles.muted,
	)
	if len(n.Tags) > 0 {
		var tags []string
		for _, tag := range n.Tags {
			tags = append(tags, cleanText(tag.Name))
		}
		add("Tags: "+strings.Join(tags, ", "), m.styles.muted)
	}
	lines = append(lines, "")
	switch {
	case m.detailCancel != nil && m.detailID == n.GitHubID && m.detail.GitHubID != n.GitHubID:
		add("Loading description…", m.styles.muted)
	case m.detailErr != nil && m.detailID == n.GitHubID:
		add(cleanText(m.detailErr.Error()), m.styles.failure)
	case strings.TrimSpace(n.Subject.Body) == "":
		add("No cached description. Press o to open on GitHub.", m.styles.muted)
	default:
		add(cleanBody(n.Subject.Body), lipgloss.NewStyle())
	}
	return lines
}

func (m *model) listingViews() bool {
	switch m.screen {
	case pickerScreen, saveScreen, confirmScreen:
		return true
	}
	return false
}

func (m *model) viewPicker() []string {
	height := m.contentHeight()
	start := scrollStart(m.viewCursor, height, len(m.views))
	defaultSlug := defaultView(m.views)
	var lines []string
	for i := start; i < min(start+height, len(m.views)); i++ {
		v := m.views[i]
		marker := "   "
		if m.scope.Slug == v.Slug {
			marker = " ● "
		}
		count := fmt.Sprintf("%d unread ", v.UnreadCount)
		if v.Slug == defaultSlug {
			count = "default · " + count
		}
		if v.SystemView && m.screen != pickerScreen {
			// Built-ins can't be overwritten; say so while choosing a name.
			count = "built-in · " + count
		}
		line := twoSides(
			marker+cleanText(v.Name),
			count,
			m.width,
		)
		if m.viewCursor == i {
			line = m.styles.selected.Render(pad(line, m.width))
		}
		lines = append(lines, line)
	}
	return lines
}

var helpLines = []string{
	" ↑/↓        Move or scroll preview",
	" Wheel      Scroll content under pointer",
	" Space/PgDn Page down",
	" Shift+Space/PgUp Page up",
	" Home/End   Jump to top / bottom",
	" Tab, Enter Focus preview / list",
	" ←, Esc, ⌫  Back to notifications",
	" n/p        Next / previous page",
	" v          Choose a view (* sets the default)",
	" x          Select text with the mouse",
	" ⌘C         Copy highlighted text in Rex",
	" /          Edit the Octobud query",
	" ⌘V         Paste into the query or command",
	" :z4/:z24   Snooze selected notification for hours",
	" z          Snooze selected notification for 24 hours",
	" :a, :ap, :approve  Approve selected pull request",
	" :merge     Merge, auto-merge, or join merge queue",
	" :ready     Mark a draft pull request ready for review",
	" :draft     Convert a pull request back to a draft",
	" :view save Save the current query as a view",
	" m          Toggle read / unread",
	" s          Toggle star",
	" a          Archive / unarchive",
	" o          Open on GitHub",
	" r          Refresh from Octobud",
	" q          Quit from inbox",
	" j/k        Optional ↑/↓ aliases",
	"",
	" Dot: purple merged · gray draft · dim gray closed",
	"      blue ready for review · red checks failed",
	" Filled = unread · hollow = read",
	" Check data may be cached or unavailable.",
	"",
	" QUERY SYNTAX  (press / to edit)",
	" a b         Both match (AND)",
	" a OR b      Either matches; group with ( )",
	" -a, NOT a   Exclude",
	" field:x,y   Either value",
	` "two words" Quote values with spaces`,
	" words       Search title, repo, author, number",
	" Text fields match parts, so repo:cli works",
	"",
	" in:   inbox archive snoozed filtered anywhere",
	" is:   read unread starred snoozed archived muted",
	" type: PullRequest Issue Release Discussion",
	" reason: review_requested mention author",
	"       comment assign team_mention subscribed",
	" repo:owner/name  org:owner  author:  title:",
	" label:  assignee:  reviewer:  team_reviewer:",
	" tags:  state:open|closed  state_reason:",
	" merged: draft: read: archived: muted:",
	"       snoozed: filtered:  (true or false)",
	" updated:<2h  newer than 2 hours",
	" updated:>7d  older than 7 days  (m h d)",
	"",
	" in:inbox type:PullRequest draft:false",
	" (reason:mention OR reason:review_requested)",
	" -author:dependabot updated:<1d",
}

func (m *model) scrollHelp(delta int) {
	m.helpScroll = min(max(0, m.helpScroll+delta), max(0, len(helpLines)-m.contentHeight()))
}

func (m *model) sectionHeading(label string, focused bool) string {
	if focused {
		return m.styles.brand.Render(" " + label)
	}
	return m.styles.muted.Render(" " + label)
}

func scrollStart(cursor, visible, length int) int {
	return min(max(0, cursor-visible/2), max(0, length-visible))
}

func paddedLines(lines []string, width, height int) []string {
	out := make([]string, height)
	for i := range min(height, len(lines)) {
		out[i] = fit(lines[i], width)
	}
	return out
}

func cleanBody(value string) string {
	const limit = 8192 // Keep oversized webhook bodies from dominating rendering.
	truncated := len(value) > limit
	if truncated {
		end := limit
		for end > 0 && value[end]&0xc0 == 0x80 {
			end--
		}
		value = value[:end]
	}
	value = stripControls(strings.ReplaceAll(value, "\r\n", "\n"), true)
	if truncated {
		value += "\n\n[Description truncated; press o to read on GitHub.]"
	}
	return value
}

func cleanText(value string) string {
	return strings.Join(strings.Fields(stripControls(value, false)), " ")
}

func stripControls(value string, multiline bool) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\t', '\r':
			return ' '
		case '\n':
			if multiline {
				return r
			}
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, ansi.Strip(value))
}

func fit(s string, width int) string { return ansi.Truncate(s, width, "…") }

func pad(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-ansi.StringWidth(s)))
}

func twoSides(left, right string, width int) string {
	if right == "" || ansi.StringWidth(right)+12 >= width {
		return fit(left, width)
	}
	return pad(fit(left, width-ansi.StringWidth(right)-2), width-ansi.StringWidth(right)) + right
}

func nonempty(fields ...string) []string {
	var result []string
	for _, field := range fields {
		if field != "" {
			result = append(result, field)
		}
	}
	return result
}

func subjectTitle(n notification) string {
	if title := cleanText(n.Title); title != "" {
		return title
	}
	return "Untitled notification"
}

func (n notification) location() string {
	repo := cleanText(n.Repository.FullName)
	if n.Number > 0 {
		return strings.TrimSpace(fmt.Sprintf("%s #%d", repo, n.Number))
	}
	return repo
}

func (n notification) inboxState() string {
	state := "unread"
	if n.Read {
		state = "read"
	}
	var flags = []string{state}
	if n.Starred {
		flags = append(flags, "starred")
	}
	if n.Archived {
		flags = append(flags, "archived")
	}
	if n.Muted {
		flags = append(flags, "muted")
	}
	if n.SnoozedUntil.After(time.Now()) {
		flags = append(flags, "snoozed")
	}
	return strings.Join(flags, " · ")
}

func prettyType(value string) string {
	if value == typePullRequest {
		return "Pull request"
	}
	return cleanText(value)
}

func relativeDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", d/time.Minute)
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", d/time.Hour)
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd", d/(24*time.Hour))
	default:
		return t.Local().Format("Jan 2")
	}
}
