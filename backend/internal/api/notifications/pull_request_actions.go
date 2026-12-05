// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.

package notifications

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/github"
	"github.com/octobud-hq/octobud/backend/internal/github/types"
)

// pullRequestActions is intentionally separate from githubinterfaces.Client so
// existing read-only clients remain valid. The desktop client implements it.
type pullRequestActions interface {
	ApprovePullRequest(context.Context, string, string, int) error
	MergeOrEnableAutoMerge(
		context.Context,
		string,
		string,
		int,
	) (github.PullRequestMergeResult, error)
	SetPullRequestDraft(ctx context.Context, owner, repo string, number int, draft bool) error
}

type PullRequestActionResponse struct {
	Result string `json:"result"`
}

func (h *Handler) handleApprovePullRequest(w http.ResponseWriter, r *http.Request) {
	h.handlePullRequestAction(
		w,
		r,
		func(ctx context.Context, actions pullRequestActions, ref types.PullRequestRef) (string, error) {
			return "approved", actions.ApprovePullRequest(ctx, ref.Owner, ref.Repo, ref.Number)
		},
	)
}

func (h *Handler) handleMergePullRequest(w http.ResponseWriter, r *http.Request) {
	h.handlePullRequestAction(
		w,
		r,
		func(ctx context.Context, actions pullRequestActions, ref types.PullRequestRef) (string, error) {
			result, err := actions.MergeOrEnableAutoMerge(ctx, ref.Owner, ref.Repo, ref.Number)
			return result.Result(), err
		},
	)
}

func (h *Handler) handleReadyPullRequest(w http.ResponseWriter, r *http.Request) {
	h.handleDraftChange(w, r, false)
}

func (h *Handler) handleDraftPullRequest(w http.ResponseWriter, r *http.Request) {
	h.handleDraftChange(w, r, true)
}

func (h *Handler) handleDraftChange(w http.ResponseWriter, r *http.Request, draft bool) {
	result := draftResultReady
	if draft {
		result = draftResultDraft
	}
	h.handlePullRequestAction(
		w,
		r,
		func(ctx context.Context, actions pullRequestActions, ref types.PullRequestRef) (string, error) {
			return result, actions.SetPullRequestDraft(ctx, ref.Owner, ref.Repo, ref.Number, draft)
		},
	)
}

func (h *Handler) handlePullRequestAction(
	w http.ResponseWriter,
	r *http.Request,
	action func(context.Context, pullRequestActions, types.PullRequestRef) (string, error),
) {
	ctx := r.Context()
	userID, ok := helpers.RequireUserID(ctx, w, h.authSvc)
	if !ok {
		return
	}
	githubID, err := url.PathUnescape(chi.URLParam(r, "githubID"))
	if err != nil || githubID == "" {
		helpers.WriteError(w, http.StatusBadRequest, "invalid githubID")
		return
	}
	if h.prActions == nil {
		helpers.WriteError(
			w,
			http.StatusServiceUnavailable,
			"GitHub pull request actions unavailable",
		)
		return
	}
	notification, err := h.notifications.GetByGithubID(ctx, userID, githubID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			helpers.WriteError(w, http.StatusNotFound, "notification not found")
			return
		}
		h.logger.Error(
			"failed to load notification for pull request action",
			zap.String("github_id", githubID),
			zap.Error(err),
		)
		helpers.WriteError(w, http.StatusInternalServerError, "failed to load notification")
		return
	}
	ref, valid := pullRequestRef(&notification)
	if !valid {
		helpers.WriteError(w, http.StatusBadRequest, "notification is not a pull request")
		return
	}
	result, err := action(ctx, h.prActions, ref)
	if err != nil {
		h.logger.Warn(
			"GitHub pull request action failed",
			zap.String("github_id", githubID),
			zap.Error(err),
		)
		if errors.Is(err, github.ErrAutoMergeUnavailable) ||
			errors.Is(err, github.ErrMergeQueueUnavailable) ||
			errors.Is(err, github.ErrDraftStateUnchanged) {
			// Preserve the reason; failure does not necessarily mean the PR is unready.
			message := err.Error()
			if errors.Is(err, github.ErrDraftStateUnchanged) {
				message = strings.TrimPrefix(message, github.ErrDraftStateUnchanged.Error()+": ")
			}
			helpers.WriteError(w, http.StatusConflict, message)
			return
		}
		helpers.WriteError(
			w,
			http.StatusBadGateway,
			"GitHub could not complete the pull request action",
		)
		return
	}
	h.recordConfirmedChange(ctx, &notification, result)
	helpers.WriteJSON(w, http.StatusOK, PullRequestActionResponse{Result: result})
}

const (
	mergeResultMerged = "merged"
	draftResultReady  = "ready_for_review"
	draftResultDraft  = "converted_to_draft"
)

// recordConfirmedChange saves outcomes GitHub confirmed synchronously, so
// filters such as merged:false or draft:false apply on the next refresh instead
// of after the next sync. Queued and auto-merge outcomes finish later and
// arrive via sync.
func (h *Handler) recordConfirmedChange(ctx context.Context, n *db.Notification, result string) {
	if h.store == nil {
		return
	}
	var state string
	merged, draft := n.SubjectMerged.Bool, n.SubjectDraft.Bool
	switch result {
	case mergeResultMerged:
		state, merged = "closed", true
	case draftResultReady:
		state, draft = "open", false
	case draftResultDraft:
		state, draft = "open", true
	default:
		return
	}
	if _, err := h.store.UpdatePullRequestLifecycle(ctx, n, state, merged, draft); err != nil {
		h.logger.Warn(
			"failed to record pull request change",
			zap.String("github_id", n.GithubID),
			zap.String("result", result),
			zap.Error(err),
		)
	}
}
