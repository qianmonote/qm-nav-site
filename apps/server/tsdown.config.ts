import { defineConfig } from "tsdown";

export default defineConfig({
	clean: true,
	entry: "./src/index.ts",
	format: "esm",
	noExternal: [/@qm-nav-site\/.*/],
	outDir: "./dist",
});
