// Package tui implements the terminal client for a running Octobud backend.
package tui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/octobud-hq/octobud/backend/internal/github/types"
)

const (
	pageSize        = 30 // One bounded backend PR-status batch per page.
	typePullRequest = "PullRequest"
	stateApproved   = "approved"
)

// DefaultURL is the address of the desktop backend.
const DefaultURL = "http://127.0.0.1:8808"

type savedView struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Slug          string  `json:"slug"`
	Query         string  `json:"query"`
	IsDefault     bool    `json:"isDefault"`
	SystemView    bool    `json:"systemView"`
	UnreadCount   int64   `json:"unreadCount"`
	RepositoryIDs []int64 `json:"repositoryIds"`
}

type reviewer struct {
	Login string `json:"login"`
	State string `json:"reviewStatus"`
}

type notification struct {
	GitHubID      string                `json:"githubId"`
	Title         string                `json:"subjectTitle"`
	Type          string                `json:"subjectType"`
	Number        int64                 `json:"subjectNumber"`
	State         string                `json:"subjectState"`
	Merged        bool                  `json:"subjectMerged"`
	Draft         bool                  `json:"subjectDraft"`
	Author        string                `json:"authorLogin"`
	Reason        string                `json:"reason"`
	Read          bool                  `json:"isRead"`
	Starred       bool                  `json:"starred"`
	Archived      bool                  `json:"archived"`
	Muted         bool                  `json:"muted"`
	ChecksState   string                `json:"checksState"`
	Checks        *types.CheckSummary   `json:"checks,omitempty"`
	Comments      *types.CommentSummary `json:"comments,omitempty"`
	Reviewers     []reviewer            `json:"reviewers"`
	TeamReviewers []struct {
		Slug string `json:"slug"`
	} `json:"teamReviewers"`
	SnoozedUntil time.Time `json:"snoozedUntil"`
	Updated      time.Time `json:"effectiveSortDate"`
	Repository   struct {
		FullName string `json:"fullName"`
	} `json:"repository"`
	Tags []struct {
		Name string `json:"name"`
	} `json:"tags"`
	Subject struct {
		Body    string `json:"body"`
		HTMLURL string `json:"html_url"`
	} `json:"subjectRaw"`
}

