<script lang="ts">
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

	import type { Notification } from "$lib/api/types";
	import { getNotificationSettingsStore } from "$lib/stores/notificationSettings";
	import { getSnoozePresetDate, SNOOZE_PRESETS, type SnoozePreset } from "$lib/utils/snoozePresets";
	import { onMount, onDestroy, tick } from "svelte";

	export let notification: Notification;
	export let isOpen: boolean = false;
	export let onSnooze: (until: string) => void = () => {};
	export let onUnsnooze: () => void = () => {};
	export let onOpenCustomDialog: () => void = () => {};
	export let onClose: () => void = () => {};
	export let forceShowUnsnooze: boolean = false; // For bulk operations

	let dropdownElement: HTMLDivElement | null = null;
	let buttonElement: HTMLButtonElement | null = null;
	let dropdownPosition: {
		top: number;
		left: number | "auto";
		right: number | "auto";
	} = {
		top: 0,
		left: 0,
		right: "auto",
	};
	let isPositioned = false;

	export function setButtonElement(element: HTMLButtonElement | null) {
		buttonElement = element;
	}

	// Reset position when dropdown closes
	$: if (!isOpen) {
		isPositioned = false;
	}

	// Calculate dropdown position based on button position
	async function calculatePosition() {
		if (!dropdownElement || !buttonElement || typeof window === "undefined") {
			return;
		}

		// Wait for the dropdown to be fully rendered
		await tick();

		const buttonRect = buttonElement.getBoundingClientRect();
		const dropdownWidth = 220; // min-w-[220px]
		const dropdownHeight = dropdownElement.scrollHeight || 200; // estimated height
		const viewportWidth = window.innerWidth;
		const viewportHeight = window.innerHeight;
		const padding = 8; // space between button and dropdown

		// Calculate initial position below the button
		let top = buttonRect.bottom + padding;
		let left: number | "auto" = buttonRect.left;
		let right: number | "auto" = "auto";

		// Check if dropdown would overflow on the right
		const wouldOverflowRight = (left as number) + dropdownWidth > viewportWidth - 20;
		if (wouldOverflowRight) {
			// Align to the right edge of the button instead
			right = viewportWidth - buttonRect.right;
			left = buttonRect.right - dropdownWidth;
		}

		// Check if dropdown would overflow on the bottom
		const wouldOverflowBottom = top + dropdownHeight > viewportHeight - 20;
		if (wouldOverflowBottom) {
			// Position above the button instead
			top = buttonRect.top - dropdownHeight - padding;
		}

		// Ensure dropdown doesn't go off the top
		if (top < 10) {
			top = 10;
		}

		// Ensure dropdown doesn't go off the left
		if (left < 10) {
			left = 10;
		}

		dropdownPosition = {
			top,
			left: right === "auto" ? left : "auto",
			right: right === "auto" ? "auto" : right,
		};
		isPositioned = true;
	}

	// Watch for the element to be bound
	$: if (dropdownElement && buttonElement && isOpen && typeof window !== "undefined") {
		void calculatePosition();
	}

	const { snoozePresets } = getNotificationSettingsStore();

	$: isSnoozed = forceShowUnsnooze || !!notification.snoozedUntil;

	function handlePreset(preset: SnoozePreset) {
		onSnooze(getSnoozePresetDate(preset).toISOString());
		onClose();
	}

	function handleCustomDate() {
		onOpenCustomDialog();
		onClose();
	}

	function handleUnsnooze() {
		onUnsnooze();
		onClose();
	}

	function handleClickOutside(event: MouseEvent) {
		if (
			dropdownElement &&
			!dropdownElement.contains(event.target as Node) &&
			buttonElement &&
			!buttonElement.contains(event.target as Node)
		) {
			onClose();
		}
	}

	function handleKeyDown(event: KeyboardEvent) {
		if (!isOpen) return;

		const key = event.key;

		// Handle number keys 1-3 for presets, 4 for a custom date.
		if (key >= "1" && key <= "3") {
			event.preventDefault();
			handlePreset($snoozePresets[Number(key) - 1]);
		} else if (key === "4") {
			event.preventDefault();
			handleCustomDate();
		}

		// Handle key 5 for unsnooze (if snoozed)
		if (key === "5" && isSnoozed) {
			event.preventDefault();
			handleUnsnooze();
		}

		// Handle Escape to close
		if (key === "Escape") {
			event.preventDefault();
			onClose();
		}
	}

	// Track if we've added event listeners
	let listenersAdded = false;

	function addListeners() {
		if (typeof document !== "undefined" && !listenersAdded) {
			document.addEventListener("click", handleClickOutside);
			document.addEventListener("keydown", handleKeyDown);
			listenersAdded = true;
		}
	}

	function removeListeners() {
		if (typeof document !== "undefined" && listenersAdded) {
			document.removeEventListener("click", handleClickOutside);
			document.removeEventListener("keydown", handleKeyDown);
			listenersAdded = false;
		}
	}

	onMount(() => {
		if (isOpen) {
			addListeners();
		}
	});

	onDestroy(() => {
		removeListeners();
	});

	$: {
		// Only run on client side
		if (typeof document !== "undefined") {
			if (isOpen) {
				addListeners();
			} else {
				removeListeners();
			}
		}
	}
