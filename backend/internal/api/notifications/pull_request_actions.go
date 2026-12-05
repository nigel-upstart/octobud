// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.

package notifications

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/api/helpers"
	"github.com/octobud-hq/octobud/backend/internal/core/pullrequest"
	"github.com/octobud-hq/octobud/backend/internal/models"
)

type PullRequestActionResponse struct {
	Result string `json:"result"`
}

// pullRequestAction calls one of the action service's methods.
type pullRequestAction func(
	actions pullrequest.ActionRunner,
	ctx context.Context,
	userID, githubID string,
) (string, error)

func (h *Handler) handleApprovePullRequest(w http.ResponseWriter, r *http.Request) {
	h.handlePullRequestAction(w, r, pullrequest.ActionRunner.Approve)
}

func (h *Handler) handleMergePullRequest(w http.ResponseWriter, r *http.Request) {
	h.handlePullRequestAction(w, r, pullrequest.ActionRunner.Merge)
}

func (h *Handler) handleReadyPullRequest(w http.ResponseWriter, r *http.Request) {
	h.handleDraftChange(w, r, false)
}

func (h *Handler) handleDraftPullRequest(w http.ResponseWriter, r *http.Request) {
	h.handleDraftChange(w, r, true)
}

func (h *Handler) handleDraftChange(w http.ResponseWriter, r *http.Request, draft bool) {
	h.handlePullRequestAction(
		w,
		r,
		func(actions pullrequest.ActionRunner, ctx context.Context, userID, githubID string) (string, error) {
			return actions.SetDraft(ctx, userID, githubID, draft)
		},
	)
}

func (h *Handler) handlePullRequestAction(
	w http.ResponseWriter,
	r *http.Request,
	action pullRequestAction,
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
		helpers.WriteError(w, http.StatusServiceUnavailable, pullrequest.ErrActionsUnavailable.Error())
		return
	}
	result, err := action(h.prActions, ctx, userID, githubID)
	if err != nil {
		h.writePullRequestActionError(w, githubID, err)
		return
	}
	helpers.WriteJSON(w, http.StatusOK, PullRequestActionResponse{Result: result})
}

func (h *Handler) writePullRequestActionError(w http.ResponseWriter, githubID string, err error) {
	switch {
	case errors.Is(err, pullrequest.ErrActionsUnavailable):
		helpers.WriteError(w, http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, models.ErrNotFound):
		helpers.WriteError(w, http.StatusNotFound, "notification not found")
	case errors.Is(err, pullrequest.ErrNotPullRequest):
		helpers.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrAutoMergeUnavailable),
		errors.Is(err, models.ErrMergeQueueUnavailable),
		errors.Is(err, models.ErrDraftStateUnchanged):
		h.logger.Warn("GitHub pull request action failed",
			zap.String("github_id", githubID), zap.Error(err))
		// Preserve the reason; failure does not necessarily mean the PR is unready.
		message := err.Error()
		if errors.Is(err, models.ErrDraftStateUnchanged) {
			message = strings.TrimPrefix(message, models.ErrDraftStateUnchanged.Error()+": ")
		}
		helpers.WriteError(w, http.StatusConflict, message)
	case errors.Is(err, pullrequest.ErrGitHubActionFailed):
		h.logger.Warn("GitHub pull request action failed",
			zap.String("github_id", githubID), zap.Error(err))
		helpers.WriteError(w, http.StatusBadGateway, pullrequest.ErrGitHubActionFailed.Error())
	default:
		h.logger.Error("failed to load notification for pull request action",
			zap.String("github_id", githubID), zap.Error(err))
		helpers.WriteError(w, http.StatusInternalServerError, "failed to load notification")
	}
}
