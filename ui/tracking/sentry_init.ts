// Starts error reporting, so an entry imports it before anything else.
import { browserTracingIntegration, consoleLoggingIntegration, init } from '@sentry/react';
import { BUILD_INFO } from '@sim/constants/build_info';
import { ARMORY_API_URL } from '@sim/constants/other';

import { ENVIRONMENT, IS_NATIVE } from './sentry';

// Public by design: it only lets a holder send events. sim/errorreport/errorreport.go holds the same one.
const DEPLOY_DSN = 'https://dfb57ea910a417b1c3a283552dab376a@o4512644922540032.ingest.de.sentry.io/4512644938203216';

// VITE_SENTRY_DSN replaces the target, and an empty one turns reporting off. Without it only a build CI names an
// environment for reports, so a bundle built on a developer's machine sends nothing.
const dsn: string = import.meta.env.VITE_SENTRY_DSN ?? (ENVIRONMENT !== 'development' ? DEPLOY_DSN : '');

const LABELS = { component: 'ui', runtime: IS_NATIVE ? 'native' : 'web' };

// An Armory lookup names the character in its path, which `urlQueryParams: false` leaves in.
const isArmoryUrl = (url: unknown) => !!ARMORY_API_URL && String(url).startsWith(ARMORY_API_URL);

// The sim's own word for a mistake in the setup.
const USER_ERROR = '[USER_ERROR]';

const start = (dsn: string) =>
	init({
		dsn,
		environment: ENVIRONMENT,
		release: BUILD_INFO.commit || undefined,
		// Errors carry the tags. Spans and logs carry only the attributes.
		initialScope: { tags: LABELS, attributes: LABELS },
		// A sim link holds the whole setup in the URL's hash. `urlQueryParams: false` drops the query and the hash from
		// every URL the SDK collects, for events, breadcrumbs, spans and logs.
		dataCollection: { userInfo: false, cookies: false, httpBodies: [], urlQueryParams: false },
		// The one URL that filter misses: an error with no script of its own names the page as its file.
		beforeSend: event => {
			for (const { stacktrace } of event.exception?.values ?? []) {
				for (const frame of stacktrace?.frames ?? []) frame.filename = frame.filename?.replace(/[?#].*/, '');
			}
			return event;
		},
		// A native page loses its server when the user closes the sim, and each request then fails.
		ignoreErrors: [USER_ERROR, ...(IS_NATIVE ? [/^(Failed to fetch|NetworkError when attempting|Load failed)/] : [])],
		// `ignoreErrors` reads events only.
		beforeSendLog: log => (String(log.message).includes(USER_ERROR) ? null : log),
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
