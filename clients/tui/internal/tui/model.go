package tui

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Run starts the terminal UI. It does not start a server or access local app data.
func Run(ctx context.Context, baseURL string, open func(context.Context, string) error) error {
	api, err := newClient(baseURL)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	m := newModel(ctx, api, open)
	_, err = tea.NewProgram(m, tea.WithContext(ctx)).Run()
	if m.ownsThemeSubscription {
		_, cleanupErr := fmt.Fprint(os.Stdout, ansi.ResetModeLightDark)
		if err == nil {
			err = cleanupErr
		}
	}
	return err
}

var inbox = savedView{Name: "Inbox", Slug: "inbox", Query: "in:inbox"}

type screen uint8

const (
	inboxScreen screen = iota
	pickerScreen
	searchScreen
	commandScreen
	helpScreen
	saveScreen
	confirmScreen
)

const (
	keyEnter = "enter"
	keyEsc   = "esc"
	keyDown  = "down"
	keyPgUp  = "pgup"
)

type model struct {
	ctx  context.Context
	api  *client
	open func(context.Context, string) error

	styles                 palette
	background, foreground color.Color
	ownsThemeSubscription  bool

	width, height int
	screen        screen
	helpScroll    int
	input         textinput.Model
	selectingText bool

	views         []savedView
	viewCursor    int
	viewsErr      error
	viewsSeq      uint64
	scope         savedView
	query         string
	page          notificationPage
	cursor        int
	listSeq       uint64
	listCancel    context.CancelFunc
	listErr       error
	detail        notification
	detailID      string
	detailSeq     uint64
	detailCancel  context.CancelFunc
	detailErr     error
	previewFocus  bool
	previewScroll int

	// Live updates: the backend's change stream marks the view stale, and it
	// reloads quietly once the pane is focused and idle.
	backendEvents chan backendEventMsg
	focused       bool
	stale         bool
	streamSeen    bool
	listQuiet     bool

	acting bool
	status string
	// saveTarget is the custom view awaiting overwrite confirmation.
	saveTarget savedView
	saving     bool
	// outcomes keeps each notification's latest action result, so navigating
	// away while an action runs doesn't lose what happened.
	outcomes map[string]string
}

func newModel(ctx context.Context, api *client, open func(context.Context, string) error) *model {
	input := textinput.New()
	input.Prompt = ""
	input.Placeholder = "Try: in:inbox is:unread"
	input.CharLimit = 1024
	input.SetVirtualCursor(true)
	m := &model{
		ctx:   ctx,
		api:   api,
		open:  open,
		input: input,
		scope: inbox,
		query: inbox.Query,
		views: []savedView{inbox},
		// Terminals without focus reporting never send focus events.
		focused: true,
	}
	m.updateTheme()
	return m
}

type viewsMsg struct {
	seq     uint64
	initial bool
	items   []savedView
	err     error
}

type pageMsg struct {
	seq      uint64
	selected string
	edge     int
	quiet    bool
	result   notificationPage
	err      error
}

type statusesMsg struct {
	seq   uint64
	items []notification
}

type detailMsg struct {
	seq  uint64
	item notification
	err  error
}

type actionMsg struct {
	id    string
	label string
	err   error
}

type browserMsg struct{ err error }

type selectedAction func(context.Context, *client, string) error

func (m *model) Init() tea.Cmd {
	if m.api != nil {
		m.backendEvents = make(chan backendEventMsg, 1)
		go m.api.watchChanges(m.ctx, m.backendEvents)
	}
	return tea.Batch(
		m.waitForBackend(),
		m.loadViews(true),
		queryTheme(),
		tea.Raw(ansi.RequestModeLightDark),
		watchTheme(),
	)
}

func (m *model) loadViews(initial bool) tea.Cmd {
	m.viewsSeq++
	seq, ctx, api := m.viewsSeq, m.ctx, m.api
	return func() tea.Msg {
		items, err := api.views(ctx)
		return viewsMsg{seq: seq, initial: initial, items: items, err: err}
	}
}

func (m *model) loadPage(page int, keepSelection bool) tea.Cmd {
	if m.listCancel != nil {
		m.listCancel()
	}
	m.listErr = nil
	selected := ""
	if keepSelection {
		selected = m.selected().GitHubID
	} else {
		m.page, m.cursor, m.previewFocus = notificationPage{}, 0, false
		m.clearDetail()
	}
	return m.fetchPage(page, selected, 0, false)
}

