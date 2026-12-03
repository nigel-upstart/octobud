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

import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { writable } from "svelte/store";
import { describe, expect, it } from "vitest";
import type { Notification } from "$lib/api/types";
import NotificationRow from "./NotificationRow.svelte";

function renderRow(overrides: Partial<Notification>) {
	const notification: Notification = {
		id: "123",
		subjectType: "pull_request",
		subjectTitle: "Improve status indicators",
		repoFullName: "octobud-hq/octobud",
		reason: "mention",
		archived: false,
		isRead: false,
		muted: false,
		starred: false,
		updatedAt: new Date().toISOString(),
		labels: [],
		viewIds: ["inbox"],
		...overrides,
	};
	const pageController = {
		stores: {
			pageData: writable({ items: [notification] }),
			splitModeEnabled: writable(false),
			pendingFocusIndex: writable(-1),
			keyboardFocusIndex: writable(-1),
			savedListScrollPosition: writable(0),
			snoozeDropdownState: writable(null),
			tagDropdownState: writable(null),
		},
	};

	render(NotificationRow, {
		props: { notification },
		context: new Map([["notificationPageController", pageController]]),
	});
	return screen.getByRole("button", { name: "Open details for Improve status indicators" });
}

describe("NotificationRow action tooltips", () => {
	it("explains Mute on hover and hides after the pointer leaves", async () => {
		renderRow({});
		const mute = screen.getByRole("button", { name: "Mute" });
		await fireEvent.pointerEnter(mute);
		const tooltip = await screen.findByRole("tooltip");
		expect(tooltip).toHaveTextContent("Mute — Hide this thread and future updates");
		expect(mute).toHaveAccessibleDescription("Mute — Hide this thread and future updates");
		await fireEvent.pointerLeave(mute);
		await fireEvent.pointerEnter(tooltip);
		expect(tooltip).toBeInTheDocument();
		await fireEvent.pointerLeave(tooltip);
		await waitFor(() => expect(tooltip).not.toBeInTheDocument());
		expect(mute).not.toHaveAttribute("aria-describedby");
	});

	it("shows Archive on keyboard focus and dismisses it with Escape without moving focus", async () => {
		renderRow({});
		const archive = screen.getByRole("button", { name: "Archive" });
		archive.focus();
		expect(await screen.findByRole("tooltip")).toHaveTextContent(
			"Archive — Dismiss until the next update"
		);
		await fireEvent.keyDown(archive, { key: "Escape" });
		expect(screen.queryByRole("tooltip")).not.toBeInTheDocument();
		expect(archive).toHaveFocus();
	});
});

describe("NotificationRow PR status", () => {
	it("shows a draft label with a tooltip and includes it in the row's accessible description", () => {
		const row = renderRow({ subjectState: "open", subjectDraft: true });
		const description = "Pull request: Draft. Check status unavailable in Octobud.";
		expect(within(row).getByText("Draft").parentElement).toHaveAttribute("title", description);
		expect(row).toHaveAccessibleDescription(description);
	});

	it("does not use an open label or color for a PR with no metadata", () => {
		const row = renderRow({});
		expect(within(row).getByText("Status unknown").parentElement).toHaveClass("text-gray-600");
		expect(row).toHaveAccessibleDescription(
			"Pull request: Status unknown. Check status unavailable in Octobud."
		);
	});

	it("does not add PR status to an issue row", () => {
		const row = renderRow({ subjectType: "issue" });
		expect(row).not.toHaveAttribute("aria-describedby");
		expect(row).not.toHaveTextContent("Check status");
	});
});
