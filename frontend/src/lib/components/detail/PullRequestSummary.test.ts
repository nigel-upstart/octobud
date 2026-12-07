import { render, screen, waitFor } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import { refreshPullRequestLifecycles } from "$lib/api/pullRequestLifecycle";
import PullRequestSummary from "./PullRequestSummary.svelte";

vi.mock("$lib/api/pullRequestLifecycle", () => ({ refreshPullRequestLifecycles: vi.fn() }));
const request = vi.mocked(refreshPullRequestLifecycles);
afterEach(() => vi.clearAllMocks());

describe("PullRequestSummary", () => {
	it("renders reviewers with accessible states and nonzero check counts", async () => {
		request.mockResolvedValue({
			statuses: {
				"1": {
					state: "open",
					merged: false,
					draft: false,
					checks: { passed: 4, running: 2, failed: 3, waiting: 0, total: 9 },
					comments: { total: 6, unresolved: 2 },
				},
			},
		});
		const view = render(PullRequestSummary, {
			githubId: "1",
			reviewers: [
				{ login: "alex", reviewStatus: "approved" },
				{ login: "sam" },
				{ login: "jo", reviewStatus: "changes_requested" },
			],
		});
		expect(screen.getByTitle("alex: Approved")).toHaveTextContent("alex ✓");
		expect(screen.getByTitle("sam: Awaiting response")).toHaveTextContent("sam ○");
		expect(screen.getByTitle("jo: Changes requested")).toHaveTextContent("jo ✗");
		await screen.findByText("4/9 passed");
		expect(screen.getByText("2 running")).toBeInTheDocument();
		expect(screen.getByText("3 failed")).toBeInTheDocument();
		expect(screen.queryByText(/waiting$/)).not.toBeInTheDocument();
		expect(screen.getByText("6 comments / 2 unresolved")).toBeInTheDocument();
		expect(screen.queryByText("Merge conflicts need resolution")).not.toBeInTheDocument();
		view.unmount();
	});
	it("shows confirmed conflicts after Checks even without check counts", async () => {
		request.mockResolvedValue({
			statuses: { "1": { state: "open", merged: false, draft: false, hasMergeConflicts: true } },
		});
		const view = render(PullRequestSummary, { githubId: "1" });
		const warning = await screen.findByText("Merge conflicts need resolution");
		expect(warning.parentElement).toHaveTextContent(
			/Checks:\s*Unknown\s*Merge conflicts need resolution/
		);
		view.unmount();
	});
	it("doesn't let a late response replace the next PR's checks or conflict status", async () => {
		let resolve!: (v: Awaited<ReturnType<typeof refreshPullRequestLifecycles>>) => void;
		request.mockImplementationOnce(
			() =>
				new Promise((r) => {
					resolve = r;
				})
		);
		request.mockResolvedValueOnce({
			statuses: {
				"2": {
					state: "open",
					merged: false,
					draft: false,
					checks: { passed: 0, running: 0, failed: 2, waiting: 0, total: 2, partial: true },
					comments: { total: 1, unresolved: 1, partial: true },
				},
			},
		});
		const view = render(PullRequestSummary, { githubId: "1" });
		await waitFor(() => expect(request).toHaveBeenCalledTimes(1));
		await view.rerender({ githubId: "2" });
		await screen.findByText("2 failed");
		expect(screen.getByText("Partial counts")).toBeInTheDocument();
		expect(screen.getByText("1 comments / 1 unresolved")).toBeInTheDocument();
		resolve({
			statuses: {
				"1": {
					state: "open",
					merged: false,
					draft: false,
					hasMergeConflicts: true,
					checks: { passed: 8, running: 0, failed: 0, waiting: 0, total: 8 },
				},
			},
		});
		await Promise.resolve();
		expect(screen.queryByText("8/8 passed")).not.toBeInTheDocument();
		expect(screen.queryByText("Merge conflicts need resolution")).not.toBeInTheDocument();
		expect(request.mock.calls[0][1].aborted).toBe(true);
		view.unmount();
	});
});
