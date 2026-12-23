import { captureException, reactErrorHandler } from '@sentry/react';
import type { RootOptions } from 'react-dom/client';

/** Where this page was deployed: CI builds `production`, `preview` and `native`, the page inside the downloaded binary. */
export const ENVIRONMENT: string = import.meta.env.VITE_SENTRY_ENVIRONMENT || 'development';

export const IS_NATIVE = ENVIRONMENT === 'native';

/** Reports what React catches. A root with handlers of its own drops React's, so each one then does what React's does. */
export const REACT_ROOT_OPTIONS: RootOptions = {
	onUncaughtError: reactErrorHandler(error => reportError(error)),
	onCaughtError: reactErrorHandler(error => console.error(error)),
	onRecoverableError: reactErrorHandler(error => reportError(error)),
};

/**
 * Reports a file that failed to load and left its part of the page out. Sentry's inbound filter drops an event with the
 * browser's own message for that, so the message goes beside the error.
 */
export const reportMissingPageFile = (error: unknown) => {
	if (IS_NATIVE) return;
	captureException(new Error('A page file is missing'), { extra: { reason: String(error) } });
};

// The function a recovered panic came from, in the stack trace the sim appends to its message.
const PANICKED_IN = /\npanic\([\s\S]*?\n(github\.com\/wowsims\/forever\/[^\n]+)\(/;

// Each unknown item is the same crash.
const UNKNOWN_ITEM = /^(No item with id): \d+/;

// A crashed worker's request and session have random ids.
const RANDOM_ID = /(?:Worker \d+ |[a-zA-Z]+-[0-9a-f]{4,}[\w-]*)/g;

/** Reports a sim's crash. In the binary its server reports it instead. */
export const reportSimError = (error: Error, rngSeed: number) => {
	if (IS_NATIVE) return;
	// Every sim crash is thrown from the same few lines here, so the message groups them, as SimError in
	// sim/errorreport/errorreport.go does.
	const fingerprint = ['sim', error.message.split('\n')[0].replace(UNKNOWN_ITEM, '$1').replace(RANDOM_ID, '')];
	const panickedIn = PANICKED_IN.exec(error.message)?.[1];
	if (panickedIn) fingerprint.push(panickedIn);
	captureException(error, { tags: { component: 'sim' }, contexts: { sim: { rngSeed } }, fingerprint });
};
