/** @type {import('vite').UserConfig} */

import fs from 'fs';
import type { IncomingMessage, ServerResponse } from 'http';
import path from 'path';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { type ConfigEnv, defineConfig, type PluginOption, type UserConfigExport } from 'vite';
import { watchAndRun } from 'vite-plugin-watch-and-run';
import { checker } from 'vite-plugin-checker';
import i18nextLoader from 'vite-plugin-i18next-loader';

import { readBuildInfo } from './tools/vite/build_info.mts';
import { simlPlugin } from './tools/vite/siml.mts';
import { SPEC_PAGE_TEMPLATE, specPages } from './tools/vite/spec_pages.mts';

const __dirname = import.meta.dirname;

export const BASE_PATH = path.resolve(__dirname, 'ui');
export const OUT_DIR = path.join(__dirname, 'dist', 'forever');

// The ui/ path aliases. Mirrored by `compilerOptions.paths` in tsconfig.json and by the
// layering rules in .oxlintrc.json; shared with vitest.config.mts from here so the site build and
// the unit tests cannot drift.
export const UI_ALIASES: Record<string, string> = {
	'@sim': path.resolve(BASE_PATH, 'sim'),
	'@generated': path.resolve(BASE_PATH, 'generated'),
	'@worker': path.resolve(BASE_PATH, 'worker'),
	'@ui-kit': path.resolve(BASE_PATH, 'ui-kit'),
	'@features': path.resolve(BASE_PATH, 'features'),
	'@app': path.resolve(BASE_PATH, 'app'),
	'@specs': path.resolve(BASE_PATH, 'specs'),
	'@i18n': path.resolve(BASE_PATH, 'i18n'),
	'@testing': path.resolve(BASE_PATH, 'testing'),
};

function serveExternalAssets() {
	const simWorker = process.env.WASM_WORKER ? '/forever/sim_worker.js' : '/forever/local_worker.js';
	const workerMappings = {
		'/forever/sim_worker.js': simWorker,
		'/forever/net_worker.js': '/forever/net_worker.js',
		'/forever/lib.wasm.gz': '/forever/lib.wasm.gz',
		'/forever/highs.wasm': '/forever/highs.wasm',
		'/forever/siml_names.json': '/forever/siml_names.json',
	};

	return {
		name: 'serve-external-assets',
		configureServer(server) {
			server.middlewares.use((req, res, next) => {
				const url = req.url!;
				const pathname = new URL(url, 'http://localhost').pathname;

				if (Object.keys(workerMappings).includes(pathname)) {
					const targetPath = workerMappings[pathname as keyof typeof workerMappings];
					const assetsPath = path.resolve(__dirname, './dist/forever');
					const requestedPath = path.join(assetsPath, targetPath.replace('/forever/', ''));

					serveFile(res, requestedPath);
					return;
				}

				if (pathname.includes('/forever/assets')) {
					const assetsPath = path.resolve(__dirname, './assets');
					const assetRelativePath = pathname.split('/forever/assets')[1];
					const requestedPath = path.join(assetsPath, assetRelativePath);

					serveFile(res, requestedPath);
					return;
				} else {
					next();
				}
			});
		},
	} satisfies PluginOption;
}

function serveFile(res: ServerResponse<IncomingMessage>, filePath: string) {
	if (fs.existsSync(filePath)) {
		const contentType = determineContentType(filePath);
		res.writeHead(200, { 'Content-Type': contentType });
		fs.createReadStream(filePath).pipe(res);
	} else {
		console.log('Not found on filesystem: ', filePath);
		res.writeHead(404, { 'Content-Type': 'text/plain' });
		res.end('Not Found');
	}
}

function determineContentType(filePath: string) {
	const extension = path.extname(filePath).toLowerCase();
	switch (extension) {
		case '.jpg':
		case '.jpeg':
			return 'image/jpeg';
		case '.png':
			return 'image/png';
		case '.gif':
			return 'image/gif';
		case '.css':
			return 'text/css';
		case '.js':
			return 'text/javascript';
		case '.woff':
		case '.woff2':
			return 'font/woff2';
		case '.json':
			return 'application/json';
		case '.wasm':
			return 'application/wasm'; // Adding MIME type for WebAssembly files
		// Add more cases as needed
		default:
			return 'application/octet-stream';
	}
}

export const getBaseConfig = ({ command, mode }: ConfigEnv) =>
	({
		base: '/forever/',
		root: BASE_PATH,
		resolve: {
			alias: { ...UI_ALIASES },
		},
		build: {
			outDir: OUT_DIR,
			minify: mode === 'development' ? false : 'oxc',
			sourcemap: command === 'serve' ? 'inline' : false,
		},
	}) satisfies Partial<UserConfigExport>;