type notificationPage struct {
	Items    []notification `json:"notifications"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
}

func (p notificationPage) lastPage() int {
	if p.PageSize < 1 || p.Total < 1 {
		return 1
	}
	return 1 + (p.Total-1)/p.PageSize
}

type client struct {
	base *url.URL
	http *http.Client
	// stream has no overall timeout: the change stream stays open indefinitely.
	stream *http.Client
}

func newClient(raw string) (*client, error) {
	base, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid backend URL: %w", err)
	}
	host := base.Hostname()
	ip, ipErr := netip.ParseAddr(host)
	loopback := strings.EqualFold(host, "localhost") || (ipErr == nil && ip.IsLoopback())
	if (base.Scheme != "http" && base.Scheme != "https") || !loopback ||
		base.User != nil || base.ForceQuery || base.RawQuery != "" || base.Fragment != "" ||
		(base.Path != "" && base.Path != "/") {
		return nil, errors.New("backend URL must be a loopback HTTP(S) origin, e.g. " + DefaultURL)
	}
	noRedirect := func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &client{
		base: base,
		http: &http.Client{
			Timeout:       8 * time.Second,
			Transport:     &http.Transport{}, // No environment proxy for the local API.
			CheckRedirect: noRedirect,
		},
		stream: &http.Client{Transport: &http.Transport{}, CheckRedirect: noRedirect},
	}, nil
}

func (c *client) request(
	ctx context.Context,
	method, path string,
	query url.Values,
	dst any,
) error {
	return c.requestBody(ctx, method, path, query, http.NoBody, dst)
}

func (c *client) requestBody(
	ctx context.Context,
	method, path string,
	query url.Values,
	body io.Reader,
	dst any,
) error {
	target := c.base.JoinPath("api", path)
	target.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != http.NoBody {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("can't reach Octobud at %s: %w", c.base.Host, err)
	}
	defer func() {
		//nolint:errcheck // Read-only response body; there is nothing to commit.
		_ = resp.Body.Close()
	}()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return responseError(resp, target.Path)
	}
	if dst == nil {
		_, err = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<20))
		return err
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(dst); err != nil {
		return fmt.Errorf("invalid Octobud response: %w", err)
	}
	return nil
}

func responseError(resp *http.Response, path string) error {
	var payload struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&payload); err == nil {
		if payload.Code == "not_connected" {
			return errors.New("connect GitHub in the Octobud desktop app, then refresh")
		}
		if payload.Error != "" {
			return fmt.Errorf("%s (HTTP %d)", payload.Error, resp.StatusCode)
		}
	}
	if resp.StatusCode == http.StatusNotFound {
		// A JSON error means the handler ran (e.g. notification not found);
		// a plain 404 means this backend doesn't have the route at all.
		return fmt.Errorf("%w: backend returned HTTP 404 for %s", errMissingRoute, path)
	}
	return fmt.Errorf("backend returned HTTP %d for %s", resp.StatusCode, path)
}

// errMissingRoute marks requests to routes the running backend doesn't have,
// typically because it's older than this TUI.
var errMissingRoute = errors.New("missing route")

// saveView creates a view, or overwrites the custom view with id. The repository
// selection is always sent (even empty) so the saved view matches what's shown.
func (c *client) saveView(
	ctx context.Context,
	id, name, query string,
	repos []int64,
) (savedView, error) {
	if repos == nil {
		repos = []int64{}
	}
	payload, err := json.Marshal(struct {
		Name          string  `json:"name"`
		Query         string  `json:"query"`
		RepositoryIDs []int64 `json:"repositoryIds"`
	}{Name: name, Query: query, RepositoryIDs: repos})
	if err != nil {
		return savedView{}, err
	}
	method, path := http.MethodPost, "views"
	if id != "" {
		method, path = http.MethodPut, "views/"+url.PathEscape(id)
	}
	var result struct {
		View savedView `json:"view"`
	}
	err = c.requestBody(ctx, method, path, nil, bytes.NewReader(payload), &result)
	if err == nil && result.View.Slug == "" {
		err = errors.New("backend did not confirm the saved view")
	}
	return result.View, err
}

func (c *client) views(ctx context.Context) ([]savedView, error) {
	var result struct {
		Views []savedView `json:"views"`
	}
	err := c.request(ctx, http.MethodGet, "views", nil, &result)
	return result.Views, err
}

func (c *client) list(
	ctx context.Context,
	query string,
	repos []int64,
	page int,
) (notificationPage, error) {
	params := url.Values{
		"query": {query}, "page": {strconv.Itoa(page)}, "pageSize": {strconv.Itoa(pageSize)},
	}
	if len(repos) > 0 {
		ids := make([]string, len(repos))
		for i, id := range repos {
			ids[i] = strconv.FormatInt(id, 10)
		}
		params.Set("repos", strings.Join(ids, ","))
	}
	var result notificationPage
	err := c.request(ctx, http.MethodGet, "notifications", params, &result)
	return result, err
}

// enrichStatuses is optional: older backends and denied GitHub queries must not
// prevent inbox navigation. Unavailable check data remains explicitly unknown.
func (c *client) enrichStatuses(ctx context.Context, items []notification) {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		if item.Type == typePullRequest {
			ids = append(ids, item.GitHubID)
		}
	}
	if len(ids) == 0 {
		return
	}
	payload, err := json.Marshal(struct {
		IDs []string `json:"githubIds"`
	}{IDs: ids})
	if err != nil {
		return
	}
	var result struct {
		Statuses map[string]struct {
			State       string                `json:"state"`
			Merged      bool                  `json:"merged"`
			Draft       bool                  `json:"draft"`
			ChecksState string                `json:"checksState"`
			Checks      *types.CheckSummary   `json:"checks"`
			Comments    *types.CommentSummary `json:"comments"`
		} `json:"statuses"`
	}
	if err = c.requestBody(ctx, http.MethodPost, "notifications/pull-request-lifecycle",
		nil, bytes.NewReader(payload), &result); err != nil {
		return
	}
	for i := range items {
		if status, ok := result.Statuses[items[i].GitHubID]; ok {
			items[i].State, items[i].Merged, items[i].Draft = status.State, status.Merged, status.Draft
			items[i].ChecksState = status.ChecksState
			items[i].Checks = status.Checks
			items[i].Comments = status.Comments
		}
	}
}

func (c *client) detail(ctx context.Context, id string) (notification, error) {
	var result struct {
		Notification notification `json:"notification"`
	}
	err := c.request(ctx, http.MethodGet, "notifications/"+url.PathEscape(id), nil, &result)
	return result.Notification, err
}

func (c *client) act(ctx context.Context, id, action string) error {
	return c.request(ctx, http.MethodPost, "notifications/"+url.PathEscape(id)+"/"+action, nil, nil)
}

func (c *client) snooze(ctx context.Context, id string, until time.Time) error {
	payload, err := json.Marshal(struct {
		SnoozedUntil string `json:"snoozedUntil"`
	}{SnoozedUntil: until.UTC().Format(time.RFC3339)})
	if err != nil {
		return err
	}
	return c.requestBody(
		ctx,
		http.MethodPost,
		"notifications/"+url.PathEscape(id)+"/snooze",
		nil,
		bytes.NewReader(payload),
		nil,
	)
}

func (c *client) pullRequestAction(ctx context.Context, id, action string) (string, error) {
	var response struct {
		Result string `json:"result"`
	}
	err := c.request(
		ctx,
		http.MethodPost,
		"notifications/"+url.PathEscape(id)+"/pull-request/"+action,
		nil,
		&response,
	)
	label := map[string]string{
		stateApproved:        "Approved pull request",
		"merged":             "Merged pull request",
		"auto_merge_enabled": "Enabled auto-merge",
		"queued":             "Added to merge queue",
		"already_queued":     "Already in merge queue",
		"merge_requested":    "Merge requested",
		"ready_for_review":   "Marked ready for review",
		"converted_to_draft": "Converted to draft",
	}[response.Result]
	if errors.Is(err, errMissingRoute) {
		return "", fmt.Errorf(
			"the running Octobud backend doesn't support :%s yet; restart Octobud to update it",
			action,
		)
	}
	if err == nil && label == "" {
		return "", errors.New("backend did not confirm the pull request action outcome")
	}
	return label, err
}

func (n notification) webURL() string {
	if u, err := url.Parse(n.Subject.HTMLURL); err == nil && u.Scheme == "https" &&
		strings.EqualFold(u.Host, "github.com") && u.User == nil {
		return u.String()
	}
	owner, repo, ok := strings.Cut(n.Repository.FullName, "/")
	if !ok || owner == "" || repo == "" || n.Number <= 0 ||
		strings.Contains(
			repo,
			"/",
		) || owner == "." || owner == ".." || repo == "." || repo == ".." {
		return ""
	}
	var segment string
	switch n.Type {
	case typePullRequest:
		segment = "pull"
	case "Issue":
		segment = "issues"
	case "Discussion":
		segment = "discussions"
	default:
		return ""
	}
	return fmt.Sprintf(
		"https://github.com/%s/%s/%s/%d",
		url.PathEscape(owner),
		url.PathEscape(repo),
		segment,
		n.Number,
	)
}
