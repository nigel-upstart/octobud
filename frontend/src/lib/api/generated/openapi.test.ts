// @vitest-environment node
import { readFile } from "node:fs/promises";
import { describe, expect, it } from "vitest";
import { generateApiTypes, outputPath } from "../../../../scripts/generate-api.mjs";

describe("generated OpenAPI types", () => {
	it("match ../api/openapi.json", async () => {
		const [expected, committed] = await Promise.all([
			generateApiTypes(),
			readFile(outputPath, "utf8"),
		]);
		expect(
			committed === expected,
			"src/lib/api/generated/openapi.ts is out of date with ../api/openapi.json; run `npm run generate:api`"
		).toBe(true);
	});
});
