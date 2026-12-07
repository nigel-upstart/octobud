<script lang="ts">
	import { onMount, onDestroy } from "svelte";
	import type { BackendUserRef, BackendTeamRef } from "$lib/api/types";
	import {
		refreshPullRequestLifecycles,
		type CheckSummary,
		type CommentSummary,
	} from "$lib/api/pullRequestLifecycle";
	import { reviewerMark, checkSegments } from "$lib/utils/prSummary";

	export let githubId: string | undefined;
	export let reviewers: BackendUserRef[] = [];
	export let teams: BackendTeamRef[] = [];
	let mounted = false;
	let activeId: string | undefined;
	let checks: CheckSummary | undefined;
	let comments: CommentSummary | undefined;
	let hasMergeConflicts = false;
	let controller: AbortController | undefined;
	let timer: ReturnType<typeof setTimeout> | undefined;
	$: sortedReviewers = [...reviewers].sort((a, b) => a.login.localeCompare(b.login));
	$: segments = checks ? checkSegments(checks) : [];
	$: if (mounted && githubId !== activeId) start(githubId);

	function start(id: string | undefined) {
		controller?.abort();
		clearTimeout(timer);
		activeId = id;
		checks = undefined;
		comments = undefined;
		hasMergeConflicts = false;
		if (!id) return;
		controller = new AbortController();
		void refresh(id, controller.signal);
	}

	async function refresh(id: string, signal: AbortSignal) {
		let delay = 60_000;
		try {
			const result = await refreshPullRequestLifecycles([id], signal);
			if (signal.aborted) return;
			const status = result.statuses[id];
			checks = status?.checks;
			comments = status?.comments;
			hasMergeConflicts = status?.hasMergeConflicts ?? false;
			if (result.retryAfterMs) delay = Math.max(2_000, result.retryAfterMs);
		} catch {
			if (!signal.aborted) {
				checks = undefined;
				hasMergeConflicts = false;
			}
		}
		if (!signal.aborted) timer = setTimeout(() => void refresh(id, signal), delay);
	}

	onMount(() => {
		mounted = true;
	});
	onDestroy(() => {
		controller?.abort();
		clearTimeout(timer);
	});
</script>

<div class="space-y-1 pt-2 text-sm text-gray-700 dark:text-gray-300">
	<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
		<span class="font-medium">Reviewers:</span>
		{#each sortedReviewers as reviewer (reviewer.login)}
			{@const mark = reviewerMark(reviewer.reviewStatus)}
			<span class="inline-flex items-center gap-1" title={`${reviewer.login}: ${mark.label}`}>
				<span>{reviewer.login}</span>
				<span class={mark.color} aria-hidden="true">{mark.symbol}</span>
				<span class="sr-only">{mark.label}</span>
			</span>
		{/each}
		{#each teams as team (team.slug)}
			<span title="Team review requested"
				>{team.slug} <span aria-hidden="true">○</span><span class="sr-only"
					>Team review requested</span
				></span
			>
		{/each}
		{#if !reviewers.length && !teams.length}<span>—</span>{/if}
		{#if comments && comments.total > 0}
			<span
				class="text-gray-600 dark:text-gray-300"
				title={comments.partial
					? "GitHub omitted or paginated some review threads; unresolved count is partial."
					: "Conversation comments and unresolved review threads."}
			>
				{comments.total} comments / {comments.unresolved} unresolved
				{#if comments.partial}<span class="sr-only">, partial count</span>{/if}
			</span>
		{/if}
	</div>
	<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
		<span class="font-medium">Checks:</span>
		{#each segments as segment (segment.text)}
			<span class={segment.color}>{segment.text}</span>
		{/each}
		{#if !checks}<span>Unknown</span>
		{:else if !segments.length}<span>{checks.partial ? "No counts available" : "None"}</span>{/if}
		{#if checks?.partial}<span
				title="GitHub omitted or paginated some checks; these counts cover only the observed checks."
				>Partial counts</span
			>{/if}
		{#if hasMergeConflicts}
			<span class="font-medium text-red-700 dark:text-red-300">Merge conflicts need resolution</span
			>
		{/if}
	</div>
</div>