// turnPage continues wheel scrolling across a page boundary. The current page
// stays visible while the next one loads, and the cursor lands on the item
// adjacent to where it was: the first item going down, the last going up.
// Wheel events during the load are ignored so a fast scroll moves one page.
func (m *model) turnPage(step int) tea.Cmd {
	page := m.page.Page + step
	if m.listCancel != nil || m.page.Page < 1 || page < 1 || page > m.page.lastPage() {
		return nil
	}
	m.listErr, m.status = nil, ""
	return m.fetchPage(page, "", step, false)
}

// fetchPage loads a page. edge > 0 selects its first item, edge < 0 its last;
// otherwise the item with GitHub ID selected stays selected when present.
// quiet reloads keep the preview and don't show loading text.
func (m *model) fetchPage(page int, selected string, edge int, quiet bool) tea.Cmd {
	// Any load started now reads current data, so earlier changes are covered.
	m.stale, m.listQuiet = false, quiet
	m.listSeq++
	ctx, cancel := context.WithCancel(m.ctx)
	m.listCancel = cancel
	seq, api, query, repos := m.listSeq, m.api, m.query, m.scope.RepositoryIDs
	return func() tea.Msg {
		result, err := api.list(ctx, query, repos, page)
		// An archive, or changes in the desktop app, can remove the last page.
		if err == nil && page > result.lastPage() {
			result, err = api.list(ctx, query, repos, result.lastPage())
		}
		return pageMsg{
			seq: seq, selected: selected, edge: edge, quiet: quiet, result: result, err: err,
		}
	}
}

func (m *model) clearDetail() {
	if m.detailCancel != nil {
		m.detailCancel()
		m.detailCancel = nil
	}
	m.detailSeq++
	m.detail, m.detailID, m.detailErr, m.previewScroll = notification{}, "", nil, 0
}

func (m *model) loadDetail(force bool) tea.Cmd {
	id := m.selected().GitHubID
	if id == "" || (!m.wide() && !m.previewFocus) || (!force && id == m.detailID) {
		return nil
	}
	m.clearDetail()
	m.detailID = id
	ctx, cancel := context.WithCancel(m.ctx)
	m.detailCancel = cancel
	seq, api := m.detailSeq, m.api
	return func() tea.Msg {
		item, err := api.detail(ctx, id)
		return detailMsg{seq: seq, item: item, err: err}
	}
}

func (m *model) selected() notification {
	if m.cursor >= 0 && m.cursor < len(m.page.Items) {
		return m.page.Items[m.cursor]
	}
	return notification{}
}

func (m *model) refresh() tea.Cmd {
	m.status = ""
	return tea.Batch(m.loadViews(false), m.loadPage(max(m.page.Page, 1), true))
}

func (m *model) selectView(view savedView) tea.Cmd {
	m.scope, m.query, m.status, m.screen = view, view.Query, "", inboxScreen
	return m.loadPage(1, false)
}

func (m *model) applyViews(msg viewsMsg) tea.Cmd {
	if msg.seq != m.viewsSeq {
		return nil
	}
	m.viewsErr = msg.err
	if len(msg.items) > 0 {
		highlighted := m.views[clampIndex(m.viewCursor, len(m.views))].Slug
		m.views = msg.items
		m.viewCursor = max(
			0,
			slices.IndexFunc(m.views, func(v savedView) bool { return v.Slug == highlighted }),
		)
	}
	if msg.initial && m.listSeq == 0 {
		for _, view := range m.views {
			if view.IsDefault {
				return m.selectView(view)
			}
		}
		for _, view := range m.views {
			if view.Slug == inbox.Slug {
				return m.selectView(view)
			}
		}
		return m.selectView(inbox)
	}
	return nil
}

