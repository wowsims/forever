import { PrecisionMetric } from '@generated/proto/api';
import { describe, expect, it } from 'vitest';

import { gainPct } from './display_metrics';

describe('gainPct', () => {
	const { PrecisionMetricTps: TPS, PrecisionMetricTmi: TMI, PrecisionMetricCod: DEATH } = PrecisionMetric;

	it('reads a gain in percent of the baseline, and as 0% over a baseline of 0', () => {
		expect([gainPct(15, 750, TPS), gainPct(15, 0, TPS), gainPct(0, 0, TPS)]).toEqual([2, 0, 0]);
	});

	it('keeps a change of TMI and of the chance of death in points, over a negative baseline and one of 0 too', () => {
		expect([gainPct(-5, -50, TMI), gainPct(-12, 42, DEATH), gainPct(3, 0, DEATH)]).toEqual([-5, -12, 3]);
	});
});
