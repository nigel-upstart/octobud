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

import type { Action } from "svelte/action";
import type { Notification } from "$lib/api/types";
import { refreshPullRequestLifecycles } from "$lib/api/pullRequestLifecycle";

const MAX_BATCH = 30;
const FRESH_MS = 5 * 60_000;

interface Options {
	items: Notification[];
	onChanged: (signal: AbortSignal) => Promise<void>;
}

/** Refresh the visible list independently of the GitHub Notifications API. */
export const refreshVisiblePullRequests: Action<HTMLElement, Options> = (container, options) => {
	const doc = container.ownerDocument;
	const checkedUntil = new Map<string, number>();
	const controller = new AbortController();
	let timer: ReturnType<typeof setTimeout> | undefined;
	let pending = false;
	let retryAt = 0;
	let scrollTop = container.scrollTop;
	let scrollingDown = true;

	function schedule(includeAhead: boolean, delay = 250) {
		clearTimeout(timer);
		timer = undefined;
		if (doc.hidden || controller.signal.aborted || pending) return;
		timer = setTimeout(
			() => {
				timer = undefined;
				void refresh(includeAhead);
			},
			Math.max(delay, retryAt - Date.now())
		);
	}

	async function refresh(includeAhead: boolean) {
		if (pending || controller.signal.aborted || doc.hidden || !container.clientHeight) return;
		const { top } = container.getBoundingClientRect();
		const bottom = top + container.clientHeight;
		const now = Date.now();
		for (const [id, expiry] of checkedUntil) {
			if (expiry <= now) checkedUntil.delete(id);
		}
		const visible: string[] = [];
		const ahead: string[] = [];
		for (const row of container.querySelectorAll<HTMLElement>("[data-pr-notification]")) {
			const id = row.dataset.prNotification;
			if (!id || checkedUntil.has(id)) continue;
			const bounds = row.getBoundingClientRect();
			if (bounds.bottom > top && bounds.top < bottom) {
				visible.push(id);
			} else if (
				includeAhead &&
				(scrollingDown
					? bounds.top >= bottom && bounds.top < bottom + container.clientHeight
					: bounds.bottom <= top && bounds.bottom > top - container.clientHeight)
			) {
				ahead.push(id);
			}
		}
		const eligible = [...new Set([...visible, ...ahead])];
		const ids = eligible.slice(0, MAX_BATCH);
		if (!ids.length) return;

		pending = true;
		const startScrollTop = container.scrollTop;
		const startItems = options.items;
		let recheck = eligible.length > MAX_BATCH;
		try {
			const { statuses, retryAfterMs } = await refreshPullRequestLifecycles(ids, controller.signal);
			if (controller.signal.aborted) return;
			retryAt = retryAfterMs ? Date.now() + retryAfterMs : 0;
			recheck ||= !!retryAfterMs;

			const changed = new Set<string>();
			for (const item of options.items) {
				const id = item.githubId;
				const status = id ? statuses[id] : undefined;
				if (
					id &&
					status &&
					(item.subjectState !== status.state ||
						item.subjectMerged !== status.merged ||
						item.subjectDraft !== status.draft)
				) {
					changed.add(id);
				}
			}
			if (!retryAfterMs) {
				const expiry = Date.now() + FRESH_MS;
				for (const id of ids) {
					if (!changed.has(id)) checkedUntil.set(id, expiry);
				}
			}
			if (changed.size) await options.onChanged(controller.signal);
		} catch {
			// A failed metadata refresh must not block or clear the list.
			retryAt = Date.now() + 30_000;
		} finally {
			pending = false;
			if (recheck || startScrollTop !== container.scrollTop || startItems !== options.items) {
				schedule(true);
			}
		}
	}

	function onScroll() {
		scrollingDown = container.scrollTop >= scrollTop;
		scrollTop = container.scrollTop;
		schedule(true);
	}

	const onVisible = () => schedule(true);
	container.addEventListener("scroll", onScroll, { passive: true });
	doc.addEventListener("visibilitychange", onVisible);
	window.addEventListener("resize", onVisible);
	// Cheap local expiry checks only; fresh rows do not even hit the backend.
	const interval = setInterval(() => {
		if (!timer && retryAt <= Date.now()) schedule(false, 0);
	}, 15_000);
	schedule(true);

	return {
		update(next) {
			options = next;
			schedule(true);
		},
		destroy() {
			controller.abort();
			clearTimeout(timer);
			clearInterval(interval);
			container.removeEventListener("scroll", onScroll);
			doc.removeEventListener("visibilitychange", onVisible);
			window.removeEventListener("resize", onVisible);
		},
	};
};
