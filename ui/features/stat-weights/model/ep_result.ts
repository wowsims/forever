import { type EpMetric, type EpMetricResult, EpMetricStatus, type EpStatResult, type EpValue, type StatWeightsResult } from '@generated/proto/api';
import { type Stats, UnitStat } from '@sim/proto/stats';

import { EP_METRICS } from './ep_plan';

export type EpValueKind = 'ep' | 'weight';

/** A stat's value and its ±, in the stored unit. */
export interface EpEntry {
	stat: UnitStat;
	value: number;
	ci: number;
}

export interface CombinedEp {
	entries: EpEntry[];
	/** The first metric the ratios use that has no EPs: the result lacks it, or its status is not measured. The entries leave it out. */
	blockedBy?: EpMetric;
}

const UNIT_STATS = UnitStat.getAll();

const statIndex = (result: StatWeightsResult, stat: UnitStat) => {
	const index = UNIT_STATS.findIndex(entry => entry.equals(stat));
	return result.stats.findIndex(({ unitStat }) => unitStat === index);
};

export const epMetricResult = (result: StatWeightsResult, metric: EpMetric): EpMetricResult | undefined =>
	result.metrics.find(entry => entry.metric === metric);

export const epStatResult = (result: StatWeightsResult, stat: UnitStat): EpStatResult | undefined => result.stats[statIndex(result, stat)];

export const epValueOf = (result: StatWeightsResult, metric: EpMetric, stat: UnitStat): EpValue | undefined =>
	epMetricResult(result, metric)?.values[statIndex(result, stat)];

const weightedSum = (result: StatWeightsResult, parts: ReadonlyArray<{ ratio: number; values: EpValue[] }>, kind: EpValueKind): EpEntry[] =>
	result.stats.map(({ unitStat }, index) => {
		const entry = { stat: UNIT_STATS[unitStat], value: 0, ci: 0 };
		for (const { ratio, values } of parts) {
			const { ep, epCi, weight, weightCi } = values[index];
			entry.value += ratio * (kind === 'ep' ? ep : weight);
			entry.ci += Math.abs(ratio) * (kind === 'ep' ? epCi : weightCi);
		}
		return entry;
	});

export const columnEntries = (result: StatWeightsResult, metric: EpMetric, kind: EpValueKind): EpEntry[] => {
	const measured = epMetricResult(result, metric);
	return measured ? weightedSum(result, [{ ratio: 1, values: measured.values }], kind) : [];
};

/** A metric's weights combine whatever the status of its EPs. */
export const combineEp = (result: StatWeightsResult, epRatios: readonly number[], kind: EpValueKind): CombinedEp => {
	const used = EP_METRICS.filter(({ metric }) => epRatios[metric]).map(({ metric }) => ({ metric, measured: epMetricResult(result, metric) }));
	const isBlocked = ({ measured }: (typeof used)[number]) => !measured || (kind === 'ep' && measured.status !== EpMetricStatus.EpMetricStatusMeasured);
	return {
		entries: weightedSum(
			result,
			used.flatMap(({ metric, measured }) => (measured ? [{ ratio: epRatios[metric], values: measured.values }] : [])),
			kind,
		),
		blockedBy: used.find(isBlocked)?.metric,
	};
};

const shownCi = ({ stat, ci }: EpEntry) => stat.storedEpToShown(ci);

/** The entry with the widest ± as the table shows it, so per 1% for a percent stat. */
export const widestEntry = (entries: readonly EpEntry[]): EpEntry | undefined =>
	entries.reduce<EpEntry | undefined>((widest, entry) => (widest && shownCi(widest) >= shownCi(entry) ? widest : entry), undefined);

export const withEpEntries = (weights: Stats, entries: readonly EpEntry[]): Stats =>
	entries.reduce((merged, { stat, value }) => merged.withUnitStat(stat, value), weights);
