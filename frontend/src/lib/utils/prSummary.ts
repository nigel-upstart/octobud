import type { CheckSummary } from "$lib/api/pullRequestLifecycle";

export function reviewerMark(state?: string) {
	switch (state?.toLowerCase()) {
		case "approved":
			return { symbol: "✓", label: "Approved", color: "text-green-700 dark:text-green-300" };
		case "changes_requested":
			return { symbol: "✗", label: "Changes requested", color: "text-red-700 dark:text-red-300" };
		case "commented":
			return { symbol: "◇", label: "Commented", color: "text-blue-700 dark:text-blue-300" };
		case "dismissed":
			return { symbol: "○", label: "Dismissed", color: "text-gray-600 dark:text-gray-300" };
		default:
			return { symbol: "○", label: "Awaiting response", color: "text-gray-600 dark:text-gray-300" };
	}
}

export function checkSegments(s: CheckSummary) {
	return [
		{
			count: s.passed,
			text: `${s.passed}/${s.total} passed`,
			color: "text-green-700 dark:text-green-300",
		},
		{ count: s.running, text: `${s.running} running`, color: "text-blue-700 dark:text-blue-300" },
		{ count: s.failed, text: `${s.failed} failed`, color: "text-red-700 dark:text-red-300" },
		{ count: s.waiting, text: `${s.waiting} waiting`, color: "text-gray-600 dark:text-gray-300" },
	].filter((segment) => segment.count > 0);
}
