import { EpMetric, EpPlan } from '@generated/proto/api';
import { PseudoStat, Stat } from '@generated/proto/common';
import { Stats, UnitStat } from '@sim/proto/stats';
import { makeStatWeightsResult } from '@testing/storybook/fixtures/stat-weights';
import { describe, expect, it } from 'vitest';

import { columnEntries, combineEp, epMetricResult, epStatResult, epValueOf, widestEntry, withEpEntries } from './ep_result';

const { EpMetricDps: DPS, EpMetricHps: HPS, EpMetricTps: TPS } = EpMetric;
const STRENGTH = UnitStat.fromStat(Stat.StatStrength);
const AGILITY = UnitStat.fromStat(Stat.StatAgility);
const STAMINA = UnitStat.fromStat(Stat.StatStamina);
const MAIN_HAND_DPS = UnitStat.fromPseudoStat(PseudoStat.PseudoStatMainHandDps);

// Strength weighs 2 DPS and 4 HPS, Agility 1 of each, main hand DPS 6 of each. The run did not weigh TPS.
const result = (droppedMetrics: EpMetric[] = []) =>
	makeStatWeightsResult({
		plan: EpPlan.create({
			stats: [Stat.StatStrength, Stat.StatAgility],
			pseudoStats: [PseudoStat.PseudoStatMainHandDps],
			metrics: [DPS, HPS].map(metric => ({ metric, reference: Stat.StatStrength })),
		}),
		weightOf: (stat, metric) => (stat.equals(STRENGTH) ? (metric === DPS ? 2 : 4) : stat.equals(AGILITY) ? 1 : 6),
		droppedMetrics,
	});

const valuesOf = (entries: ReturnType<typeof columnEntries>) => entries.map(({ stat, value }) => [stat.getKey(), value]);
const ratios = (dps: number, hps = 0, tps = 0) => [dps, hps, tps, 0, 0, 0];

describe('reading a result', () => {
	it('finds a stat and a metric by what they are, and nothing the run did not weigh', () => {
		expect(epValueOf(result(), HPS, AGILITY)).toMatchObject({ weight: 1, ep: 0.25 });
		expect(epValueOf(result(), DPS, MAIN_HAND_DPS)).toMatchObject({ weight: 6, ep: 3 });
		expect(epValueOf(result(), DPS, STAMINA)).toBeUndefined();
		expect(epValueOf(result(), TPS, AGILITY)).toBeUndefined();
		expect(epStatResult(result(), STAMINA)).toBeUndefined();
		expect(epMetricResult(result(), TPS)).toBeUndefined();
	});

	it('gives a column an entry for each stat of the result, pseudo stats included', () => {
		expect(valuesOf(columnEntries(result(), DPS, 'ep'))).toEqual([
			['StatStrength', 1],
			['StatAgility', 0.5],
			['PseudoStatMainHandDps', 3],
		]);
		expect(valuesOf(columnEntries(result(), HPS, 'weight'))[0]).toEqual(['StatStrength', 4]);
		expect(columnEntries(result(), TPS, 'ep')).toEqual([]);
	});
});

describe('combineEp', () => {
	it('sums each metric times its ratio, and each ± times the size of the ratio', () => {
		const { entries, blockedBy } = combineEp(result(), ratios(1, -2), 'ep');

		expect(blockedBy).toBeUndefined();
		expect(entries[1].value).toBeCloseTo(0.5 - 2 * 0.25);
		expect(entries[1].ci).toBeCloseTo(0.5 * 0.05 + 2 * 0.25 * 0.05);
		expect(combineEp(result(), ratios(1, 1), 'weight').entries[0].value).toBe(6);
	});

	it('is blocked by a metric without EPs while its ratio counts, and only for EPs', () => {
		const dropped = result([DPS]);

		expect(combineEp(dropped, ratios(1, 1), 'ep').blockedBy).toBe(DPS);
		expect(combineEp(dropped, ratios(0, 1), 'ep').blockedBy).toBeUndefined();
		expect(combineEp(dropped, ratios(1, 1), 'weight').blockedBy).toBeUndefined();
	});

	it('is blocked by a metric the run did not weigh, for EPs and weights', () => {
		expect(combineEp(result(), ratios(1, 0, 1), 'ep').blockedBy).toBe(TPS);
		expect(combineEp(result(), ratios(1, 0, 1), 'weight').blockedBy).toBe(TPS);
	});
});

describe('widestEntry', () => {
	it('compares each ± as it is shown, so a rating’s per 1%', () => {
		const crit = { stat: UnitStat.fromStat(Stat.StatCritRating), value: 1, ci: 0.1 };
		const strength = { stat: STRENGTH, value: 1, ci: 0.5 };

		expect(widestEntry([strength, crit])).toBe(crit);
		expect(widestEntry([])).toBeUndefined();
	});
});

describe('withEpEntries', () => {
	it('writes the stats of the result and keeps every other weight', () => {
		const saved = Stats.fromMap({ [Stat.StatStrength]: 9, [Stat.StatStamina]: 7 }, { [PseudoStat.PseudoStatOffHandDps]: 8 });
		const written = withEpEntries(saved, columnEntries(result(), DPS, 'ep'));

		expect([STRENGTH, AGILITY, MAIN_HAND_DPS, STAMINA].map(stat => written.getUnitStat(stat))).toEqual([1, 0.5, 3, 7]);
		expect(written.getPseudoStat(PseudoStat.PseudoStatOffHandDps)).toBe(8);
	});
});
