package github

import "github.com/octobud-hq/octobud/backend/internal/github/types"

// GitHub's rollup mixes CheckRun and legacy StatusContext nodes. Bound the
// connection, and explicitly mark partial results instead of inventing counts.
type checkRollup struct {
	State    string `json:"state"`
	Contexts *struct {
		TotalCount int `json:"totalCount"`
		PageInfo   struct {
			HasNextPage bool `json:"hasNextPage"`
		} `json:"pageInfo"`
		Nodes []*struct {
			Type       string `json:"__typename"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			State      string `json:"state"`
		} `json:"nodes"`
	} `json:"contexts"`
}

type reviewThreads struct {
	TotalCount int `json:"totalCount"`
	PageInfo   struct {
		HasNextPage bool `json:"hasNextPage"`
	} `json:"pageInfo"`
	Nodes []*struct {
		Resolved bool `json:"isResolved"`
	} `json:"nodes"`
}

func (r *reviewThreads) summary(commentCount int) *types.CommentSummary {
	if r == nil {
		return nil
	}
	s := &types.CommentSummary{Total: commentCount, Partial: r.PageInfo.HasNextPage}
	for _, thread := range r.Nodes {
		if thread == nil {
			s.Partial = true
			continue
		}
		if !thread.Resolved {
			s.Unresolved++
		}
	}
	s.Partial = s.Partial || len(r.Nodes) != r.TotalCount
	return s
}

func (r *checkRollup) summary() *types.CheckSummary {
	if r == nil || r.Contexts == nil {
		return nil
	}
	s := &types.CheckSummary{Partial: r.Contexts.PageInfo.HasNextPage}
	for _, n := range r.Contexts.Nodes {
		if n == nil {
			s.Partial = true
			continue
		}
		switch n.Type {
		case "StatusContext":
			switch n.State {
			case "SUCCESS":
				s.Passed++
			case "FAILURE", "ERROR":
				s.Failed++
			case "PENDING", "EXPECTED":
				s.Waiting++
			default:
				s.Partial = true
			}
		case "CheckRun":
			switch n.Status {
			case "IN_PROGRESS":
				s.Running++
			case "QUEUED", "WAITING", "PENDING", "REQUESTED":
				s.Waiting++
			case "COMPLETED":
				switch n.Conclusion {
				case "SUCCESS", "NEUTRAL", "SKIPPED":
					s.Passed++
				//nolint:misspell // GitHub's GraphQL enum uses the double-L spelling.
				case "FAILURE", "TIMED_OUT", "CANCELLED", "ACTION_REQUIRED", "STARTUP_FAILURE":
					s.Failed++
				default:
					s.Partial = true
				}
			default:
				s.Partial = true
			}
		default:
			s.Partial = true
		}
	}
	s.Total = s.Passed + s.Running + s.Failed + s.Waiting
	s.Partial = s.Partial || s.Total != r.Contexts.TotalCount
	return s
}
