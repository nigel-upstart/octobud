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

import { describe, expect, it } from "vitest";
import { getSnoozePresetDate, parseSnoozePresets } from "./snoozePresets";

describe("snooze presets", () => {
	it("treats hourly presets as elapsed time, even when they cross midnight", () => {
		const now = new Date(2026, 0, 5, 23, 30);
		expect(getSnoozePresetDate("1h", now)).toEqual(new Date(2026, 0, 6, 0, 30));
		expect(getSnoozePresetDate("4h", now)).toEqual(new Date(2026, 0, 6, 3, 30));
	});

	it("uses 8am local time for calendar presets", () => {
		const sunday = new Date(2026, 0, 4, 7, 12);
		const monday = new Date(2026, 0, 5, 7, 12);
		expect(getSnoozePresetDate("tomorrow", sunday)).toEqual(new Date(2026, 0, 5, 8));
		expect(getSnoozePresetDate("next-week", sunday)).toEqual(new Date(2026, 0, 5, 8));
		expect(getSnoozePresetDate("next-week", monday)).toEqual(new Date(2026, 0, 12, 8));
	});

	it("preserves the chosen shortcut order", () => {
		expect(parseSnoozePresets('["30m","next-week","1h"]')).toEqual(["30m", "next-week", "1h"]);
	});

	it.each([null, "{", '["1h"]', '["1h","4h","invalid"]', '["1h","4h","4h"]'])(
		"uses defaults when storage is missing or invalid (%s)",
		(raw) => expect(parseSnoozePresets(raw)).toEqual(["1h", "4h", "tomorrow"])
	);
});
