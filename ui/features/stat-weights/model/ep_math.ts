import { StatWeightsResult, StatWeightsTargetMetric, StatWeightValues } from '@generated/proto/api';
import { PseudoStat, Stat, UnitStats } from '@generated/proto/common';
import { Stats, UnitStat } from '@sim/proto/stats';
import type { PrecisionSettings } from '@sim/settings/precision';
import type { StatWeightsOptions } from '@sim/sim';

import { EP_UNIT_STATS, type EpStatSet } from './ep_unit_stats';

export type EpRefStats = {
	dps: Stat | undefined;
	heal: Stat | undefined;
	tank: Stat | undefined;
};

/** The metrics stat weights measure, in `epRatios` order. */
export const EP_METRICS = [
	{ field: 'dps', metric: 'damage', label: 'dps', refStat: 'dps' },
	{ field: 'hps', metric: 'healing', label: 'hps', refStat: 'heal' },
	{ field: 'tps', metric: 'threat', label: 'tps', refStat: 'dps' },
	{ field: 'dtps', metric: 'threat', label: 'dtps', refStat: 'tank' },
	{ field: 'tmi', metric: 'threat', label: 'tmi', refStat: 'tank' },
	{ field: 'pDeath', metric: 'threat', label: 'death', refStat: 'tank' },
] as const;

export type ExcludedStats = {
	excludedStats: Stat[];
	excludedPseudoStats: PseudoStat[];
};

const normaliseEpValue = (refStat: Stat, values: StatWeightValues) => {
	const refUnitStat = UnitStat.fromStat(refStat);
	const refWeight = refUnitStat.getProtoValue(values.weights!);
	EP_UNIT_STATS.forEach(stat => {
		const value = stat.getProtoValue(values.weights!);
		stat.setProtoValue(values.epValues!, refWeight === 0 ? 0 : value / refWeight);

		const valueStdev = stat.getProtoValue(values.weightsStdev!);
		stat.setProtoValue(values.epValuesStdev!, refWeight === 0 ? 0 : valueStdev / Math.abs(refWeight));
	});
};

export const calculateEp = (weights: StatWeightsResult, refStats: EpRefStats): StatWeightsResult => {
	const result = StatWeightsResult.clone(weights);
	// A metric the run dropped keeps the EPs of 0 the sim gave it.
	const measured = (metric: StatWeightsTargetMetric) => !result.droppedMetrics.includes(metric);

	if (refStats.dps !== undefined) {
		if (measured(StatWeightsTargetMetric.StatWeightsTargetMetricDps)) normaliseEpValue(refStats.dps, result.dps!);
		if (measured(StatWeightsTargetMetric.StatWeightsTargetMetricTps)) normaliseEpValue(refStats.dps, result.tps!);
	}
	if (refStats.heal !== undefined && measured(StatWeightsTargetMetric.StatWeightsTargetMetricHps)) {
		normaliseEpValue(refStats.heal, result.hps!);
	}
	if (refStats.tank !== undefined) {
		normaliseEpValue(refStats.tank, result.dtps!);
		normaliseEpValue(refStats.tank, result.tmi!);
		normaliseEpValue(refStats.tank, result.pDeath!);
	}
	return result;
};

const emptyStatWeightValues = () => ({
	weights: new Stats().toProto(),
	weightsStdev: new Stats().toProto(),
	epValues: new Stats().toProto(),
	epValuesStdev: new Stats().toProto(),
});

export const emptyStatWeightsResult = (): StatWeightsResult =>
	StatWeightsResult.create({
		dps: emptyStatWeightValues(),
		hps: emptyStatWeightValues(),
		tps: emptyStatWeightValues(),
		dtps: emptyStatWeightValues(),
		tmi: emptyStatWeightValues(),
		pDeath: emptyStatWeightValues(),
	});

const combineScaled = (results: StatWeightsResult, epRatios: number[], select: (values: StatWeightValues) => UnitStats | undefined): Stats =>
	EP_METRICS.map(({ field }, index) => Stats.fromProto(select(results[field]!)).scale(epRatios[index])).reduce((total, scaled) => total.add(scaled));

export const combineScaledEpValues = (results: StatWeightsResult, epRatios: number[]): Stats => combineScaled(results, epRatios, values => values.epValues);

export const combineScaledWeights = (results: StatWeightsResult, epRatios: number[]): Stats => combineScaled(results, epRatios, values => values.weights);

type EpTargetMetrics = { damage: boolean; healing: boolean; threat: boolean };

const targetMetrics = (displayMetrics: EpTargetMetrics): StatWeightsTargetMetric[] => [
	...(displayMetrics.damage ? [StatWeightsTargetMetric.StatWeightsTargetMetricDps] : []),
	...(displayMetrics.healing ? [StatWeightsTargetMetric.StatWeightsTargetMetricHps] : []),
	...(displayMetrics.threat ? [StatWeightsTargetMetric.StatWeightsTargetMetricTps] : []),
];

// An iteration count of 0 leaves the sim's own setting in charge. A target starts every stat at 1,000 iterations
// whatever the count, and applies to the shown metrics' EP. With none shown, the sim targets DPS EP alone.
export const precisionRunOptions = (
	{ precisionMode, iterations, target, maxIterationMultiplier }: PrecisionSettings,
	displayMetrics: EpTargetMetrics,
): StatWeightsOptions =>
	precisionMode === 'target'
		? { targetEpCi: target, maxIterationMultiplier, targetMetrics: targetMetrics(displayMetrics) }
		: { iterations: iterations || undefined };

export const epWeightsWithoutExcluded = (newWeights: Stats, oldWeights: Stats, { excludedStats, excludedPseudoStats }: ExcludedStats): Stats => {
	let merged = newWeights;
	for (const stat of excludedStats) {
		merged = merged.withStat(stat, oldWeights.getStat(stat));
	}
	for (const pseudoStat of excludedPseudoStats) {
		merged = merged.withPseudoStat(pseudoStat, oldWeights.getPseudoStat(pseudoStat));
	}
	return merged;
};

/** The old weights, with the new weight of each stat the run weighed. */
export const withWeighedStats = (newWeights: Stats, oldWeights: Stats, { epStats, epPseudoStats }: EpStatSet): Stats =>
	[...epStats.map(UnitStat.fromStat), ...epPseudoStats.map(UnitStat.fromPseudoStat)].reduce(
		(merged, stat) => merged.withUnitStat(stat, newWeights.getUnitStat(stat)),
		oldWeights,
	);
