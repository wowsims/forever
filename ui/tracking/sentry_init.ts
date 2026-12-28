// Starts error reporting, so an entry imports it before anything else.
import { browserTracingIntegration, consoleLoggingIntegration, type ErrorEvent, init } from '@sentry/react';
import { BUILD_INFO } from '@sim/constants/build_info';
import { ARMORY_API_URL } from '@sim/constants/other';

import { watchDatabaseDownloads } from './metrics';
import { ENVIRONMENT, IS_NATIVE } from './sentry';

// Public by design: it only lets a holder send events. sim/errorreport/errorreport.go holds the same one.
const DEPLOY_DSN = 'https://dfb57ea910a417b1c3a283552dab376a@o4512644922540032.ingest.de.sentry.io/4512644938203216';

// Others host copies of the built site, whose failures are not ours to fix.
const IS_OUR_HOST = IS_NATIVE || /(^|\.)(wowsims\.com|wowsims-forever\.pages\.dev)$/.test(location.hostname);

// VITE_SENTRY_DSN replaces the target, and an empty one turns reporting off. Without it only a build CI names an
// environment for reports, so a bundle built on a developer's machine sends nothing.
const dsn: string = import.meta.env.VITE_SENTRY_DSN ?? (ENVIRONMENT !== 'development' && IS_OUR_HOST ? DEPLOY_DSN : '');

const LABELS = { component: 'ui', runtime: IS_NATIVE ? 'native' : 'web' };

// '/forever/warrior/dps/' -> 'warrior/dps', and '' on the landing page.
const PAGE = location.pathname.slice(import.meta.env.BASE_URL.length).replace(/(^|\/)(index\.html)?$/, '');

// The plan's metrics quota is too small for every page load. Crashes are rare, so each is counted.
const SENDS_METRICS = ENVIRONMENT === 'development' || Math.random() < 0.05;
const ALWAYS_SENT = ['sim.crash', 'sim.rerun'];

// One page can log without end, such as one where a script of the user's drives the sim workers.
let logsLeft = 100;

// An Armory lookup names the character in its path, which `urlQueryParams: false` leaves in.
const isArmoryUrl = (url: unknown) => !!ARMORY_API_URL && String(url).startsWith(ARMORY_API_URL);

// The sim's own word for a mistake in the setup.
const USER_ERROR = '[USER_ERROR]';

// A crypto wallet extension rejects with a plain object, which names no script. We reject with an Error.
const WALLET_ERROR = 'Object captured as promise rejection with keys: code, message';

// The scripts of extensions and injected page scripts throw on the page too. Ours are the files under the base URL, and
// the sim is wasm.
const OWN_FILES = location.origin + import.meta.env.BASE_URL;
const isOurs = (file = '') => (file.startsWith(OWN_FILES) && file.endsWith('.js')) || file.startsWith('wasm:');

// The browser's own functions, and code with no file. Safari has a name of its own for the first.
const NO_FILE = ['<anonymous>', '[native code]'];

// The host the SDK adds to the message of a failed request. We catch each request we send to another host, so an uncaught
// one is another script's, such as the analytics script behind an ad blocker. Its stack ends in the SDK's wrapper of `fetch`.
const REQUESTED_HOST = /^(?:Failed to fetch|Load failed|NetworkError when attempting to fetch resource\.) \((.+)\)$/;
const isOtherHost = (message = '') => {
	const host = REQUESTED_HOST.exec(message)?.[1];
	return !!host && host !== location.host;
};

// The innermost script threw the error: the SDK's wrapper of `setTimeout` puts a file of ours further out on any stack.
// An error without a stack stays, as nothing says whose it is.
const isForeign = ({ exception }: ErrorEvent) => {
	const uncaught = exception?.values?.filter(({ mechanism }) => mechanism?.handled === false) ?? [];
	if (uncaught.some(({ value }) => isOtherHost(value))) return true;
	const files = uncaught.flatMap(({ stacktrace }) => stacktrace?.frames ?? []).map(({ filename }) => filename);
	return files.length > 0 && !isOurs(files.filter(file => !NO_FILE.includes(file ?? '')).pop());
};

const start = (dsn: string) => {
	init({
		dsn,
		environment: ENVIRONMENT,
		release: BUILD_INFO.commit || undefined,
		// Errors carry the tags. Spans, logs and metrics carry only the attributes.
		initialScope: { tags: LABELS, attributes: { ...LABELS, page: PAGE }, contexts: { device: { processor_count: navigator.hardwareConcurrency } } },
		// A sim link holds the whole setup in the URL's hash. `urlQueryParams: false` drops the query and the hash from
		// every URL the SDK collects, for events, breadcrumbs, spans and logs.
		dataCollection: { userInfo: false, cookies: false, httpBodies: [], urlQueryParams: false },
		// The one URL that filter misses: an error with no script of its own names the page as its file.
		beforeSend: event => {
			for (const { stacktrace } of event.exception?.values ?? []) {
				for (const frame of stacktrace?.frames ?? []) frame.filename = frame.filename?.replace(/[?#].*/, '');
			}
			return isForeign(event) ? null : event;
		},
		// A native page loses its server when the user closes the sim, and each request then fails.
		ignoreErrors: [USER_ERROR, WALLET_ERROR, ...(IS_NATIVE ? [/^(Failed to fetch|NetworkError when attempting|Load failed)/] : [])],
		// `ignoreErrors` reads events only.
		beforeSendLog: log => (String(log.message).includes(USER_ERROR) || logsLeft-- <= 0 ? null : log),
		beforeSendMetric: metric => (SENDS_METRICS || ALWAYS_SENT.includes(metric.name) ? metric : null),
		beforeBreadcrumb: crumb => (isArmoryUrl(crumb.data?.url) || crumb.message?.includes(USER_ERROR) ? null : crumb),
		// The default rewrites the message of a failed fetch, which the page shows.
		enhanceFetchErrorMessages: 'report-only',
		integrations: defaults => [
			// It reports every page load.
			...defaults.filter(({ name }) => name !== 'BrowserSession'),
			browserTracingIntegration({ shouldCreateSpanForRequest: url => !isArmoryUrl(url) }),
			consoleLoggingIntegration({ levels: ['warn', 'error'] }),
		],
		tracesSampleRate: ENVIRONMENT === 'development' ? 1 : 0.1,
		// Unset, every same-origin request gets trace headers.
		tracePropagationTargets: [],
	});
	watchDatabaseDownloads();
};

// The user turns the binary's reporting off with DO_NOT_TRACK or SENTRY_DSN, which only its server can read, so the
// page asks before it sends anything.
const startNative = async () => {
	const response = await fetch('/version');
	const { sentryDsn } = await response.json();
	if (sentryDsn) start(sentryDsn);
};

if (dsn) {
	if (IS_NATIVE) startNative().catch(() => {});
	else start(dsn);
}
