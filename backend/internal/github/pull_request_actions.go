// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.

package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ErrAutoMergeUnavailable indicates that a PR could not be merged immediately
// and GitHub cannot enable auto-merge for it.
var ErrAutoMergeUnavailable = errors.New("github: auto-merge unavailable")

// ErrMergeQueueUnavailable reports a queue rejection without bypassing its policy.
var ErrMergeQueueUnavailable = errors.New("github: merge queue unavailable")

// PullRequestMergeResult describes the change made by MergeOrEnableAutoMerge.
type PullRequestMergeResult struct {
	Merged           bool
	AutoMergeEnabled bool
	Queued           bool
	AlreadyQueued    bool
}

// Result is the API/TUI outcome, not a promise that an asynchronous merge finished.
func (r PullRequestMergeResult) Result() string {
	switch {
	case r.AlreadyQueued:
		return "already_queued"
	case r.Queued:
		return "queued"
	case r.Merged:
		return "merged"
	case r.AutoMergeEnabled:
		return "auto_merge_enabled"
	default:
		return "merge_requested"
	}
}

// ApprovePullRequest submits an approving review for a pull request.
func (c *clientImpl) ApprovePullRequest(ctx context.Context, owner, repo string, number int) error {
	payload, err := json.Marshal(struct {
		Event string `json:"event"`
	}{Event: "APPROVE"})
	if err != nil {
		return fmt.Errorf("github: marshal approval: %w", err)
	}
	return c.restPullRequestAction(
		ctx,
		http.MethodPost,
		owner,
		repo,
		number,
		"/reviews",
		payload,
		http.StatusOK,
		http.StatusCreated,
	)
}

