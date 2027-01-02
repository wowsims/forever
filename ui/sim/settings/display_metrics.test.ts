import { PrecisionMetric } from '@generated/proto/api';
import { describe, expect, it } from 'vitest';

import { gainPct } from './display_metrics';

describe('gainPct', () => {
	const { PrecisionMetricTps: TPS, PrecisionMetricTmi: TMI, PrecisionMetricCod: DEATH } = PrecisionMetric;

	it('reads a gain in percent of the baseline, signed as the gain, and as 0% over a baseline of 0', () => {
		expect([gainPct(15, 750, TPS), gainPct(-12, 48, DEATH), gainPct(5, -50, TMI), gainPct(15, 0, TPS)]).toEqual([2, -25, 10, 0]);
	});

	it('reads the first deaths in points, as they have no percent over a baseline in which nobody died', () => {
		expect(gainPct(3, 0, DEATH)).toBe(3);
	});
});
