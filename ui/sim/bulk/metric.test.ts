import { DistributionMetrics, PartyMetrics, PrecisionMetric, RaidMetrics, RaidSimResult, UnitMetrics } from '@generated/proto/api';
import { describe, expect, it } from 'vitest';

import { BULK_METRICS, bulkMetricBest, bulkMetricLead, bulkMetricLowerIsBetter, bulkRankingValues } from './metric';

const values = (value: number) => DistributionMetrics.create({ allValues: [value] });

describe('bulk ranking metric', () => {
	it('ranks DTPS and TMI lower first and the others higher first', () => {
		expect(BULK_METRICS.filter(bulkMetricLowerIsBetter)).toEqual([PrecisionMetric.PrecisionMetricDtps, PrecisionMetric.PrecisionMetricTmi]);
		expect(bulkMetricLead(PrecisionMetric.PrecisionMetricDps, 110, 100)).toBe(10);
		expect(bulkMetricLead(PrecisionMetric.PrecisionMetricDtps, 110, 100)).toBe(-10);
		expect(bulkMetricBest(PrecisionMetric.PrecisionMetricTps, [3, 9, 5])).toBe(9);
		expect(bulkMetricBest(PrecisionMetric.PrecisionMetricTmi, [3, 9, 5])).toBe(3);
		expect(bulkMetricBest(PrecisionMetric.PrecisionMetricTmi, [], 7)).toBe(7);
	});

	it("reads the raid's DPS and HPS and the first player's TPS, DTPS and TMI", () => {
		const result = RaidSimResult.create({
			raidMetrics: RaidMetrics.create({
				dps: values(1),
				hps: values(2),
				parties: [
					PartyMetrics.create({
						players: [UnitMetrics.create({ dps: values(10), hps: values(20), threat: values(3), dtps: values(4), tmi: values(5) })],
					}),
				],
			}),
		});
		expect(BULK_METRICS.map(metric => bulkRankingValues(result, metric))).toEqual([[1], [2], [3], [4], [5]]);
		expect(bulkRankingValues(RaidSimResult.create(), PrecisionMetric.PrecisionMetricTps)).toEqual([]);
	});
});
