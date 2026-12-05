package tui

import tea "charm.land/bubbletea/v2"

func scrollStep(key string, page, length int) (int, bool) {
	switch key {
	case keyDown, "j":
		return 1, true
	case "up", "k":
		return -1, true
	case "pgdown", "space":
		return max(1, page), true
	case keyPgUp, "shift+space":
		return -max(1, page), true
	case "home":
		return -length, true
	case "end":
		return length, true
	default:
		return 0, false
	}
}

func (m *model) move(key string) tea.Cmd {
	page, length := m.visibleRows(), len(m.page.Items)
	if m.previewFocus {
		page, length = m.contentHeight()-2, len(m.previewLines())
	}
	step, ok := scrollStep(key, page, length)
	if !ok {
		return nil
	}
	if m.previewFocus {
		m.scrollPreview(step)
		return nil
	}
	return m.moveCursor(step)
}

func (m *model) moveCursor(step int) tea.Cmd {
	return m.selectNotification(clampIndex(m.cursor+step, len(m.page.Items)))
}

// click selects a view or notification with a primary click. It deliberately
// never opens a link or focuses the preview; keyboard Enter/Tab preserve those
// explicit actions.
func (m *model) click(msg tea.MouseClickMsg) tea.Cmd {
	if m.selectingText || msg.Button != tea.MouseLeft || m.width < 24 || m.height < 10 ||
		msg.X < 0 || msg.X >= m.width || msg.Y < 3 || msg.Y >= 3+m.contentHeight() {
		return nil
	}
	if m.screen == pickerScreen {
		// Unlike notifications, each view takes one row and there is no section
		// heading. Content begins immediately below the divider on row 3.
		start := scrollStart(m.viewCursor, m.contentHeight(), len(m.views))
		index := start + msg.Y - 3
		if index >= len(m.views) {
			return nil
		}
		return m.selectView(m.views[index])
	}
	if m.screen != inboxScreen || msg.Y < 4 {
		return nil
	}
	if m.wide() && msg.X >= m.listWidth() {
		return nil
	}
	if !m.wide() && m.previewFocus {
		return nil
	}
	start := scrollStart(m.cursor, m.visibleRows(), len(m.page.Items))
	index := start + (msg.Y-4)/2
	if index < 0 || index >= len(m.page.Items) {
		return nil
	}
	m.previewFocus = false
	return m.selectNotification(index)
}

func (m *model) selectNotification(index int) tea.Cmd {
	if index == m.cursor {
		return nil
	}
	m.cursor = index
	m.status = ""
	m.clearDetail()
	return m.loadDetail(false)
}

func (m *model) wheel(msg tea.MouseWheelMsg) tea.Cmd {
	// Scroll the content under the pointer, not Rex's scrollback. Ignore
	// headers, footers, the divider, and horizontal trackpad gestures.
	if m.selectingText || m.width < 24 || m.height < 10 || msg.X < 0 || msg.X >= m.width ||
		msg.Y < 3 || msg.Y >= 3+m.contentHeight() {
		return nil
	}
	step := 1
	switch msg.Button {
	case tea.MouseWheelUp:
		step = -1
	case tea.MouseWheelDown:
	default:
		return nil
	}
	switch m.screen {
	case searchScreen, commandScreen, saveScreen, confirmScreen:
		return nil
	case helpScreen:
		m.scrollHelp(step * 3)
	case pickerScreen:
		m.viewCursor = clampIndex(m.viewCursor+step, len(m.views))
	default:
		if m.wide() {
			switch {
			case msg.X < m.listWidth():
				return m.wheelList(step)
			case msg.X >= m.listWidth()+3:
				m.scrollPreview(step * 3)
			}
		} else if m.previewFocus {
			m.scrollPreview(step * 3)
		} else {
			return m.wheelList(step)
		}
	}
	return nil
}

// wheelList moves one item, continuing onto the adjacent page at either end.
func (m *model) wheelList(step int) tea.Cmd {
	last := len(m.page.Items) - 1
	if (step > 0 && m.cursor == last) || (step < 0 && m.cursor == 0) {
		return m.turnPage(step)
	}
	return m.moveCursor(step)
}
