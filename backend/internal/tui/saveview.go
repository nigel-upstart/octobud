package tui

import (
	"regexp"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// viewSavedMsg reports the result of creating or overwriting a saved view.
type viewSavedMsg struct {
	view savedView
	err  error
}

// startSaveView opens the name prompt above the current view list. A custom
// view's name is prefilled, so Enter then y overwrites it with the current query.
func (m *model) startSaveView() tea.Cmd {
	if strings.TrimSpace(m.query) == "" {
		m.status = "Enter a query with / before saving a view"
		return nil
	}
	m.screen, m.saveTarget, m.status = saveScreen, savedView{}, ""
	m.viewCursor = max(0, slices.IndexFunc(m.views, func(v savedView) bool {
		return v.Slug == m.scope.Slug
	}))
	name := ""
	if !m.scope.SystemView && m.scope.ID != "" {
		name = m.scope.Name
	}
	m.input.Placeholder = "View name"
	m.input.SetValue(name)
	m.input.CursorEnd()
	return m.input.Focus()
}

func (m *model) saveKey(k string, key tea.KeyPressMsg) tea.Cmd {
	switch k {
	case keyEsc:
		m.input.Blur()
		m.screen, m.status = inboxScreen, ""
		return nil
	case keyEnter:
		return m.submitViewName()
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(key)
	m.status = ""
	return cmd
}

// submitViewName matches names the way the backend does (by slug), so the
// overwrite prompt appears exactly when a create would conflict.
func (m *model) submitViewName() tea.Cmd {
	name := strings.TrimSpace(m.input.Value())
	slug := slugify(name)
	if slug == "" {
		m.status = "Enter a name with at least one letter or number"
		return nil
	}
	index := slices.IndexFunc(m.views, func(v savedView) bool { return v.Slug == slug })
	if index < 0 {
		return m.saveView(savedView{}, name)
	}
	existing := m.views[index]
	m.viewCursor = index
	if existing.SystemView || existing.ID == "" {
		m.status = cleanText(existing.Name) + " is a built-in view. Choose another name."
		return nil
	}
	m.input.Blur()
	m.screen, m.saveTarget = confirmScreen, existing
	return nil
}

func (m *model) confirmKey(k string) tea.Cmd {
	switch k {
	case "y":
		return m.saveView(m.saveTarget, m.saveTarget.Name)
	case "n", keyEsc:
		// Back to the name prompt, keeping the typed name for editing.
		m.screen, m.saveTarget = saveScreen, savedView{}
		return m.input.Focus()
	}
	return nil
}

func (m *model) saveView(target savedView, name string) tea.Cmd {
	if m.saving {
		return nil
	}
	m.input.Blur()
	m.saving, m.screen, m.saveTarget = true, inboxScreen, savedView{}
	m.status = "Saving view…"
	ctx, api, query := m.ctx, m.api, strings.TrimSpace(m.query)
	repos := slices.Clone(m.scope.RepositoryIDs)
	return func() tea.Msg {
		view, err := api.saveView(ctx, target.ID, name, query, repos)
		return viewSavedMsg{view: view, err: err}
	}
}

func (m *model) applySavedView(msg viewSavedMsg) tea.Cmd {
	m.saving = false
	if msg.err != nil {
		m.status = "Could not save view: " + msg.err.Error()
		return nil
	}
	// Switch to the saved view, then refresh the list so pickers show it.
	cmd := m.selectView(msg.view)
	m.status = "Saved view " + cleanText(msg.view.Name)
	return tea.Batch(cmd, m.loadViews(false))
}

var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9]+`)

// slugify derives a view's slug from its name the way the backend does:
// lowercase, runs of anything but a-z and 0-9 become one hyphen, and leading
// and trailing hyphens are dropped.
func slugify(name string) string {
	return strings.Trim(nonAlphanumeric.ReplaceAllString(strings.ToLower(name), "-"), "-")
}
