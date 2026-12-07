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
import { hasUpdatedFilter, isValidField } from "./queryParser";

describe("relative update queries", () => {
	it("recognizes updated as an autocomplete field", () => {
		expect(isValidField("updated")).toBe(true);
	});

	it.each(["updated:>30m", "in:inbox (title:urgent OR -UPDATED:<2h)", "NOT updated : >7d"])(
		"detects a relative filter in %s",
		(query) => expect(hasUpdatedFilter(query)).toBe(true)
	);

	it.each([
		'title:"needs updated:>30m"',
		'title:"quoted \\" updated:>30m"',
		"title:updated",
		"last_updated:>30m",
	])("ignores non-qualifiers in %s", (query) => expect(hasUpdatedFilter(query)).toBe(false));
});
