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

interface SubjectStatus {
	state?: string;
	merged?: boolean;
	draft?: boolean;
}

export function getSubjectStatus(
	raw: unknown,
	state?: string,
	merged?: boolean,
	draft?: boolean
): SubjectStatus {
	const data = raw && typeof raw === "object" ? (raw as Record<string, unknown>) : {};
	// List rows receive only the extracted fields; detail responses can also include raw data.
	return {
		state: state ?? (typeof data.state === "string" ? data.state : undefined),
		merged: merged ?? (typeof data.merged === "boolean" ? data.merged : undefined),
		draft: draft ?? (typeof data.draft === "boolean" ? data.draft : undefined),
	};
}

export interface PullRequestStatus {
	label: string;
	iconName: string;
	colorClass: string;
	chipBackground: string;
}

const prStatuses = {
	merged: {
		label: "Merged",
		iconName: "git-merge",
		colorClass: "text-purple-700 dark:text-purple-300",
		chipBackground: "bg-purple-700",
	},
	closed: {
		label: "Closed",
		iconName: "git-pull-request-closed",
		colorClass: "text-red-700 dark:text-red-300",
		chipBackground: "bg-red-700",
	},
	draft: {
		label: "Draft",
		iconName: "git-pull-request-draft",
		colorClass: "text-gray-600 dark:text-gray-300",
		chipBackground: "bg-gray-700",
	},
	open: {
		label: "Open",
		iconName: "git-pull-request",
		colorClass: "text-blue-700 dark:text-blue-300",
		chipBackground: "bg-blue-700",
	},
	unknown: {
		label: "Status unknown",
		iconName: "git-pull-request",
		colorClass: "text-gray-600 dark:text-gray-300",
		chipBackground: "bg-gray-700",
	},
} satisfies Record<string, PullRequestStatus>;

export function getPullRequestStatus({ state, merged, draft }: SubjectStatus): PullRequestStatus {
	const normalizedState = state?.trim().toLowerCase();
	if (merged === true || normalizedState === "merged") return prStatuses.merged;
	// GitHub's REST API also reports merged PRs as closed, so require a known merge flag.
	if (normalizedState === "closed")
		return merged === false ? prStatuses.closed : prStatuses.unknown;
	if (draft === true || normalizedState === "draft") return prStatuses.draft;
	if (normalizedState === "open") return prStatuses.open;
	return prStatuses.unknown;
}