</script>

{#if isOpen}
	<div
		bind:this={dropdownElement}
		role="dialog"
		aria-label="Snooze options"
		tabindex="-1"
		class="fixed min-w-[220px] rounded-lg border border-gray-300 bg-white shadow-lg dark:border-gray-700 dark:bg-gray-900 {isPositioned
			? 'opacity-100'
			: 'opacity-0'} transition-opacity duration-75"
		style="z-index: 9999; top: {dropdownPosition.top}px; {dropdownPosition.left !== 'auto'
			? `left: ${dropdownPosition.left}px;`
			: ''} {dropdownPosition.right !== 'auto' ? `right: ${dropdownPosition.right}px;` : ''}"
		on:click|stopPropagation
		on:mousedown|stopPropagation
		on:keydown|stopPropagation
	>
		<!-- Header -->
		<div class="border-b border-gray-200 px-3 py-2 dark:border-gray-800 cursor-default">
			<h3 class="text-xs font-semibold tracking-wide text-gray-500 dark:text-gray-400">
				Snooze until
			</h3>
		</div>

		<!-- Options -->
		<div class="py-1 cursor-default">
			{#each $snoozePresets as preset, index (preset)}
				<button
					type="button"
					class="flex w-full items-center justify-between px-3 py-2 text-left text-sm text-gray-700 transition hover:bg-gray-100 dark:text-gray-200 dark:hover:bg-gray-800 cursor-pointer"
					on:click|stopPropagation={() => handlePreset(preset)}
				>
					<span>{SNOOZE_PRESETS[preset].label}</span>
					<span class="ml-2 text-xs text-gray-400 dark:text-gray-500">{index + 1}</span>
				</button>
			{/each}
			<button
				type="button"
				class="flex w-full items-center justify-between px-3 py-2 text-left text-sm text-gray-700 transition hover:bg-gray-100 dark:text-gray-200 dark:hover:bg-gray-800 cursor-pointer"
				on:click|stopPropagation={handleCustomDate}
			>
				<span>Custom date...</span>
				<span class="ml-2 text-xs text-gray-400 dark:text-gray-500">4</span>
			</button>
		</div>

		{#if isSnoozed}
			<div class="my-1 border-t border-gray-200 dark:border-gray-800"></div>
			<button
				type="button"
				class="flex w-full items-center justify-between px-3 py-2 text-left text-sm text-red-600 transition hover:bg-gray-100 dark:text-red-400 dark:hover:bg-gray-800 cursor-pointer"
				on:click|stopPropagation={handleUnsnooze}
			>
				<span>Unsnooze</span>
				<span class="ml-2 text-xs text-red-400 dark:text-red-500">5</span>
			</button>
		{/if}
	</div>
{/if}
