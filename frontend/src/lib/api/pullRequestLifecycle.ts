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

import { apiErrorFromResponse, fetchWithAuth } from "./fetch";

export interface CheckSummary {
	passed: number;
	running: number;
	failed: number;
	waiting: number;
	total: number;
	partial?: boolean;
}

export interface CommentSummary {
	total: number;
	unresolved: number;
	partial?: boolean;
}

export interface PullRequestLifecycle {
	state: string;
	merged: boolean;
	draft: boolean;
	checksState?: string;
	checks?: CheckSummary;
	comments?: CommentSummary;
}

interface LifecycleResponse {
	statuses: Record<string, PullRequestLifecycle>;
	retryAfterMs?: number;
}

export async function refreshPullRequestLifecycles(
	githubIds: string[],
	signal: AbortSignal
): Promise<LifecycleResponse> {
	const response = await fetchWithAuth("/api/notifications/pull-request-lifecycle", {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify({ githubIds }),
		signal,
	});
	if (!response.ok)
		throw await apiErrorFromResponse(response, "Failed to refresh pull request statuses");
	return response.json();
}
