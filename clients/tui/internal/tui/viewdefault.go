package tui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/octobud-hq/octobud/clients/tui/internal/tui/apitypes"
)

// viewDefaultMsg reports the result of choosing the startup view.
type viewDefaultMsg struct {
	name string
	err  error
}

// defaultView returns the view the apps open to: the first saved view marked
// default, otherwise Inbox. This matches the desktop app.
func defaultView(views []savedView) string {
	for _, v := range views {
		if v.IsDefault && !v.SystemView {
			return v.Slug
		}
	}
	return inbox.Slug
}

// setViewDefault sets one saved view's default flag, leaving the rest unchanged.
func (c *client) setViewDefault(ctx context.Context, id string, isDefault bool) error {
	payload, err := json.Marshal(apitypes.ViewsUpdateViewRequest{IsDefault: &isDefault})
	if err != nil {
		return err
	}
	return c.requestBody(
		ctx, http.MethodPut, "views/"+url.PathEscape(id), nil, bytes.NewReader(payload), nil,
	)
}

// makeDefault makes target the only default. Other defaults are cleared first,
// so there is never more than one; choosing Inbox clears them all.
func (c *client) makeDefault(ctx context.Context, views []savedView, target savedView) error {
	for _, v := range views {
		if v.IsDefault && !v.SystemView && v.ID != target.ID {
			if err := c.setViewDefault(ctx, v.ID, false); err != nil {
				return err
			}
		}
	}
	if target.SystemView || target.IsDefault {
		return nil
	}
	return c.setViewDefault(ctx, target.ID, true)
}

func (m *model) setDefaultView() tea.Cmd {
	if m.saving || len(m.views) == 0 {
		return nil
	}
	target := m.views[clampIndex(m.viewCursor, len(m.views))]
	if target.SystemView && target.Slug != inbox.Slug {
		m.status = "Only Inbox and saved views can be the default view"
		return nil
	}
	if target.ID == "" && target.Slug != inbox.Slug {
		m.status = "This view can't be the default"
		return nil
	}
	if defaultView(m.views) == target.Slug {
		m.status = cleanText(target.Name) + " is already the default view"
		return nil
	}
	m.saving, m.status = true, "Setting default view…"
	ctx, api, views, name := m.ctx, m.api, append([]savedView(nil), m.views...), target.Name
	return func() tea.Msg {
		return viewDefaultMsg{name: name, err: api.makeDefault(ctx, views, target)}
	}
}

func (m *model) applyViewDefault(msg viewDefaultMsg) tea.Cmd {
	m.saving = false
	if msg.err != nil {
		m.status = "Could not set default view: " + msg.err.Error()
	} else {
		m.status = strings.TrimSpace(cleanText(msg.name)) + " is now the default view"
	}
	return m.loadViews(false)
}
