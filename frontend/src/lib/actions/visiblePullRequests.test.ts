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

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Notification } from "$lib/api/types";
import { refreshPullRequestLifecycles } from "$lib/api/pullRequestLifecycle";
import { refreshVisiblePullRequests } from "./visiblePullRequests";

vi.mock("$lib/api/pullRequestLifecycle", () => ({ refreshPullRequestLifecycles: vi.fn() }));
const request = vi.mocked(refreshPullRequestLifecycles);
const open = { state: "open", merged: false, draft: false };
let cleanup = () => {};

function mount() {
	const container = document.createElement("div");
	Object.defineProperty(container, "clientHeight", { value: 100 });
	container.getBoundingClientRect = () => DOMRect.fromRect({ y: 0, height: 100 });
	document.body.append(container);
	const items = ["visible", "ahead", "far"].map((githubId, index) => {
		const row = document.createElement("div");
		row.dataset.prNotification = githubId;
		row.getBoundingClientRect = () =>
			DOMRect.fromRect({ y: index * 100 - container.scrollTop, height: 100 });
		container.append(row);
		return {
			githubId,
			subjectState: open.state,
			subjectDraft: open.draft,
			subjectMerged: open.merged,
		} as Notification;
	});
	const onChanged = vi.fn(async () => {});
	const action = refreshVisiblePullRequests(container, { items, onChanged });
	cleanup = () => {
		if (action) action.destroy?.();
		container.remove();
	};
	return { container, onChanged };
}

describe("visible pull request refresh", () => {
	beforeEach(() => {
		vi.useFakeTimers();
		vi.spyOn(document, "hidden", "get").mockReturnValue(false);
		request.mockReset();
		request.mockResolvedValue({ statuses: { visible: open, ahead: open, far: open } });
	});
	afterEach(() => {
		cleanup();
		vi.restoreAllMocks();
		vi.useRealTimers();
	});

	it("loads visible and next-screen PRs, then checks only visible rows after five minutes", async () => {
		const { container } = mount();
		await vi.advanceTimersByTimeAsync(250);
		expect(request).toHaveBeenCalledExactlyOnceWith(["visible", "ahead"], expect.any(AbortSignal));

		container.scrollTop = 100;
		container.dispatchEvent(new Event("scroll"));
		await vi.advanceTimersByTimeAsync(250);
		expect(request).toHaveBeenLastCalledWith(["far"], expect.any(AbortSignal));

		await vi.advanceTimersByTimeAsync(315_000);
		expect(request).toHaveBeenCalledTimes(3);
		expect(request).toHaveBeenLastCalledWith(["ahead"], expect.any(AbortSignal));
	});

	it("reloads the filtered list when a visible PR merges, without opening the detail", async () => {
		request.mockResolvedValueOnce({
			statuses: { visible: { state: "closed", merged: true, draft: false } },
		});
		const { onChanged } = mount();
		await vi.advanceTimersByTimeAsync(250);
		expect(onChanged).toHaveBeenCalledExactlyOnceWith(expect.any(AbortSignal));
	});

	it("does not fetch in a hidden tab and resumes when it becomes visible", async () => {
		const hidden = vi.spyOn(document, "hidden", "get").mockReturnValue(true);
		mount();
		await vi.advanceTimersByTimeAsync(15_000);
		expect(request).not.toHaveBeenCalled();

		hidden.mockReturnValue(false);
		document.dispatchEvent(new Event("visibilitychange"));
		await vi.advanceTimersByTimeAsync(250);
		expect(request).toHaveBeenCalledExactlyOnceWith(["visible", "ahead"], expect.any(AbortSignal));
	});
});
