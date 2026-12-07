import { describe, expect, it } from "vitest";
import { checkSegments, reviewerMark } from "./prSummary";

describe("PR summary", () => {
	it("uses marks and accessible text for every reviewer state", () => {
		expect(reviewerMark("approved")).toMatchObject({ symbol: "✓", label: "Approved" });
		expect(reviewerMark("changes_requested")).toMatchObject({
			symbol: "✗",
			label: "Changes requested",
		});
		expect(reviewerMark("commented")).toMatchObject({ symbol: "◇", label: "Commented" });
		expect(reviewerMark()).toMatchObject({ symbol: "○", label: "Awaiting response" });
		expect(reviewerMark("dismissed").label).toBe("Dismissed");
	});
	it("shows a consistent passed denominator and omits zero categories", () => {
		expect(
			checkSegments({ passed: 4, running: 2, failed: 3, waiting: 1, total: 10 }).map((s) => s.text)
		).toEqual(["4/10 passed", "2 running", "3 failed", "1 waiting"]);
		expect(
			checkSegments({ passed: 0, running: 0, failed: 3, waiting: 0, total: 3 }).map((s) => s.text)
		).toEqual(["3 failed"]);
		expect(checkSegments({ passed: 0, running: 0, failed: 0, waiting: 0, total: 0 })).toEqual([]);
	});
});
