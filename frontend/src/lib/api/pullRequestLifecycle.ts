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
import type { components } from "./generated/openapi";

type Schemas = components["schemas"];

export type CheckSummary = Schemas["TypesCheckSummary"];
export type CommentSummary = Schemas["TypesCommentSummary"];
export type PullRequestLifecycle = Schemas["TypesPullRequestLifecycle"];

type LifecycleRequest = Schemas["NotificationsPullRequestLifecycleRequest"];
// `statuses` is nullable in the spec (a Go map), but the handler always sets it.
type LifecycleResponse = Schemas["NotificationsPullRequestLifecycleResponse"] & {
	statuses: Record<string, PullRequestLifecycle>;
};

export async function refreshPullRequestLifecycles(
	githubIds: string[],
	signal: AbortSignal
): Promise<LifecycleResponse> {
	const response = await fetchWithAuth("/api/notifications/pull-request-lifecycle", {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify({ githubIds } satisfies LifecycleRequest),
		signal,
	});
	if (!response.ok)
		throw await apiErrorFromResponse(response, "Failed to refresh pull request statuses");
	return response.json();
}
