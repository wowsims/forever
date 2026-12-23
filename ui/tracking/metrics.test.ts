import { type BrowserOptions, flush, init } from '@sentry/react';
import { beforeAll, beforeEach, expect, it, vi } from 'vitest';

import { trackSimOutcome } from './utils';

let sent: Parameters<NonNullable<BrowserOptions['beforeSendMetric']>>[0][] = [];

beforeAll(() => {
	vi.stubGlobal('gtag', () => {});
	init({
		dsn: 'https://key@example.com/1',
		transport: () => ({ send: async () => ({}), flush: async () => true }),
		beforeSendMetric: metric => {
			sent.push(metric);
			return metric;
		},
	});
});

beforeEach(() => {
	sent = [];
});

it.each([
	['simulate', 'complete', 'simulate', 'complete'],
	['simulate', 'batch_cancel', 'batch', 'cancel'],
	['stat_weights', 'error', 'stat_weights', 'error'],
])('a %s run that ends with %s is a %s run with the outcome %s', async (category, label, kind, outcome) => {
	trackSimOutcome(category, label, Date.now() - 1500);
	await flush();
	expect(sent).toHaveLength(1);
	expect(sent[0]).toMatchObject({ name: 'sim.duration', unit: 'millisecond', attributes: { kind, outcome } });
	expect(sent[0].value).toBeGreaterThanOrEqual(1500);
});
