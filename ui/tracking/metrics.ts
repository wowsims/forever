import { metrics } from '@sentry/react';

/** How long each database file took to arrive. `cached` is a file the browser had, which it still asks the site about. */
export const watchDatabaseDownloads = () => {
	new PerformanceObserver(list => {
		for (const { name, duration, transferSize, encodedBodySize, responseStatus } of list.getEntries() as PerformanceResourceTiming[]) {
			const file = /\/assets\/database\/([^?#]+)/.exec(name)?.[1];
			// A failed request has an entry too. Not every browser states the status.
			if (file && encodedBodySize > 0 && !(responseStatus >= 400))
				metrics.distribution('database.download', duration, { unit: 'millisecond', attributes: { file, cached: transferSize < encodedBodySize } });
		}
	}).observe({ type: 'resource', buffered: true });
};

/** The item database is ready to use, counted from the start of the page load. */
export const reportDatabaseReady = () => metrics.distribution('database.ready', performance.now(), { unit: 'millisecond' });

export const reportRunDuration = (kind: string, outcome: string, ms: number) =>
	metrics.distribution('sim.duration', ms, { unit: 'millisecond', attributes: { kind, outcome } });

/** In iterations per second. A Target ± run picks its iterations, so its duration alone does not tell a slow sim. */
export const reportSimSpeed = (iterations: number, ms: number) => metrics.distribution('sim.speed', iterations / (ms / 1000));

export const countSimCrash = () => metrics.count('sim.crash');

/** A request that a crash ended and that a second worker then answered. */
export const countSimRerun = (request: string) => metrics.count('sim.rerun', 1, { attributes: { request } });