// MergeOrEnableAutoMerge respects target-branch merge queues first. Otherwise it
// merges a ready PR or enables auto-merge when GitHub allows it.
func (c *clientImpl) MergeOrEnableAutoMerge(
	ctx context.Context,
	owner, repo string,
	number int,
) (PullRequestMergeResult, error) {
	metadata, err := c.pullRequestMergeMetadata(ctx, owner, repo, number)
	if err != nil {
		return PullRequestMergeResult{}, err
	}
	if *metadata.InQueue {
		return PullRequestMergeResult{AlreadyQueued: true}, nil
	}
	if *metadata.QueueEnabled {
		return c.queuePullRequest(ctx, metadata)
	}
	method, err := c.pullRequestMergeMethod(ctx, owner, repo)
	if err != nil {
		return PullRequestMergeResult{}, err
	}
	payload, err := json.Marshal(struct {
		Method string `json:"merge_method"`
		SHA    string `json:"sha"`
	}{Method: method, SHA: metadata.HeadOID})
	if err != nil {
		return PullRequestMergeResult{}, err
	}
	err = c.restPullRequestAction(
		ctx,
		http.MethodPut,
		owner,
		repo,
		number,
		"/merge",
		payload,
		http.StatusOK,
	)
	if err == nil {
		return PullRequestMergeResult{Merged: true}, nil
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusMethodNotAllowed {
		return PullRequestMergeResult{}, err
	}
	if err := c.enablePullRequestAutoMerge(ctx, owner, repo, number, method); err != nil {
		return PullRequestMergeResult{}, err
	}
	return PullRequestMergeResult{AutoMergeEnabled: true}, nil
}

const (
	mergeOwnerVariable  = "owner"
	mergeRepoVariable   = "repo"
	mergeNumberVariable = "number"
)

type pullRequestMergeMetadata struct {
	ID           string `json:"id"`
	State        string `json:"state"`
	HeadOID      string `json:"headRefOid"`
	QueueEnabled *bool  `json:"isMergeQueueEnabled"`
	InQueue      *bool  `json:"isInMergeQueue"`
	MergeStatus  string `json:"mergeStateStatus"`
}

func (c *clientImpl) pullRequestMergeMetadata(
	ctx context.Context, owner, repo string, number int,
) (*pullRequestMergeMetadata, error) {
	query := `query PullRequestMergeMetadata($owner: String!, $repo: String!, $number: Int!) {
		repository(owner: $owner, name: $repo) {
			pullRequest(number: $number) {
				id state headRefOid isMergeQueueEnabled isInMergeQueue mergeStateStatus
			}
		}
	}`
	var lookup struct {
		Repository struct {
			PullRequest *pullRequestMergeMetadata `json:"pullRequest"`
		} `json:"repository"`
	}
	if err := c.graphQL(ctx, query, map[string]interface{}{
		mergeOwnerVariable: owner, mergeRepoVariable: repo, mergeNumberVariable: number,
	}, &lookup); err != nil {
		return nil, err
	}
	pr := lookup.Repository.PullRequest
	if pr == nil || pr.ID == "" || pr.HeadOID == "" || pr.QueueEnabled == nil || pr.InQueue == nil {
		return nil, errors.New("github: pull request merge policy unavailable")
	}
	if pr.State != pullRequestOpen {
		return nil, errors.New("github: pull request is not open")
	}
	return pr, nil
}

func (c *clientImpl) queuePullRequest(
	ctx context.Context, pr *pullRequestMergeMetadata,
) (PullRequestMergeResult, error) {
	if pr.MergeStatus != "CLEAN" && pr.MergeStatus != "UNSTABLE" {
		// GitHub's merge-when-ready schedules entry once branch requirements pass.
		// Do not specify a method: the queue owns its merge strategy.
		mutation := `mutation QueueWhenReady($id: ID!) {
			enablePullRequestAutoMerge(input: {pullRequestId: $id}) { pullRequest { id } }
		}`
		var result struct {
			Enable *struct {
				PullRequest *struct {
					ID string `json:"id"`
				} `json:"pullRequest"`
			} `json:"enablePullRequestAutoMerge"`
		}
		if err := c.graphQL(
			ctx,
			mutation,
			map[string]interface{}{"id": pr.ID},
			&result,
		); err != nil {
			return PullRequestMergeResult{}, fmt.Errorf(
				"%w: cannot schedule entry: %v",
				ErrMergeQueueUnavailable,
				err,
			)
		}
		if result.Enable == nil || result.Enable.PullRequest == nil ||
			result.Enable.PullRequest.ID != pr.ID {
			return PullRequestMergeResult{}, fmt.Errorf(
				"%w: scheduling was not confirmed",
				ErrMergeQueueUnavailable,
			)
		}
		return PullRequestMergeResult{AutoMergeEnabled: true}, nil
	}
	mutation := `mutation EnqueuePullRequest($id: ID!, $head: GitObjectID!) {
		enqueuePullRequest(input: {pullRequestId: $id, expectedHeadOid: $head}) {
			mergeQueueEntry { id }
		}
	}`
	var result struct {
		Enqueue *struct {
			Entry *struct {
				ID string `json:"id"`
			} `json:"mergeQueueEntry"`
		} `json:"enqueuePullRequest"`
	}
	if err := c.graphQL(ctx, mutation, map[string]interface{}{
		"id": pr.ID, "head": pr.HeadOID,
	}, &result); err != nil {
		// Never fall back to a direct merge: that could bypass the queue.
		return PullRequestMergeResult{}, fmt.Errorf(
			"%w: cannot enqueue: %v",
			ErrMergeQueueUnavailable,
			err,
		)
	}
	if result.Enqueue == nil || result.Enqueue.Entry == nil || result.Enqueue.Entry.ID == "" {
		return PullRequestMergeResult{}, fmt.Errorf(
			"%w: entry was not confirmed",
			ErrMergeQueueUnavailable,
		)
	}
	return PullRequestMergeResult{Queued: true}, nil
}

// pullRequestMergeMethod preserves GitHub's merge-commit default when allowed,
// otherwise selects an enabled method. Never bypass repository merge policy.
func (c *clientImpl) pullRequestMergeMethod(
	ctx context.Context,
	owner, repo string,
) (string, error) {
	endpoint := fmt.Sprintf(
		"%s/repos/%s/%s",
		c.baseURL,
		url.PathEscape(owner),
		url.PathEscape(repo),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		//nolint:errcheck // Read-only response body.
		_ = resp.Body.Close()
	}()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", newAPIError(resp.StatusCode, resp.Header, body)
	}
	var repository struct {
		Merge  bool `json:"allow_merge_commit"`
		Squash bool `json:"allow_squash_merge"`
		Rebase bool `json:"allow_rebase_merge"`
	}
	if err := json.Unmarshal(body, &repository); err != nil {
		return "", err
	}
	switch {
	case repository.Merge:
		return "merge", nil
	case repository.Squash:
		return "squash", nil
	case repository.Rebase:
		return "rebase", nil
	default:
		return "", errors.New("github: repository has no enabled merge method")
	}
}

