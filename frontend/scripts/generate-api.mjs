// Generates TypeScript types for the backend API from the committed OpenAPI contract.
// Shared by `npm run generate:api` and the up-to-date check in
// src/lib/api/generated/openapi.test.ts so both produce byte-identical output.
import { readFile, writeFile, mkdir } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import openapiTS, { astToString } from "openapi-typescript";
import { createRequire } from "node:module";

// Load prettier through Node's resolver: under Vitest the "browser" export condition
// would otherwise resolve to the standalone build, which lacks resolveConfig.
/** @type {typeof import("prettier")} */
const prettier = createRequire(import.meta.url)("prettier");

const frontendDir = resolve(dirname(fileURLToPath(import.meta.url)), "..");

export const specPath = resolve(frontendDir, "../api/openapi.json");
export const outputPath = resolve(frontendDir, "src/lib/api/generated/openapi.ts");

/** @returns {Promise<string>} the formatted contents of the generated types file */
export async function generateApiTypes() {
	const spec = JSON.parse(await readFile(specPath, "utf8"));
	const ast = await openapiTS(spec);
	const source =
		"// This file is generated from ../api/openapi.json by scripts/generate-api.mjs.\n" +
		"// Do not edit by hand; run `npm run generate:api` to regenerate.\n\n" +
		astToString(ast);
	const config = (await prettier.resolveConfig(outputPath)) ?? {};
	return prettier.format(source, { ...config, filepath: outputPath });
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
	const contents = await generateApiTypes();
	await mkdir(dirname(outputPath), { recursive: true });
	await writeFile(outputPath, contents);
	console.log(`Wrote ${outputPath}`);
}
