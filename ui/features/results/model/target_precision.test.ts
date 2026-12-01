import i18n from '@i18n/config';
import type { SimResult } from '@sim/proto/sim_result';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import english from '../../../../assets/locales/en/translation.json';
import { runningPrecisionLine, targetPrecisionLine } from './target_precision';

const run = (errorPct: number, targetErrorPct?: number) =>
	({
		request: { simOptions: targetErrorPct === undefined ? {} : { precision: { targetErrorPct } } },
		result: { errorPct, iterationsDone: 8400 },
	}) as unknown as SimResult;

describe('targetPrecisionLine', () => {
	beforeAll(() => i18n.addResourceBundle('en', 'translation', english, true, true));
	afterAll(() => i18n.removeResourceBundle('en', 'translation'));

	it('reads the ± and the iterations of a Target ± run that reached its target', () => {
		expect(targetPrecisionLine(run(0.2, 0.2))).toBe('±0.20% · 8,400 iterations');
	});

	it('marks a run the cap ended above its target', () => {
		expect(targetPrecisionLine(run(0.35, 0.2))).toBe('±0.35% · cap reached · 8,400 iterations');
	});

	it('reads a run with no spread as reaching its target', () => {
		expect(targetPrecisionLine(run(0, 0.2))).toBe('±0.00% · 8,400 iterations');
	});

	it('reads nothing for a fixed count', () => {
		expect(targetPrecisionLine(run(0.2))).toBeUndefined();
	});
});

describe('runningPrecisionLine', () => {
	beforeAll(() => i18n.addResourceBundle('en', 'translation', english, true, true));
	afterAll(() => i18n.removeResourceBundle('en', 'translation'));
	const line = (precisionError: number, precisionTarget: number, unit?: string) => runningPrecisionLine({ precisionError, precisionTarget }, unit);

	it('reads the ± and the target at the decimals the target was entered with, two to four', () => {
		expect(line(0.3125, 0.2)).toBe('±0.31% → 0.20%');
		expect(line(1.234, 1, 'DPS')).toBe('±1.23 → 1.00 DPS');
		expect(line(0.0141, 0.0125, 'EP')).toBe('±0.0141 → 0.0125 EP');
		expect(line(0.00512, 0.004, 'EP')).toBe('±0.005 → 0.004 EP');
	});

	it('reads the target alone before a ±, and nothing without a target', () => {
		expect(line(0, 0.004, 'EP')).toBe('→ 0.004 EP');
		expect(line(0, 0.2)).toBe('→ 0.20%');
		expect(line(0.3, 0)).toBeUndefined();
	});

	it('reads the count beside the target before a ±, for a run that gives one', () => {
		expect(runningPrecisionLine({ precisionError: 0, precisionTarget: 0.2 }, undefined, 1340)).toBe('1,340 iterations → 0.20%');
		expect(runningPrecisionLine({ precisionError: 0.3125, precisionTarget: 0.2 }, undefined, 1340)).toBe('±0.31% → 0.20%');
	});
});
