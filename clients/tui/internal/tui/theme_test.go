package tui

import (
	"image/color"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestPaletteContrast(t *testing.T) {
	require.InDelta(t, 21, contrast(color.White, color.Black), 0.0001)
	backgrounds := []color.Color{
		lipgloss.Color("#fdf6e3"),
		lipgloss.Color("#282a36"),
		lipgloss.Color("#123456"),
	}
	for value := 0; value <= 255; value++ {
		backgrounds = append(
			backgrounds,
			color.NRGBA{R: uint8(value), G: uint8(value), B: uint8(value), A: 255},
		)
	}
	for _, bg := range backgrounds {
		p := newPalette(bg)
		for _, style := range []lipgloss.Style{p.brand, p.muted, p.attention, p.failure, p.merged, p.draft, p.closed, p.ready, p.success} {
			fg := style.GetForeground()
			require.NotNil(t, fg)
			require.GreaterOrEqual(
				t,
				contrast(fg, bg),
				4.5,
				"foreground %v / background %v",
				fg,
				bg,
			)
			require.False(t, style.GetFaint(), "dimming invalidates the contrast calculation")
		}
	}
}

func TestThemeUpdates(t *testing.T) {
	m := newModel(t.Context(), nil, nil)
	require.Equal(
		t,
		lipgloss.NoColor{},
		m.styles.merged.GetForeground(),
		"inherit until the background is known",
	)
	m.Update(tea.BackgroundColorMsg{Color: color.Black})
	dark := m.styles.merged.GetForeground()
	m.Update(tea.BackgroundColorMsg{Color: color.White})
	light := m.styles.merged.GetForeground()
	require.NotEqual(t, dark, light)
	require.GreaterOrEqual(t, contrast(dark, color.Black), 4.5)
	require.GreaterOrEqual(t, contrast(light, color.White), 4.5)
	for _, msg := range []tea.Msg{uv.DarkColorSchemeEvent{}, uv.LightColorSchemeEvent{}, tea.FocusMsg{}, themeTick{}} {
		_, cmd := m.Update(msg)
		require.NotNil(t, cmd)
	}
	_, cmd := m.Update(tea.ModeReportMsg{Mode: ansi.ModeLightDark, Value: ansi.ModeReset})
	require.NotNil(t, cmd)
	require.True(t, m.ownsThemeSubscription)
	_, cmd = m.Update(tea.ModeReportMsg{Mode: ansi.ModeLightDark, Value: ansi.ModeSet})
	require.Nil(t, cmd, "don't change an existing subscription")
	view := m.View()
	require.Nil(t, view.BackgroundColor, "never change Rex's theme")
	require.Nil(t, view.ForegroundColor)
	require.True(t, view.ReportFocus)
}

func TestPreviewBackKeys(t *testing.T) {
	for _, width := range []int{60, 130} {
		for _, key := range []string{"left", "backspace", keyEsc} {
			m := newModel(t.Context(), nil, nil)
			m.width, m.height = width, 24
			m.page.Items = []notification{{GitHubID: "1"}, {GitHubID: "2"}}
			m.cursor, m.previewFocus, m.previewScroll = 1, true, 7
			m.inboxKey(key)
			require.False(t, m.previewFocus)
			require.Equal(t, 1, m.cursor)
			require.Equal(t, 7, m.previewScroll)
			require.Equal(t, inboxScreen, m.screen)
		}
	}
	m := newModel(t.Context(), nil, nil)
	m.screen = searchScreen
	m.input.SetValue("foo")
	m.input.Focus()
	m.key(tea.KeyPressMsg{Code: tea.KeyBackspace})
	require.Equal(t, "fo", m.input.Value(), "backspace edits the query, not navigation")
}

func TestStatusPriorityAndNonColorLabels(t *testing.T) {
	for _, tc := range []struct {
		n     notification
		kind  subjectStatus
		label string
	}{
		{notification{Merged: true, Draft: true, ChecksState: "FAILURE"}, statusMerged, "Merged"},
		{notification{State: "closed", ChecksState: "FAILURE"}, statusClosed, "Closed"},
		{notification{State: "open", Draft: true, ChecksState: "FAILURE"}, statusDraft, "Draft"},
		{notification{State: "open", ChecksState: "FAILURE"}, statusFailed, "Checks failed"},
		{notification{State: "open", ChecksState: "ERROR"}, statusFailed, "Checks failed"},
		{notification{State: "open", ChecksState: "PENDING"}, statusReady, "Ready for review"},
		{notification{State: "open"}, statusReady, "Ready for review"},
		{notification{}, statusUnknown, "Status unknown"},
	} {
		n := tc.n
		n.Type = typePullRequest
		require.Equal(t, tc.kind, n.statusKind())
		require.Equal(t, tc.label, n.statusLabel())
	}
	m := newModel(t.Context(), nil, nil)
	m.width, m.height = 80, 24
	n := notification{Type: typePullRequest, Merged: true, GitHubID: "1"}
	m.page.Items = []notification{n}
	require.Contains(t, ansi.Strip(m.View().Content), "Merged", "status isn't color-only")
	require.Equal(t, "●", ansi.Strip(m.statusDot(n)))
	n.Read = true
	require.Equal(t, "○", ansi.Strip(m.statusDot(n)))
	n.Merged, n.State = false, "open"
	require.Equal(t, "Checks: unknown", m.checkLine(n))
}

func TestDraftAndClosedDotsDiffer(t *testing.T) {
	for name, bg := range map[string]color.Color{
		"black":       color.Black,
		"white":       color.White,
		"github dark": color.NRGBA{R: 0x0d, G: 0x11, B: 0x17, A: 255},
		"solarized":   color.NRGBA{R: 0xfd, G: 0xf6, B: 0xe3, A: 255},
	} {
		p := newPalette(bg)
		draft, closed := p.draft.GetForeground(), p.closed.GetForeground()
		require.GreaterOrEqual(t, contrast(draft, bg), draftContrast, name)
		require.GreaterOrEqual(t, contrast(closed, bg), minContrast, name)
		// Drafts stand out; closed PRs recede, but both stay readable.
		require.Greater(t, contrast(draft, bg), contrast(closed, bg)+1.5, name)
		require.GreaterOrEqual(t, contrast(draft, closed), 1.3, "%s: the grays must look different", name)
	}

	// Unknown terminal colors: closed is dimmed relative to drafts.
	p := newPalette(nil)
	require.True(t, p.closed.GetFaint())
	require.False(t, p.draft.GetFaint())

	m := newModel(t.Context(), nil, nil)
	m.background = color.Black
	m.updateTheme()
	draft := notification{Type: typePullRequest, State: "open", Draft: true}
	closed := notification{Type: typePullRequest, State: "closed"}
	require.NotEqual(t, m.statusDot(draft), m.statusDot(closed))
	require.Equal(t, "Draft", draft.statusLabel())
	require.Equal(t, "Closed", closed.statusLabel(), "status isn't color-only")
}
