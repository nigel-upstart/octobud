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

export const SNOOZE_PRESETS = {
	"15m": { label: "15 minutes", minutes: 15 },
	"30m": { label: "30 minutes", minutes: 30 },
	"1h": { label: "1 hour", minutes: 60 },
	"2h": { label: "2 hours", minutes: 120 },
	"4h": { label: "4 hours", minutes: 240 },
	"8h": { label: "8 hours", minutes: 480 },
	tomorrow: { label: "Tomorrow (8am)" },
	"next-week": { label: "Next Monday (8am)" },
} as const;

export type SnoozePreset = keyof typeof SNOOZE_PRESETS;
export const DEFAULT_SNOOZE_PRESETS = ["1h", "4h", "tomorrow"] as const;

export function isSnoozePreset(value: unknown): value is SnoozePreset {
	return typeof value === "string" && Object.hasOwn(SNOOZE_PRESETS, value);
}

export function parseSnoozePresets(stored: string | null): SnoozePreset[] {
	if (stored) {
		try {
			const parsed: unknown = JSON.parse(stored);
			if (
				Array.isArray(parsed) &&
				parsed.length === DEFAULT_SNOOZE_PRESETS.length &&
				parsed.every(isSnoozePreset) &&
				new Set(parsed).size === parsed.length
			) {
				return parsed;
			}
		} catch {
			// Invalid stored settings fall back to the defaults.
		}
	}
	return [...DEFAULT_SNOOZE_PRESETS];
}

export function getSnoozePresetDate(preset: SnoozePreset, now = new Date()): Date {
	const choice = SNOOZE_PRESETS[preset];
	if ("minutes" in choice) {
		return new Date(now.getTime() + choice.minutes * 60_000);
	}
	// Calendar presets are anchored to local time, including across DST.
	const days = preset === "tomorrow" ? 1 : (7 - now.getDay() + 1) % 7 || 7;
	return new Date(now.getFullYear(), now.getMonth(), now.getDate() + days, 8);
}
