package tui

import (
	"image/color"
	"math"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

type palette struct {
	brand, heading, muted, selected, attention, failure lipgloss.Style
	merged, draft, closed, ready, success               lipgloss.Style
}

// Status contrast targets. Closed PRs sit at the readable minimum; drafts are
// raised to AAA so the two grays are easy to tell apart on light and dark themes.
const (
	minContrast   = 4.5
	draftContrast = 7.0
)

func newPalette(background color.Color) palette {
	styleAt := func(hex string, target float64) lipgloss.Style {
		s := lipgloss.NewStyle()
		if background != nil {
			s = s.Foreground(contrastingAt(lipgloss.Color(hex), background, target))
		}
		return s
	}
	style := func(hex string) lipgloss.Style { return styleAt(hex, minContrast) }
	closed := style("#737373")
	if background == nil {
		// Without the terminal's colors, dim closed PRs relative to drafts.
		closed = closed.Faint(true)
	}
	// Before OSC 11 replies, inherit terminal colors rather than guessing a mode.
	return palette{
		brand: style("#2563eb").Bold(true), heading: lipgloss.NewStyle().Bold(true),
		muted: style("#737373"), selected: lipgloss.NewStyle().Reverse(true),
		attention: style("#a16207"), failure: style("#dc2626"),
		merged: style("#9333ea"), draft: styleAt("#737373", draftContrast), closed: closed,
		ready:   style("#2563eb"),
		success: style("#15803d"),
	}
}

// WCAG 2.x relative luminance and contrast, not HSL brightness. Explicit
// foregrounds target normal-text AA (4.5:1), including the small status dots.
func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	linear := func(v uint32) float64 {
		x := float64(v) / 65535
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

func contrast(a, b color.Color) float64 {
	light, dark := luminance(a), luminance(b)
	return (max(light, dark) + 0.05) / (min(light, dark) + 0.05)
}

func contrasting(foreground, background color.Color) color.Color {
	return contrastingAt(foreground, background, minContrast)
}

// contrastingAt returns foreground, or the nearest color toward black or white
// that reaches target contrast against background.
func contrastingAt(foreground, background color.Color, target float64) color.Color {
	if contrast(foreground, background) >= target {
		return foreground
	}
	// Move toward the higher-contrast endpoint, preserving hue as far as possible.
	end := color.NRGBA{A: 255}
	if contrast(color.White, background) > contrast(color.Black, background) {
		end.R, end.G, end.B = 255, 255, 255
	}
	r, g, b, _ := foreground.RGBA()
	for step := 1; step <= 255; step++ {
		mix := func(start uint32, target uint8) uint8 {
			return uint8(
				math.Round(
					float64(start>>8) + (float64(target)-float64(start>>8))*float64(step)/255,
				),
			)
		}
		candidate := color.NRGBA{R: mix(r, end.R), G: mix(g, end.G), B: mix(b, end.B), A: 255}
		if contrast(candidate, background) >= target {
			return candidate
		}
	}
	return end
}

func (m *model) updateTheme() {
	m.styles = newPalette(m.background)
	state := textinput.StyleState{
		Placeholder: m.styles.muted, Suggestion: m.styles.muted,
		Prompt: m.styles.brand, Text: lipgloss.NewStyle(),
	}
	m.input.SetStyles(textinput.Styles{Focused: state, Blurred: state})
}

// Keep the terminal's own background and foreground unless its text contrast
// needs correction. Never set the terminal palette or force an app background.
func (m *model) readableText(body string) string {
	if m.foreground != nil && m.background != nil && contrast(m.foreground, m.background) < 4.5 {
		return lipgloss.NewStyle().Foreground(contrasting(m.foreground, m.background)).Render(body)
	}
	return body
}

func (m *model) themeMessage(msg tea.Msg) (bool, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		if msg.Color != nil {
			m.background = msg.Color
			m.updateTheme()
		}
	case tea.ForegroundColorMsg:
		m.foreground = msg.Color
	case tea.ModeReportMsg:
		if msg.Mode == ansi.ModeLightDark && msg.Value.IsReset() && !m.ownsThemeSubscription {
			m.ownsThemeSubscription = true
			return true, tea.Raw(ansi.SetModeLightDark)
		}
	case uv.DarkColorSchemeEvent, uv.LightColorSchemeEvent, tea.FocusMsg:
		// The terminal's actual colors take precedence over the OS preference.
		return true, queryTheme()
	case themeTick:
		return true, tea.Batch(queryTheme(), watchTheme())
	default:
		return false, nil
	}
	return true, nil
}

type themeTick struct{}

func watchTheme() tea.Cmd {
	// Fallback for terminals that don't send OSC updates or mode 2031 events,
	// and for custom palette changes that don't change light/dark preference.
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg { return themeTick{} })
}

func queryTheme() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, tea.RequestForegroundColor)
}
