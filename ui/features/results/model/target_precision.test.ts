import i18n from '@i18n/config';
import type { SimResult } from '@sim/proto/sim_result';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import english from '../../../../assets/locales/en/translation.json';
import { targetPrecisionLine } from './target_precision';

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
