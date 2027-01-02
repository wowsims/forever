import { describe, expect, it } from 'vitest';

import { gainPct } from './display_metrics';

describe('gainPct', () => {
	it('reads a gain in percent of the baseline, and as 0% over a baseline of 0', () => {
		expect([gainPct(15, 750), gainPct(15, 0), gainPct(0, 0)]).toEqual([2, 0, 0]);
	});

	it('keeps the gain’s sign over a negative baseline, as TMI can read', () => {
		expect([gainPct(-5, -50), gainPct(5, -50)]).toEqual([-10, 10]);
	});
});