func (c *clientImpl) restPullRequestAction(
	ctx context.Context,
	method, owner, repo string,
	number int,
	suffix string,
	payload []byte,
	success ...int,
) error {
	if number < 1 {
		return errors.New("github: invalid pull request number")
	}
	endpoint := fmt.Sprintf(
		"%s/repos/%s/%s/pulls/%d%s",
		c.baseURL,
		url.PathEscape(owner),
		url.PathEscape(repo),
		number,
		suffix,
	)
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("github: create pull request action: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("github: execute pull request action: %w", err)
	}
	defer func() {
		//nolint:errcheck // Read-only response body; there is nothing to commit.
		_ = resp.Body.Close()
	}()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return fmt.Errorf("github: read pull request action response: %w", err)
	}
	for _, status := range success {
		if resp.StatusCode == status {
			return nil
		}
	}
	return newAPIError(resp.StatusCode, resp.Header, body)
}

func (c *clientImpl) enablePullRequestAutoMerge(
	ctx context.Context,
	owner, repo string,
	number int,
	method string,
) error {
	query := `query PullRequestForAutoMerge($owner: String!, $repo: String!, $number: Int!) {
		repository(owner: $owner, name: $repo) { pullRequest(number: $number) { id autoMergeRequest { enabledAt } } }
	}`
	var lookup struct {
		Repository struct {
			PullRequest *struct {
				ID               string    `json:"id"`
				AutoMergeRequest *struct{} `json:"autoMergeRequest"`
			} `json:"pullRequest"`
		} `json:"repository"`
	}
	if err := c.graphQL(ctx, query, map[string]interface{}{
		mergeOwnerVariable: owner, mergeRepoVariable: repo, mergeNumberVariable: number,
	}, &lookup); err != nil {
		return fmt.Errorf("%w: %v", ErrAutoMergeUnavailable, err)
	}
	if lookup.Repository.PullRequest == nil || lookup.Repository.PullRequest.ID == "" {
		return fmt.Errorf("%w: pull request not found", ErrAutoMergeUnavailable)
	}
	if lookup.Repository.PullRequest.AutoMergeRequest != nil {
		return nil
	}

	mutation := `mutation EnablePullRequestAutoMerge($id: ID!, $method: PullRequestMergeMethod!) {
		enablePullRequestAutoMerge(input: {pullRequestId: $id, mergeMethod: $method}) { pullRequest { id } }
	}`
	if err := c.graphQL(
		ctx,
		mutation,
		map[string]interface{}{
			"id":     lookup.Repository.PullRequest.ID,
			"method": strings.ToUpper(method),
		},
		nil,
	); err != nil {
		return fmt.Errorf("%w: %v", ErrAutoMergeUnavailable, err)
	}
	return nil
}

