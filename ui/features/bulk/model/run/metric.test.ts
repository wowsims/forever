import { PrecisionMetric } from '@generated/proto/api';
import { describe, expect, it } from 'vitest';

import { offeredRankingMetrics, otherMetricsOf, shownRankingMetric } from './metric';

const NONE = { healing: false, threat: false, healingSpec: false, tankSpec: false, mode: 'gear' as const };

describe('offeredRankingMetrics', () => {
	it.each([
		['damage metrics shown', NONE, ['dps']],
		['healing metrics shown on a spec that does not heal', { ...NONE, healing: true }, ['dps']],
		['healing metrics shown on a healer', { ...NONE, healing: true, healingSpec: true }, ['dps', 'hps']],
		['threat metrics shown on a DPS spec', { ...NONE, threat: true }, ['dps', 'tps']],
		['threat metrics shown on a healer', { ...NONE, threat: true, healingSpec: true }, ['dps', 'tps']],
		['threat metrics shown on a tank', { ...NONE, threat: true, tankSpec: true }, ['dps', 'tps', 'dtps', 'cod', 'score']],
		['threat metrics shown on a tank in Builds', { ...NONE, threat: true, tankSpec: true, mode: 'builds' as const }, ['dps', 'tps', 'dtps', 'cod']],
		['healing and threat metrics shown on a tank', { ...NONE, healing: true, threat: true, tankSpec: true }, ['dps', 'tps', 'dtps', 'cod', 'score']],
		['no threat metrics shown on a tank', { ...NONE, tankSpec: true }, ['dps']],
	])('offers its metrics with %s', (_case, flags, offered) => {
		expect(offeredRankingMetrics(flags)).toEqual(offered);
	});
});

describe('otherMetricsOf', () => {
	it('lists the offered metrics but the ranked one, and DPS only while damage metrics show', () => {
		const { PrecisionMetricDps: DPS, PrecisionMetricTps: TPS, PrecisionMetricDtps: DTPS } = PrecisionMetric;
		expect(otherMetricsOf(DPS, ['dps', 'tps', 'dtps'], true)).toEqual([TPS, DTPS]);
		expect(otherMetricsOf(TPS, ['dps', 'tps', 'dtps'], true)).toEqual([DPS, DTPS]);
		expect(otherMetricsOf(TPS, ['dps', 'tps', 'dtps'], false)).toEqual([DTPS]);
	});

	it('never lists the Score, and lists DPS as a part of a Score whatever damage metrics show', () => {
		const { PrecisionMetricDps: DPS, PrecisionMetricTps: TPS, PrecisionMetricScore: SCORE } = PrecisionMetric;
		expect(otherMetricsOf(TPS, ['dps', 'tps', 'score'], true)).toEqual([DPS]);
		expect(otherMetricsOf(SCORE, ['dps', 'tps', 'score'], false)).toEqual([DPS, TPS]);
	});
});

describe('a metric no run ranks on', () => {
	const { PrecisionMetricDps: DPS, PrecisionMetricTmi: TMI, PrecisionMetricChanceOfDeath: DEATH, PrecisionMetricScore: SCORE } = PrecisionMetric;

	it('lists TMI before the chance of death', () => {
		expect(otherMetricsOf(DPS, ['dps', 'cod', 'score'], true)).toEqual([TMI, DEATH]);
		expect(otherMetricsOf(DEATH, ['dps', 'cod', 'score'], true)).toEqual([DPS, TMI]);
		expect(otherMetricsOf(SCORE, ['dps', 'cod', 'score'], true)).toEqual([DPS, TMI, DEATH]);
	});

	it('reads a stored TMI as DPS', () => {
		expect(shownRankingMetric(TMI, ['dps', 'cod'])).toBe('dps');
	});
});

describe('shownRankingMetric', () => {
	it('shows the stored metric while it is offered, and DPS while it is not', () => {
		expect(shownRankingMetric(PrecisionMetric.PrecisionMetricTps, ['dps', 'tps'])).toBe('tps');
		expect(shownRankingMetric(PrecisionMetric.PrecisionMetricDtps, ['dps', 'tps'])).toBe('dps');
	});
});
