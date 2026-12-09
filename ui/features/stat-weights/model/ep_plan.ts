import { EpMetric, EpPlan, EpPlanMetric, StatWeightsTarget } from '@generated/proto/api';
import { Stat } from '@generated/proto/common';
import type { DisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import type { PrecisionSettings } from '@sim/settings/precision';
import type { EpReferenceGroup, EpReferenceStats } from '@sim/settings/stat_weight_settings';
import type { IndividualSimUIConfig } from '@sim/spec_config';

import type { ExcludedStats } from './ep_math';
import type { EpStatSet } from './ep_unit_stats';

export interface EpMetricInfo {
	metric: EpMetric;
	group: keyof DisplayMetrics;
	reference: EpReferenceGroup;
	targetable: boolean;
	columnKey: string;
	nameKey: string;
}

/** In EpMetric order, so a metric is its own index here as it is in the EP ratios. */
export const EP_METRICS: readonly EpMetricInfo[] = [
	{
		metric: EpMetric.EpMetricDps,
		group: 'damage',
		reference: 'damage',
		targetable: true,
		columnKey: 'dps',
		nameKey: 'sidebar.results.metrics.dps.label',
	},
	{
		metric: EpMetric.EpMetricHps,
		group: 'healing',
		reference: 'healing',
		targetable: true,
		columnKey: 'hps',
		nameKey: 'sidebar.results.metrics.hps.label',
	},
	{
		metric: EpMetric.EpMetricTps,
		group: 'threat',
		reference: 'damage',
		targetable: true,
		columnKey: 'tps',
		nameKey: 'sidebar.results.metrics.tps.label',
	},
	{
		metric: EpMetric.EpMetricDtps,
		group: 'threat',
		reference: 'mitigation',
		targetable: false,
		columnKey: 'dtps',
		nameKey: 'sidebar.results.metrics.dtps.label',
	},
	{
		metric: EpMetric.EpMetricTmi,
		group: 'threat',
		reference: 'mitigation',
		targetable: false,
		columnKey: 'tmi',
		nameKey: 'sidebar.results.metrics.tmi.label',
	},
	{
		metric: EpMetric.EpMetricDeath,
		group: 'threat',
		reference: 'mitigation',
		targetable: false,
		columnKey: 'death',
		nameKey: 'sidebar.results.metrics.cod.label',
	},
];

type EpStatConfig = Pick<IndividualSimUIConfig<any>, 'epStats' | 'epReferenceStat' | 'dpsRefStat' | 'tankRefStat'>;

/** The metrics the dialog weighs: it weighs healing only for a healing spec, while the results still show a tank's healing. */
export const shownEpMetrics = (shown: DisplayMetrics, isHealingSpec: boolean): EpMetricInfo[] =>
	EP_METRICS.filter(({ group }) => shown[group] && (group !== 'healing' || isHealingSpec));

export const epReferences = (
	{ epReferenceStat, dpsRefStat, tankRefStat }: Omit<EpStatConfig, 'epStats'>,
	picks: Partial<EpReferenceStats> = {},
): Record<EpReferenceGroup, Stat> => ({
	damage: picks.damage ?? dpsRefStat ?? epReferenceStat,
	healing: picks.healing ?? epReferenceStat,
	mitigation: picks.mitigation ?? tankRefStat ?? Stat.StatArmor,
});

const withStats = (stats: Stat[], added: Stat[]): Stat[] => [...new Set([...stats, ...added])];

export const epReferenceChoices = (config: EpStatConfig, group: EpReferenceGroup): Stat[] => withStats(config.epStats, [epReferences(config)[group]]);

/** The spec's reference stat stays weighable after another pick, so it can be picked again without a new run. */
export const weighableStats = (config: EpStatConfig, metrics: readonly EpMetricInfo[], references: Record<EpReferenceGroup, Stat>): Stat[] => {
	const specReferences = epReferences(config);
	return withStats(
		config.epStats,
		metrics.flatMap(({ reference }) => [specReferences[reference], references[reference]]),
	);
};

export interface EpPlanSources extends EpStatSet {
	metrics: readonly EpMetricInfo[];
	references: Record<EpReferenceGroup, Stat>;
	excluded: ExcludedStats;
	precision: PrecisionSettings;
}

/** A reference stat is weighed whatever the saved exclusions say. */
export const buildEpPlan = ({ metrics, references, epStats, epPseudoStats, excluded, precision }: EpPlanSources): EpPlan => {
	const hasTarget = precision.precisionMode === 'target';
	const planMetrics = metrics.map(({ metric, reference, targetable }) =>
		EpPlanMetric.create({ metric, reference: references[reference], targeted: hasTarget && targetable }),
	);
	return EpPlan.create({
		stats: epStats.filter(stat => !excluded.excludedStats.includes(stat) || planMetrics.some(({ reference }) => reference === stat)),
		pseudoStats: epPseudoStats.filter(pseudoStat => !excluded.excludedPseudoStats.includes(pseudoStat)),
		metrics: planMetrics,
		target: hasTarget ? StatWeightsTarget.create({ epCi: precision.target, maxIterationMultiplier: precision.maxIterationMultiplier }) : undefined,
	});
};
