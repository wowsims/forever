// Unit-test config. The site build stays in vite.config.mts. This adds a DOM, the test files and the pools they run
// in, and reuses the same aliases so a test resolves imports exactly as the app does.
import path from 'path';
import { defineConfig } from 'vitest/config';

import { simlPlugin } from './tools/vite/siml.mts';
import { UI_ALIASES } from './vite.config.mts';

const here = import.meta.dirname;
// A project's `include` adds to the root's, so a root `include` would make `tailwind-node` run every test file.
const TESTS = ['ui/**/*.test.ts', 'ui/**/*.test.tsx', 'workers/*/src/**/*.test.ts'];
// Both import @tailwindcss/node (through ui/testing/tailwind/), which calls module.registerHooks on import. In the vm
// pools Vitest's node:module throws on that call.
const TAILWIND_NODE_TESTS = ['ui/canonical_classes.test.ts', 'ui/no_class_hooks.test.ts'];

export default defineConfig({
	resolve: {
		alias: {
			'virtual:i18next-loader': path.resolve(here, 'tools/vite/stub-i18n.js'),
			...UI_ALIASES,
		},
	},
	plugins: [simlPlugin()],
	// The site build hashes the database files into this (vite.config.mts); a test reads the URLs it gives.
	define: { 'import.meta.env.VITE_DATABASE_VERSION': JSON.stringify('test') },
	// Same JSX contract as the app.
	oxc: {
		jsx: { runtime: 'automatic', importSource: 'react' },
	},
	test: {
		environment: 'happy-dom',
		setupFiles: [path.resolve(here, 'vitest.setup.ts')],
		restoreMocks: true,
		// Vitest empties every CSS import it does not include, `?raw` too; SPEC_THEMES and COLOR_TOKENS parse these.
		css: { include: [/\/ui\/styles\/theme\/(specs|colors)\.css\?raw$/] },
		// An externalised dependency imports chart.js natively, past `vi.mock('chart.js')`, and the
		// real one cannot build its scales under happy-dom.
		server: { deps: { inline: ['react-chartjs-2'] } },
		// The vm workers share one process, and each keeps every file's world until it reaches `vmMemoryLimit`. Vitest's
		// default, one worker fewer than the cores, held nearly twice the memory and timed tests out on a busy machine.
		maxWorkers: 6,
		// The vmThreads pool imports happy-dom once per worker and the forks pool once per test file. A file still gets
		// its own window, globals and modules.
		projects: [
			{ extends: true, test: { name: 'vm', pool: 'vmThreads', include: TESTS, exclude: TAILWIND_NODE_TESTS } },
			{ extends: true, test: { name: 'tailwind-node', pool: 'forks', include: TAILWIND_NODE_TESTS } },
		],
	},
});
