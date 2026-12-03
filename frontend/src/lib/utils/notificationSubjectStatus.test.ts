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

import { describe, expect, it } from "vitest";
import octicons from "@primer/octicons";
import { getNotificationChip } from "./notificationChips";
import { getNotificationIcon } from "./notificationIcons";

describe("PR status presentation", () => {
	it.each([
		{
			state: "open",
			merged: false,
			draft: false,
			label: "Open",
			color: "blue",
			icon: "git-pull-request",
		},
		{
			state: "open",
			merged: false,
			draft: true,
			label: "Draft",
			color: "gray",
			icon: "git-pull-request-draft",
		},
		{
			state: "closed",
			merged: true,
			draft: true,
			label: "Merged",
			color: "purple",
			icon: "git-merge",
		},
		{
			state: "closed",
			merged: false,
			draft: true,
			label: "Closed",
			color: "red",
			icon: "git-pull-request-closed",
		},
		{ state: "closed", label: "Status unknown", color: "gray", icon: "git-pull-request" },
		{ label: "Status unknown", color: "gray", icon: "git-pull-request" },
	])(
		"shows $label from list metadata (state=$state, merged=$merged, draft=$draft)",
		({ state, merged, draft, label, color, icon }) => {
			const row = getNotificationIcon("pull_request", undefined, false, state, merged, draft);
			const detail = getNotificationChip("PullRequest", undefined, state, merged, draft);

			expect(row.pullRequestStatus?.label).toBe(label);
			expect(row.colorClass).toContain(`text-${color}-`);
			expect(row.path).toBe(octicons[icon].heights["16"].path);
			expect(detail?.stateLabel).toBe(label);
			expect(detail?.bgColorClass).toContain(`bg-${color}-`);
			expect(detail?.path).toBe(row.path);
		}
	);

	it("uses raw PR metadata as a fallback but prefers explicit false flags", () => {
		const raw = { state: "open", draft: true };
		expect(getNotificationIcon("PR", raw).pullRequestStatus?.label).toBe("Draft");
		expect(getNotificationChip("PR", raw)?.stateLabel).toBe("Draft");
		expect(
			getNotificationIcon("PR", raw, false, undefined, false, false).pullRequestStatus?.label
		).toBe("Open");
		expect(getNotificationChip("PR", raw, undefined, false, false)?.stateLabel).toBe("Open");
		expect(
			getNotificationChip("PR", { state: "closed", merged: true }, undefined, false)?.stateLabel
		).toBe("Closed");
	});

	it("does not turn an issue or a standalone check notification into a PR status", () => {
		expect(
			getNotificationIcon("Issue", undefined, false, "open").pullRequestStatus
		).toBeUndefined();
		expect(getNotificationIcon("CheckSuite").pullRequestStatus).toBeUndefined();
	});
});
