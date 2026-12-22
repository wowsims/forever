// Starts error reporting, so an entry imports it before anything else.
import { browserTracingIntegration, consoleLoggingIntegration, init } from '@sentry/react';
import { BUILD_INFO } from '@sim/constants/build_info';

import { ENVIRONMENT, IS_NATIVE } from './sentry';

// Public by design: it only lets a holder send events. sim/errorreport/errorreport.go holds the same one.
const DEPLOY_DSN = 'https://dfb57ea910a417b1c3a283552dab376a@o4512644922540032.ingest.de.sentry.io/4512644938203216';

// VITE_SENTRY_DSN replaces the target, and an empty one turns reporting off. Without it only a build CI names an
// environment for reports, so a bundle built on a developer's machine sends nothing.
const dsn: string = import.meta.env.VITE_SENTRY_DSN ?? (import.meta.env.PROD && ENVIRONMENT !== 'development' ? DEPLOY_DSN : '');

const start = (dsn: string) =>
	init({
		dsn,
		environment: ENVIRONMENT,
		release: BUILD_INFO.commit || undefined,
		// Errors carry the tags. Spans and logs carry only the attributes.
		initialScope: {
			tags: { component: 'ui', runtime: IS_NATIVE ? 'native' : 'web' },
			attributes: { component: 'ui', runtime: IS_NATIVE ? 'native' : 'web' },
		},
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
		// The sim's own word for a mistake in the setup.
		ignoreErrors: ['[USER_ERROR]'],
		// The default rewrites the message of a failed fetch, which the page shows.
		enhanceFetchErrorMessages: 'report-only',
		integrations: [browserTracingIntegration(), consoleLoggingIntegration({ levels: ['warn', 'error'] })],
		tracesSampleRate: ENVIRONMENT === 'development' ? 1 : 0.1,
		// No request gets trace headers: nothing the page calls continues a trace.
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
