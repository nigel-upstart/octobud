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

import { autoUpdate, computePosition, flip, offset, shift } from "@floating-ui/dom";
import type { Action } from "svelte/action";

const SHOW_DELAY = 250;
const HIDE_DELAY = 150;
let nextId = 0;
let dismissActive: (() => void) | undefined;

export function dismissOpenTooltip(): boolean {
	if (!dismissActive) return false;
	dismissActive();
	return true;
}

/** Show an in-app tooltip without clipping it to the notification list. */
export const tooltip: Action<HTMLElement, string> = (trigger, text) => {
	const doc = trigger.ownerDocument;
	let popup: HTMLDivElement | undefined;
	let stopPositioning: (() => void) | undefined;
	let timer: ReturnType<typeof setTimeout> | undefined;
	let hovered = false;
	let focused = false;
	let overPopup = false;

	function clearTimer() {
		clearTimeout(timer);
		timer = undefined;
	}

	function hide() {
		clearTimer();
		if (!popup) return;
		stopPositioning?.();
		stopPositioning = undefined;
		doc.removeEventListener("keydown", onKeydown, true);
		const popupId = popup.id;
		const ids = (trigger.getAttribute("aria-describedby") ?? "").split(/\s+/);
		if (ids.includes(popupId)) {
			const remaining = ids.filter((id) => id && id !== popupId);
			if (remaining.length) trigger.setAttribute("aria-describedby", remaining.join(" "));
			else trigger.removeAttribute("aria-describedby");
		}
		popup.remove();
		popup = undefined;
		overPopup = false;
		if (dismissActive === hide) dismissActive = undefined;
	}

	function show() {
		clearTimer();
		if (popup || !text || trigger.matches(":disabled") || !trigger.isConnected) return;
		dismissActive?.();
		dismissActive = hide;

		const element = doc.createElement("div");
		popup = element;
		element.id = `action-tooltip-${++nextId}`;
		element.setAttribute("role", "tooltip");
		element.className =
			"fixed left-0 top-0 z-50 w-max max-w-[min(16rem,calc(100vw-1rem))] rounded-md bg-gray-900 px-2 py-1 text-center text-xs font-medium text-white shadow-md dark:bg-gray-100 dark:text-gray-900";
		element.style.visibility = "hidden";
		element.textContent = text;
		element.addEventListener("pointerenter", () => {
			overPopup = true;
			clearTimer();
		});
		element.addEventListener("pointerleave", () => {
			overPopup = false;
			deferHide();
		});
		doc.body.append(element);
		if (text !== trigger.getAttribute("aria-label")) {
			const description = trigger.getAttribute("aria-describedby");
			trigger.setAttribute(
				"aria-describedby",
				description ? `${description} ${element.id}` : element.id
			);
		}
		doc.addEventListener("keydown", onKeydown, true);

		stopPositioning = autoUpdate(trigger, element, () => {
			void computePosition(trigger, element, {
				strategy: "fixed",
				placement: "top",
				middleware: [offset(6), flip(), shift({ padding: 8 })],
			}).then(({ x, y }) => {
				if (popup !== element) return;
				element.style.left = `${x}px`;
				element.style.top = `${y}px`;
				element.style.visibility = "visible";
			});
		});
	}

	function deferHide() {
		if (hovered || focused || overPopup) return;
		clearTimer();
		if (popup) timer = setTimeout(hide, HIDE_DELAY);
	}

	function onEnter(event: PointerEvent) {
		if (event.pointerType === "touch") return;
		hovered = true;
		clearTimer();
		if (!popup) timer = setTimeout(show, SHOW_DELAY);
	}
	function onLeave() {
		hovered = false;
		deferHide();
	}
	function onFocus() {
		if (!trigger.matches(":focus-visible")) return;
		focused = true;
		show();
	}
	function onBlur() {
		focused = false;
		deferHide();
	}
	function onKeydown(event: KeyboardEvent) {
		if (event.key !== "Escape") return;
		hide();
		event.stopPropagation();
	}

	trigger.addEventListener("pointerenter", onEnter);
	trigger.addEventListener("pointerleave", onLeave);
	trigger.addEventListener("focus", onFocus);
	trigger.addEventListener("blur", onBlur);
	trigger.addEventListener("click", hide);

	return {
		update(nextText) {
			text = nextText;
			if (popup) popup.textContent = text;
		},
		destroy() {
			hide();
			trigger.removeEventListener("pointerenter", onEnter);
			trigger.removeEventListener("pointerleave", onLeave);
			trigger.removeEventListener("focus", onFocus);
			trigger.removeEventListener("blur", onBlur);
			trigger.removeEventListener("click", hide);
		},
	};
};
