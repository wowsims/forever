import { PrecisionMetric } from '@generated/proto/api';

import type { Sim } from '../sim';
import type { StatSweepMetric } from '../state/sim_store';

export interface DisplayMetrics {
	damage: boolean;
	threat: boolean;
	healing: boolean;
}

/** The three metric columns the results tables and the shell root agree on. A tank's healing shows whenever its threat metrics do. */
export const displayMetricsOf = (sim: Sim): DisplayMetrics => ({
	damage: sim.getShowDamageMetrics(),
	healing: sim.getShowHealingMetrics() || (sim.getShowThreatMetrics() && !!sim.raid.getPlayer(0)?.playerSpec.isTankSpec),
	threat: sim.getShowThreatMetrics(),
});

export const PRECISION_METRICS: Record<StatSweepMetric, PrecisionMetric> = {
	dps: PrecisionMetric.PrecisionMetricDps,
	hps: PrecisionMetric.PrecisionMetricHps,
	tps: PrecisionMetric.PrecisionMetricTps,
	dtps: PrecisionMetric.PrecisionMetricDtps,
	tmi: PrecisionMetric.PrecisionMetricTmi,
};

/** A metric a batch's rows show: one of a player's, `cod` for the chance of death, or the Score of several. */
export type RankingMetric = StatSweepMetric | 'cod' | 'score';

export const RANKING_METRICS: Record<RankingMetric, PrecisionMetric> = {
	...PRECISION_METRICS,
	cod: PrecisionMetric.PrecisionMetricChanceOfDeath,
	score: PrecisionMetric.PrecisionMetricScore,
};

/** The metric's key in `RANKING_METRICS`, DPS for one it does not name. */
export const metricKeyOf = (metric: PrecisionMetric): RankingMetric =>
	(Object.keys(RANKING_METRICS) as RankingMetric[]).find(key => RANKING_METRICS[key] === metric) ?? 'dps';