func (m *model) applyPage(msg pageMsg) tea.Cmd {
	if msg.seq != m.listSeq {
		return nil
	}
	m.listCancel()
	m.listCancel = nil
	m.listErr = msg.err
	if msg.err != nil {
		return nil
	}
	m.page = msg.result
	if index := slices.IndexFunc(
		m.page.Items,
		func(n notification) bool { return n.GitHubID == msg.selected },
	); index >= 0 {
		m.cursor = index
	}
	switch {
	case msg.edge > 0:
		m.cursor = 0
	case msg.edge < 0:
		m.cursor = len(m.page.Items) - 1
	}
	m.cursor = clampIndex(m.cursor, len(m.page.Items))
	if len(m.page.Items) == 0 {
		m.previewFocus = false
		m.clearDetail()
	}
	var detail tea.Cmd
	if msg.quiet {
		detail = m.refreshDetail()
	} else {
		detail = m.loadDetail(true)
	}
	return tea.Batch(detail, m.loadStatuses())
}

func (m *model) applyDetail(msg detailMsg) {
	if msg.seq == m.detailSeq && m.detailCancel != nil {
		m.detailCancel()
		m.detailCancel = nil
		if msg.err == nil || m.detail.GitHubID != m.detailID {
			m.detail, m.detailErr = msg.item, msg.err
		} // A failed background re-read keeps showing the last good preview.
		m.scrollPreview(0)
		n := m.selected()
		m.detail.State, m.detail.Merged, m.detail.Draft = n.State, n.Merged, n.Draft
		m.detail.ChecksState, m.detail.Checks, m.detail.Comments = n.ChecksState, n.Checks, n.Comments
		m.detail.MergeConflict = n.MergeConflict
	}
}

func (m *model) loadStatuses() tea.Cmd {
	if !slices.ContainsFunc(
		m.page.Items,
		func(n notification) bool { return n.Type == typePullRequest },
	) {
		return nil
	}
	seq, items, ctx, api := m.listSeq, slices.Clone(m.page.Items), m.ctx, m.api
	return func() tea.Msg {
		api.enrichStatuses(ctx, items)
		return statusesMsg{seq: seq, items: items}
	}
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tea.FocusMsg:
		m.focused = true
	case tea.BlurMsg:
		m.focused = false
	}
	var cmd tea.Cmd
	if event, ok := msg.(backendEventMsg); ok {
		cmd = m.onBackendEvent(event)
	} else {
		cmd = m.update(msg)
	}
	// One place to catch up: after a change arrives, a load or action
	// finishes, or the pane regains focus.
	if m.shouldReconcile() {
		cmd = tea.Batch(cmd, m.reconcile())
	}
	return m, cmd
}

func (m *model) update(msg tea.Msg) tea.Cmd {
	if handled, cmd := m.themeMessage(msg); handled {
		return cmd
	}
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.input.SetWidth(max(1, m.width-6))
		m.scrollPreview(0)
		m.scrollHelp(0)
		cmd = m.loadDetail(false)
	case viewsMsg:
		cmd = m.applyViews(msg)
	case pageMsg:
		cmd = m.applyPage(msg)
	case statusesMsg:
		if msg.seq == m.listSeq {
			m.page.Items = msg.items
			if m.detail.GitHubID == m.selected().GitHubID {
				n := m.selected()
				m.detail.State, m.detail.Merged, m.detail.Draft = n.State, n.Merged, n.Draft
				m.detail.ChecksState, m.detail.Checks, m.detail.Comments = n.ChecksState, n.Checks, n.Comments
				m.detail.MergeConflict = n.MergeConflict
			}
		}
	case detailMsg:
		m.applyDetail(msg)
	case viewSavedMsg:
		cmd = m.applySavedView(msg)
	case viewDefaultMsg:
		cmd = m.applyViewDefault(msg)
	case actionMsg:
		m.acting = false
		outcome := msg.label
		if msg.err != nil {
			outcome = msg.err.Error()
		} else {
			cmd = m.refresh()
		}
		m.setOutcome(msg.id, outcome)
		// The footer follows the selection; show the result now only if the
		// acted-on item is still selected. Otherwise it appears on return.
		if msg.id == m.selected().GitHubID {
			m.status = outcome
		}
	case browserMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("Could not open GitHub: %v", msg.err)
		}
	case tea.MouseClickMsg:
		cmd = m.click(msg)
	case tea.MouseWheelMsg:
		cmd = m.wheel(msg)
	case tea.KeyPressMsg:
		cmd = m.key(msg)
	default:
		cmd = m.updateInput(msg)
	}
	return cmd
}