func (c *clientImpl) graphQL(
	ctx context.Context,
	query string,
	variables map[string]interface{},
	dst interface{},
) error {
	payload, err := json.Marshal(GraphQLRequest{Query: query, Variables: variables})
	if err != nil {
		return fmt.Errorf("github: marshal graphql action: %w", err)
	}
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		githubGraphQLBase,
		bytes.NewReader(payload),
	)
	if err != nil {
		return fmt.Errorf("github: create graphql action: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("github: execute graphql action: %w", err)
	}
	defer func() {
		//nolint:errcheck // Read-only response body; there is nothing to commit.
		_ = resp.Body.Close()
	}()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return fmt.Errorf("github: read graphql action response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return newAPIError(resp.StatusCode, resp.Header, body)
	}
	var response GraphQLResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("github: unmarshal graphql action response: %w", err)
	}
	if len(response.Errors) != 0 {
		return fmt.Errorf("github: graphql action failed: %s", response.Errors[0].Message)
	}
	if dst != nil {
		if err := json.Unmarshal(response.Data, dst); err != nil {
			return fmt.Errorf("github: unmarshal graphql action data: %w", err)
		}
	}
	return nil
}

// ErrDraftStateUnchanged reports a :ready or :draft request that doesn't apply
// to the pull request's current state (already ready, already a draft, or not
// open). Nothing is changed on GitHub.
var ErrDraftStateUnchanged = errors.New("github: pull request draft state unchanged")

// SetPullRequestDraft marks a draft pull request ready for review (draft false)
// or converts a ready one back to a draft (draft true). It checks the current
// state first so it never sends a mutation that doesn't apply.
func (c *clientImpl) SetPullRequestDraft(
	ctx context.Context,
	owner, repo string,
	number int,
	draft bool,
) error {
	query := `query PullRequestDraftState($owner: String!, $repo: String!, $number: Int!) {
		repository(owner: $owner, name: $repo) { pullRequest(number: $number) { id state isDraft } }
	}`
	var lookup struct {
		Repository struct {
			PullRequest *struct {
				ID      string `json:"id"`
				State   string `json:"state"`
				IsDraft *bool  `json:"isDraft"`
			} `json:"pullRequest"`
		} `json:"repository"`
	}
	if err := c.graphQL(ctx, query, map[string]interface{}{
		mergeOwnerVariable: owner, mergeRepoVariable: repo, mergeNumberVariable: number,
	}, &lookup); err != nil {
		return err
	}
	pr := lookup.Repository.PullRequest
	if pr == nil || pr.ID == "" || pr.IsDraft == nil {
		return errors.New("github: pull request draft state unavailable")
	}
	switch {
	case pr.State != pullRequestOpen:
		return fmt.Errorf("%w: pull request is not open", ErrDraftStateUnchanged)
	case draft && *pr.IsDraft:
		return fmt.Errorf("%w: pull request is already a draft", ErrDraftStateUnchanged)
	case !draft && !*pr.IsDraft:
		return fmt.Errorf("%w: pull request is already ready for review", ErrDraftStateUnchanged)
	}

	mutation := `mutation MarkReadyForReview($id: ID!) {
		markPullRequestReadyForReview(input: {pullRequestId: $id}) { pullRequest { isDraft } }
	}`
	field := "markPullRequestReadyForReview"
	if draft {
		mutation = `mutation ConvertToDraft($id: ID!) {
			convertPullRequestToDraft(input: {pullRequestId: $id}) { pullRequest { isDraft } }
		}`
		field = "convertPullRequestToDraft"
	}
	var result map[string]*struct {
		PullRequest *struct {
			IsDraft bool `json:"isDraft"`
		} `json:"pullRequest"`
	}
	if err := c.graphQL(ctx, mutation, map[string]interface{}{"id": pr.ID}, &result); err != nil {
		return err
	}
	if changed := result[field]; changed == nil || changed.PullRequest == nil ||
		changed.PullRequest.IsDraft != draft {
		return errors.New("github: draft state change was not confirmed")
	}
	return nil
}