export default defineConfig(({ command, mode }) => {
	const baseConfig = getBaseConfig({ command, mode });
	const buildInfo = readBuildInfo(__dirname);
	// CI's secret, which a fork's pull request does not have. Without it the build makes no source maps.
	const sentryAuthToken = process.env.SENTRY_AUTH_TOKEN;
	const watchedBackendFiles = [
		path.resolve(__dirname, 'sim/core/character_constants.go'),
		path.resolve(__dirname, 'sim/core/base_stats.go'),
		path.resolve(__dirname, 'sim/core/constants.go'),
		path.resolve(__dirname, 'sim/core/target.go'),
		path.resolve(__dirname, 'sim/core/versus.go'),
		path.resolve(__dirname, 'sim/core/bulk/candidates.go'),
		path.resolve(__dirname, 'sim/core/bulk/ranking.go'),
		path.resolve(__dirname, 'sim/core/bulk/bulk_sim.go'),
		path.resolve(__dirname, 'sim/core/consumes_imbues.go'),
		path.resolve(__dirname, 'sim/core/database.go'),
		path.resolve(__dirname, 'sim/core/itemfit/itemfit.go'),
		path.resolve(__dirname, 'sim/core/rounds/rule.go'),
		path.resolve(__dirname, 'tools/database/gen_character_constants_ts.go'),
		path.resolve(__dirname, 'tools/database/gen_bulksim_constants.ts.go'),
		path.resolve(__dirname, 'tools/database/gen_sim_tables_ts.go'),
		path.resolve(__dirname, 'tools/database/gen_rounds_constants_ts.go'),
		path.resolve(__dirname, 'sim/core/proto/api.pb.go'),
	];

	return {
		...baseConfig,
		plugins: [
			// Fast Refresh only: on vite 8 this plugin carries no transform of its own, it turns on
			// `oxc.jsx.refresh` for `serve` and lets rolldown's native refresh wrapper instrument the
			// modules. The `oxc` block below still states the transform for both commands.
			react(),
			tailwindcss(),
			i18nextLoader({ namespaceResolution: 'basename', paths: ['assets/locales'] }),
			watchAndRun([
				{
					name: 'Generate TypeScript from Go',
					watch: watchedBackendFiles,
					watchKind: ['ready', 'change'],
					run: 'go run ./tools/database/gen_db -gen=go-to-ts',
					delay: 0,
					logs: ['trigger', 'end'],
				},
			]),
			serveExternalAssets(),
			// The commit of this build, which open pages compare with their own (ui/app/new_build.tsx).
			{
				name: 'build-version',
				apply: 'build',
				generateBundle() {
					this.emitFile({ type: 'asset', fileName: 'version.json', source: JSON.stringify({ commit: buildInfo.commit }) });
				},
			},
			specPages(BASE_PATH),
			simlPlugin(),
			// The checker holds more memory than the rest of the dev server; `TYPECHECK=0 npm start` leaves it out.
			process.env.TYPECHECK !== '0' &&
				checker({
					root: BASE_PATH,
					typescript: { root: __dirname, tsconfigPath: 'tsconfig.json' },
					// Type-checking during build is redundant: the makefile runs `tsc --noEmit` right before `vite build`.
					enableBuild: false,
				}),
			// The maps go to Sentry and never into the output.
			!!sentryAuthToken &&
				import('@sentry/vite-plugin').then(({ sentryVitePlugin }) =>
					sentryVitePlugin({
						org: 'wowsims',
						project: 'wowsims',
						authToken: sentryAuthToken,
						// ui/tracking/sentry_init.ts names the release itself.
						release: { name: buildInfo.commit, inject: false },
						sourcemaps: { delete: true },
						telemetry: false,
					}),
				),
		],
		// GitHub Actions sets GITHUB_REPOSITORY in every job, so the issue links point at whichever
		// repository built this page. A fork's build files its issues on the fork. VITE_BUILD_INFO is the
		// release the landing page and the spec pages' sidebar show (tools/vite/build_info.mts).
		define: {
			'import.meta.env.VITE_GITHUB_REPOSITORY': JSON.stringify(process.env.GITHUB_REPOSITORY ?? ''),
			// The deployed Armory Worker (workers/armory), from the repository variable of that name. Empty hides the import.
			'import.meta.env.VITE_ARMORY_API_URL': JSON.stringify(process.env.ARMORY_API_URL ?? ''),
			'import.meta.env.VITE_BUILD_INFO': JSON.stringify(buildInfo),
		},
		oxc: {
			jsx: {
				runtime: 'automatic',
				importSource: 'react',
			},
		},
		build: {
			...baseConfig.build,
			...(sentryAuthToken && { sourcemap: 'hidden' as const }),
			rollupOptions: {
				// The per-spec pages are added by the specPages plugin.
				input: {
					'ui/index.html': path.resolve(BASE_PATH, 'index.html'),
					// The single spec page. `specPages` copies the processed result to
					// `<class>/<spec>/index.html` and drops this path from the bundle; the key only
					// names the page's js/css ([name] in the *FileNames below), not its html output.
					spec_entry: path.resolve(BASE_PATH, SPEC_PAGE_TEMPLATE),
				},
				output: {
					assetFileNames: () => 'bundle/[name]-[hash].style.css',
					entryFileNames: () => 'bundle/[name]-[hash].entry.js',
					chunkFileNames: () => 'bundle/[name]-[hash].chunk.js',
				},
			},
			server: {
				origin: 'http://localhost:3000',
				// Adding custom middleware to serve 'dist' directory in development
			},
		},
	};
});
