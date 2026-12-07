// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/octobud-hq/octobud/backend/internal/github/types"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

// pullRequestOpen is GitHub GraphQL's PullRequestState for open pull requests.
const pullRequestOpen = "OPEN"

func (c *clientImpl) FetchPullRequestLifecycles(
	ctx context.Context,
	refs []types.PullRequestRef,
) (map[types.PullRequestRef]types.PullRequestLifecycle, error) {
	if len(refs) == 0 || len(refs) > models.MaxPullRequestLifecycleBatch {
		return nil, errors.New("github: invalid pull request lifecycle batch size")
	}

	// Group requests by repository. Dynamic aliases are indices, never repo names.
	variables := make(map[string]interface{}, len(refs)*3)
	var declarations []string
	var fields strings.Builder
	repos := make(map[[2]string][]int)
	for i, ref := range refs {
		key := [2]string{ref.Owner, ref.Repo}
		repos[key] = append(repos[key], i)
	}
	for _, indices := range repos {
		repoIndex := indices[0]
		ref := refs[repoIndex]
		owner, repo := fmt.Sprintf("owner%d", repoIndex), fmt.Sprintf("repo%d", repoIndex)
		variables[owner], variables[repo] = ref.Owner, ref.Repo
		declarations = append(declarations, "$"+owner+": String!", "$"+repo+": String!")
		fmt.Fprintf(&fields, " r%d: repository(owner:$%s,name:$%s) {", repoIndex, owner, repo)
		for _, i := range indices {
			number := fmt.Sprintf("number%d", i)
			variables[number] = refs[i].Number
			declarations = append(declarations, "$"+number+": Int!")
			fmt.Fprintf(&fields, ` p%d: pullRequest(number:$%s) {
				state isDraft mergeable
				commits(last:1) {
					nodes {
						commit {
							statusCheckRollup {
								state
								contexts(first:100) {
									totalCount pageInfo { hasNextPage }
									nodes {
										__typename
										... on CheckRun { status conclusion }
										... on StatusContext { state }
									}
								}
							}
						}
					}
				}
				comments { totalCount }
				reviewThreads(first:100) {
					totalCount pageInfo { hasNextPage } nodes { isResolved }
				}
			}`, i, number)
		}
		fields.WriteString(" }")
	}
	payload, err := json.Marshal(GraphQLRequest{
		Query: "query PullRequestLifecycles(" + strings.Join(
			declarations,
			",",
		) + ") {" + fields.String() + "}",
		Variables: variables,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		githubGraphQLBase,
		bytes.NewReader(payload),
	)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		// Read-only response body.
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != http.StatusOK {
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if readErr != nil {
			return nil, readErr
		}
		return nil, newAPIError(resp.StatusCode, resp.Header, body)
	}

	var response struct {
		Data map[string]map[string]*struct {
			State     string `json:"state"`
			Draft     *bool  `json:"isDraft"`
			Mergeable string `json:"mergeable"`
			Commits   struct {
				Nodes []struct {
					Commit struct {
						StatusCheckRollup *checkRollup `json:"statusCheckRollup"`
					} `json:"commit"`
				} `json:"nodes"`
			} `json:"commits"`
			Comments struct {
				TotalCount int `json:"totalCount"`
			} `json:"comments"`
			ReviewThreads *reviewThreads `json:"reviewThreads"`
		} `json:"data"`
		Errors []struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&response); err != nil {
		return nil, err
	}
	for _, apiErr := range response.Errors {
		if apiErr.Type == "RATE_LIMITED" {
			return nil, newAPIError(http.StatusTooManyRequests, resp.Header, nil)
		}
	}
	if response.Data == nil && len(response.Errors) != 0 {
		return nil, fmt.Errorf(
			"github: pull request lifecycle query failed: %s",
			response.Errors[0].Message,
		)
	}

	// A deleted or inaccessible PR is absent, not closed. Keep successful
	// siblings when GraphQL returns partial results.
	result := make(map[types.PullRequestRef]types.PullRequestLifecycle, len(refs))
	for _, indices := range repos {
		repo := response.Data[fmt.Sprintf("r%d", indices[0])]
		for _, i := range indices {
			pr := repo[fmt.Sprintf("p%d", i)]
			if pr == nil || pr.Draft == nil {
				continue
			}
			switch pr.State {
			case pullRequestOpen, "CLOSED", "MERGED":
				state := strings.ToLower(pr.State)
				if state == "merged" {
					state = "closed" // Match the REST fields used by views and filters.
				}
				status := types.PullRequestLifecycle{
					State:             state,
					Merged:            pr.State == "MERGED",
					Draft:             *pr.Draft,
					HasMergeConflicts: pr.State == pullRequestOpen && pr.Mergeable == "CONFLICTING",
				}
				if len(pr.Commits.Nodes) == 1 {
					if rollup := pr.Commits.Nodes[0].Commit.StatusCheckRollup; rollup != nil {
						status.ChecksState = rollup.State
						status.Checks = rollup.summary()
					}
				}
				status.Comments = pr.ReviewThreads.summary(pr.Comments.TotalCount)
				result[refs[i]] = status
			}
		}
	}
	return result, nil
}
