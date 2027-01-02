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
	cod: PrecisionMetric.PrecisionMetricCod,
	score: PrecisionMetric.PrecisionMetricScore,
};

/** The metric's key in `RANKING_METRICS`, DPS for one it does not name. */
export const metricKeyOf = (metric: PrecisionMetric): RankingMetric =>
	(Object.keys(RANKING_METRICS) as RankingMetric[]).find(key => RANKING_METRICS[key] === metric) ?? 'dps';

/** TMI and the chance of death are in percent themselves, so a Score counts their changes in percentage points. As ScoreInPoints in sim/core/rounds/score.go. */
export const isInPoints = (metric: PrecisionMetric): boolean => metric === PrecisionMetric.PrecisionMetricTmi || metric === PrecisionMetric.PrecisionMetricCod;

/** A gain in percent of the baseline's value, signed as the gain. Over a baseline of 0 a metric in percent itself reads its points, and any other 0. */
export const gainPct = (gain: number, baseline: number, metric: PrecisionMetric): number => {
	if (baseline) return (gain / Math.abs(baseline)) * 100;
	return isInPoints(metric) ? gain : 0;
};

const LOWER_FIRST: readonly PrecisionMetric[] = [PrecisionMetric.PrecisionMetricDtps, PrecisionMetric.PrecisionMetricTmi, PrecisionMetric.PrecisionMetricCod];

/** DTPS, TMI and the chance of death rank the lowest mean first, as lowerFirst in sim/core/bulk/ranking.go. */
export const lowerIsBetter = (metric: PrecisionMetric): boolean => LOWER_FIRST.includes(metric);

/**
 * How far a difference to the baseline puts a row ahead of it in the metric's order, as lead in sim/core/bulk/ranking.go:
 * the difference, negated for a metric that ranks the lowest mean first. Every order and upgrade test reads it, and every
 * shown difference stays the row minus the baseline.
 */
export const metricLead = (diff: number, metric: PrecisionMetric): number => (lowerIsBetter(metric) ? -diff : diff);
