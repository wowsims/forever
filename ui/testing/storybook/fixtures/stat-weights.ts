import { EpMetric, EpMetricStatus, EpPlan, EpStatState, StatWeightsCalcRequest, StatWeightsResult } from '@generated/proto/api';
import { Stat } from '@generated/proto/common';
import type { DisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import { UnitStat } from '@sim/proto/stats';

import type { EpColumn, EpReferencePick } from '../../../features/stat-weights/components/EpWeightsDialog/types';
import { buildMetricColumns } from '../../../features/stat-weights/components/EpWeightsDialog/utils';
import { EP_METRICS, shownEpMetrics } from '../../../features/stat-weights/model/ep_plan';
import { currentEpColumn, metricColumns } from '../../../features/stat-weights/model/stats_table';

const STATS = [Stat.StatStrength, Stat.StatAgility, Stat.StatAttackPower, Stat.StatCritRating];
export const STAT_WEIGHT_STATS = STATS.map(stat => UnitStat.fromStat(stat));

export const STAT_WEIGHTS_PLAN = EpPlan.create({
	stats: STATS,
	metrics: EP_METRICS.map(({ metric }) => ({ metric, reference: Stat.StatStrength })),
});

const meleeWeight = (stat: UnitStat, metric: EpMetric) => {
	const weight = [2.4, 1.9, 1, 3.1][STAT_WEIGHT_STATS.findIndex(entry => entry.equals(stat))] ?? 0;
	return metric === EpMetric.EpMetricDps ? weight : weight * 0.5;
};

export const unitStatIndex = (stat: UnitStat) => UnitStat.getAll().findIndex(entry => entry.equals(stat));

export interface StatWeightsRun {
	plan?: EpPlan;
	weightOf?: (stat: UnitStat, metric: EpMetric) => number;
	droppedMetrics?: EpMetric[];
}

/** The plan's result as the sim computes it from these weights. Each ± is 5% of its value. */
export const makeStatWeightsResult = ({ plan = STAT_WEIGHTS_PLAN, weightOf = meleeWeight, droppedMetrics = [] }: StatWeightsRun = {}): StatWeightsResult => {
	const stats = [...plan.stats.map(stat => UnitStat.fromStat(stat)), ...plan.pseudoStats.map(pseudoStat => UnitStat.fromPseudoStat(pseudoStat))];
	const statusOf = (metric: EpMetric, reference: Stat) => {
		if (droppedMetrics.includes(metric)) return EpMetricStatus.EpMetricStatusDropped;
		if (!plan.stats.includes(reference)) return EpMetricStatus.EpMetricStatusReferenceNotWeighed;
		return weightOf(UnitStat.fromStat(reference), metric) === 0
			? EpMetricStatus.EpMetricStatusReferenceWeighsNothing
			: EpMetricStatus.EpMetricStatusMeasured;
	};
	return StatWeightsResult.create({
		plan,
		stats: stats.map(stat => ({
			unitStat: unitStatIndex(stat),
			state: EpStatState.EpStatStateMeasured,
			samples: 1000,
			stepBelow: -10,
			stepAbove: 10,
		})),
		metrics: plan.metrics.map(({ metric, reference, targeted }) => {
			const status = statusOf(metric, reference);
			const referenceWeight = weightOf(UnitStat.fromStat(reference), metric);
			return {
				metric,
				reference,
				targeted,
				status,
				values: stats.map(stat => {
					const weight = weightOf(stat, metric);
					const ep = status === EpMetricStatus.EpMetricStatusMeasured ? weight / referenceWeight : 0;
					return { weight, weightCi: Math.abs(weight) * 0.05, ep, epCi: Math.abs(ep) * 0.05 };
				}),
			};
		}),
		measurement: StatWeightsCalcRequest.create({ plan, droppedMetrics }),
	});
};

const REFERENCE_CHOICES = [
	{ stat: Stat.StatStrength, name: 'Strength' },
	{ stat: Stat.StatAgility, name: 'Agility' },
	{ stat: Stat.StatArmor, name: 'Armor' },
];

// Every metric divides by Strength, as in STAT_WEIGHTS_PLAN.
export const STORY_REFERENCE_PICK: EpReferencePick = {
	stat: Stat.StatStrength,
	heading: 'DPS EP and TPS EP per…',
	choices: REFERENCE_CHOICES,
	onPick: () => {},
};

export const makeEpColumns = (
	displayMetrics: DisplayMetrics = { damage: true, healing: false, threat: false },
	result: StatWeightsResult | null = makeStatWeightsResult(),
): EpColumn[] => [
	...buildMetricColumns(
		metricColumns(shownEpMetrics(displayMetrics, true)),
		result?.plan ?? STAT_WEIGHTS_PLAN,
		result,
		() => {},
		() => ({ label: 'per Strength', pick: STORY_REFERENCE_PICK }),
	),
	{ ...currentEpColumn(), id: 'current-ep', onCopy: () => {} },
];
