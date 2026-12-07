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

import octicons from "@primer/octicons";
import { getPullRequestStatus, getSubjectStatus } from "./notificationSubjectStatus";

export interface NotificationChipConfig {
	path: string;
	stateLabel: string;
	bgColorClass: string;
	textColorClass: string;
	iconColorClass: string;
}

// Helper to get the SVG paths from an octicon (returns the full path HTML)
function getIconPath(iconName: string): string {
	const icon = octicons[iconName];
	if (!icon || !icon.heights || !icon.heights["16"]) {
		return ""; // fallback to empty path
	}
	// Return the full path element(s) as they may have multiple paths
	return icon.heights["16"].path;
}

/**
 * Determines the appropriate GitHub-style chip configuration for a notification
 * based on its type and state (for PRs and Issues)
 * Returns null for non-PR/Issue notifications
 */
export function getNotificationChip(
	subjectType: string,
	subjectRaw?: unknown,
	subjectState?: string,
	subjectMerged?: boolean,
	subjectDraft?: boolean
): NotificationChipConfig | null {
	const normalizedType = subjectType.toLowerCase().replace(/[-_\s]/g, "");
	const subject = getSubjectStatus(subjectRaw, subjectState, subjectMerged, subjectDraft);

	if (normalizedType === "pullrequest" || normalizedType === "pr") {
		const status = getPullRequestStatus(subject);
		return {
			path: getIconPath(status.iconName),
			stateLabel: status.label,
			bgColorClass: status.chipBackground,
			textColorClass: "text-white",
			iconColorClass: "text-white",
		};
	}

	// Issue
	if (normalizedType === "issue") {
		// Closed Issue
		if (subject.state === "closed") {
			return {
				path: getIconPath("issue-closed"),
				stateLabel: "Closed",
				bgColorClass: "bg-purple-600 dark:bg-purple-600/90",
				textColorClass: "text-purple-50 dark:text-purple-100",
				iconColorClass: "text-purple-50 dark:text-purple-100",
			};
		}

		// Default: Open Issue
		return {
			path: getIconPath("issue-opened"),
			stateLabel: "Open",
			bgColorClass: "bg-green-600 dark:bg-green-600/90",
			textColorClass: "text-green-50 dark:text-green-100",
			iconColorClass: "text-green-50 dark:text-green-100",
		};
	}

	// Return null for other notification types (they'll use the regular icon display)
	return null;
}