func (m *model) updateInput(msg tea.Msg) tea.Cmd {
	if m.screen != searchScreen && m.screen != commandScreen && m.screen != saveScreen {
		return nil
	}
	if paste, ok := msg.(tea.PasteMsg); ok {
		// Keep terminal clipboard input single-line and free of escape sequences.
		paste.Content = stripControls(paste.Content, false)
		msg = paste
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return cmd
}

func (m *model) key(key tea.KeyPressMsg) tea.Cmd {
	k := key.String()
	if k == "ctrl+c" {
		return tea.Quit
	}
	if m.selectingText {
		if k == keyEsc || k == "x" {
			m.selectingText = false
		}
		return nil
	}
	if k == "x" && !m.typing() {
		m.selectingText = true
		return nil
	}
	switch m.screen {
	case saveScreen:
		return m.saveKey(k, key)
	case confirmScreen:
		return m.confirmKey(k)
	case searchScreen:
		switch k {
		case keyEsc, keyEnter:
			m.input.Blur()
			m.screen = inboxScreen
			if k == keyEnter {
				m.query = strings.TrimSpace(m.input.Value())
				m.status = ""
				return m.loadPage(1, false)
			}
		default:
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(key)
			return cmd
		}
	case commandScreen:
		switch k {
		case keyEsc:
			m.input.Blur()
			m.screen = inboxScreen
		case keyEnter:
			m.input.Blur()
			m.screen = inboxScreen
			return m.runCommand(m.input.Value())
		default:
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(key)
			return cmd
		}
	case pickerScreen:
		return m.pickerKey(k)
	case helpScreen:
		switch k {
		case "?", keyEsc, "q", keyEnter:
			m.screen = inboxScreen
		default:
			if step, ok := scrollStep(k, m.contentHeight()-1, len(helpLines)); ok {
				m.scrollHelp(step)
			}
		}
	default:
		return m.inboxKey(k)
	}
	return nil
}

func (m *model) pickerKey(key string) tea.Cmd {
	switch key {
	case keyEsc, "v", "q":
		m.screen = inboxScreen
	case keyEnter:
		return m.selectView(m.views[m.viewCursor])
	case "*":
		return m.setDefaultView()
	default:
		if step, ok := scrollStep(key, m.contentHeight()-1, len(m.views)); ok {
			m.viewCursor = clampIndex(m.viewCursor+step, len(m.views))
		}
	}
	return nil
}

func (m *model) inboxKey(key string) tea.Cmd {
	switch key {
	case "q":
		return tea.Quit
	case "?":
		m.screen, m.helpScroll = helpScreen, 0
	case "v":
		m.screen, m.status = pickerScreen, ""
		m.viewCursor = max(
			0,
			slices.IndexFunc(m.views, func(v savedView) bool { return v.Slug == m.scope.Slug }),
		)
	case "/":
		m.screen = searchScreen
		m.input.Placeholder = "Try: in:inbox is:unread"
		m.input.SetValue(stripControls(m.query, false))
		m.input.CursorEnd()
		return m.input.Focus()
	case ":":
		m.screen = commandScreen
		m.input.SetValue("")
		m.input.Placeholder = "z24, a, merge, ready, draft, view save"
		return m.input.Focus()
	case "r":
		if !m.acting {
			return m.refresh()
		}
	case keyEsc, "left", "backspace":
		m.previewFocus = false
	case keyEnter, "tab":
		if m.selected().GitHubID != "" {
			m.previewFocus = !m.previewFocus
			return m.loadDetail(false)
		}
	default:
		return m.triageKey(key)
	}
	return nil
}

func (m *model) triageKey(key string) tea.Cmd {
	switch key {
	case "o":
		return m.openSelected()
	case "z":
		return m.snoozeSelected(24)
	case "m", "s", "a":
		return m.actOnSelected(key)
	case "n", "p":
		page := m.page.Page - 1
		if key == "n" {
			page = m.page.Page + 1
		}
		if m.listCancel == nil && page >= 1 && page <= m.page.lastPage() {
			m.status = ""
			return m.loadPage(page, false)
		}
	default:
		return m.move(key)
	}
	return nil
}

func (m *model) openSelected() tea.Cmd {
	n := m.selected()
	if n.GitHubID == "" || m.open == nil {
		return nil
	}
	link := n.webURL()
	if m.detail.GitHubID == n.GitHubID && m.detail.webURL() != "" {
		link = m.detail.webURL()
	}
	if link == "" {
		m.status = "No GitHub link is available for this notification"
		return nil
	}
	ctx, open := m.ctx, m.open
	return func() tea.Msg { return browserMsg{err: open(ctx, link)} }
}

func (m *model) runCommand(value string) tea.Cmd {
	command := strings.Join(strings.Fields(strings.ToLower(value)), " ")
	switch command {
	case "a", "ap", "approve":
		return m.pullRequestAction("approve")
	case "merge":
		return m.pullRequestAction("merge")
	case "ready":
		return m.pullRequestAction("ready")
	case "draft":
		return m.pullRequestAction("draft")
	case "z":
		return m.snoozeSelected(24)
	case "view save":
		return m.startSaveView()
	}
	if hours, err := strconv.Atoi(strings.TrimPrefix(command, "z")); err == nil &&
		strings.HasPrefix(command, "z") && hours > 0 && hours <= 24*365 {
		return m.snoozeSelected(hours)
	}
	m.status = "Unknown command: :" + command + " (try :z24, :approve, :merge, :ready, :draft, or :view save)"
	return nil
}

func (m *model) snoozeSelected(hours int) tea.Cmd {
	return m.runSelectedAction(
		fmt.Sprintf("Snoozed for %d hours", hours),
		func(ctx context.Context, api *client, id string) error {
			return api.snooze(ctx, id, time.Now().Add(time.Duration(hours)*time.Hour))
		},
	)
}

func (m *model) pullRequestAction(action string) tea.Cmd {
	if m.selected().Type != typePullRequest {
		m.status = "This action is only available for pull requests"
		return nil
	}
	return m.runSelectedActionWithResult(
		func(ctx context.Context, api *client, id string) (string, error) {
			return api.pullRequestAction(ctx, id, action)
		},
	)
}

func (m *model) runSelectedAction(label string, action selectedAction) tea.Cmd {
	return m.runSelectedActionWithResult(
		func(ctx context.Context, api *client, id string) (string, error) {
			return label, action(ctx, api, id)
		},
	)
}

func (m *model) runSelectedActionWithResult(
	action func(context.Context, *client, string) (string, error),
) tea.Cmd {
	n := m.selected()
	if m.acting || m.listCancel != nil || m.listErr != nil || n.GitHubID == "" {
		return nil
	}
	m.acting, m.status = true, "Applying action…"
	ctx, api, id := m.ctx, m.api, n.GitHubID
	m.setOutcome(id, m.status)
	return func() tea.Msg {
		label, err := action(ctx, api, id)
		return actionMsg{id: id, label: label, err: err}
	}
}

func (m *model) actOnSelected(key string) tea.Cmd {
	n := m.selected()
	if m.acting || m.listCancel != nil || m.listErr != nil || n.GitHubID == "" {
		return nil
	}
	action, label := "", ""
	switch key {
	case "m":
		action, label = "mark-read", "Marked read"
		if n.Read {
			action, label = "mark-unread", "Marked unread"
		}
	case "s":
		action, label = "star", "Starred"
		if n.Starred {
			action, label = "unstar", "Unstarred"
		}
	case "a":
		action, label = "archive", "Archived"
		if n.Archived {
			action, label = "unarchive", "Unarchived"
		}
	}
	return m.runSelectedAction(label, func(ctx context.Context, api *client, id string) error {
		return api.act(ctx, id, action)
	})
}

func (m *model) setOutcome(id, outcome string) {
	if id == "" {
		return
	}
	if m.outcomes == nil {
		m.outcomes = make(map[string]string)
	}
	m.outcomes[id] = outcome
}

// statusText prefers transient feedback, then the selected item's last outcome.
func (m *model) statusText() string {
	if m.status != "" {
		return m.status
	}
	return m.outcomes[m.selected().GitHubID]
}

// typing reports screens where printable keys belong to a prompt, not shortcuts.
func (m *model) typing() bool {
	switch m.screen {
	case searchScreen, commandScreen, saveScreen, confirmScreen:
		return true
	}
	return false
}

func clampIndex(index, length int) int { return max(0, min(index, length-1)) }
