import { resultMetricShortLabel } from '@features/results/model/sim_results';
import { PrecisionMetric, type ScoreWeights } from '@generated/proto/api';
import type { Player } from '@sim/player/player';
import { bulkState, patchBulkState, storeBulkRankingMetrics } from '@sim/settings/bulk_settings';
import { metricKeyOf, RANKING_METRICS, type RankingMetric } from '@sim/settings/display_metrics';
import { activeScoreWeights, SCORE_METRICS } from '@sim/settings/score_weights';
import type { IndividualSimHost } from '@sim/sim_host';
import type { BulkMode } from '@sim/state/sim_store';

import { setDropsMetric } from '../drops/settings';
import { BULK_MODE_FIELDS } from '../mode';

/** The flags `offeredRankingMetrics` reads. `healing` is the sim's own flag, without the tank's healing that shows with its threat. */
interface RankingMetricFlags {
	healing: boolean;
	threat: boolean;
	healingSpec: boolean;
	tankSpec: boolean;
	mode: BulkMode;
}

const PICKER_ORDER: readonly RankingMetric[] = ['dps', 'hps', 'tps', 'dtps', 'cod', 'score'];

/**
 * The metrics a batch may rank on, in the picker's order: DPS always, HPS for a healing spec with the healing metrics
 * shown, TPS with the threat metrics shown, and DTPS, the chance of death and the Score for a tank spec with the threat
 * metrics shown.
 * Builds offers no Score: each of its requests has its own baseline, and a Score is against its request's baseline.
 */
export const offeredRankingMetrics = ({ healing, threat, healingSpec, tankSpec, mode }: RankingMetricFlags): RankingMetric[] =>
	PICKER_ORDER.filter(metric => {
		if (metric === 'dps') return true;
		if (metric === 'hps') return healingSpec && healing;
		if (metric === 'score' && mode === 'builds') return false;
		return threat && (metric === 'tps' || tankSpec);
	});

/** The metric the picker shows and a run ranks on: the stored one while it is offered, else DPS. */
export const shownRankingMetric = (stored: PrecisionMetric, offered: readonly RankingMetric[]): RankingMetric => {
	const key = metricKeyOf(stored);
	return offered.includes(key) ? key : 'dps';
};

/**
 * The offered metrics but the one the run ranked on and the Score. DPS is one only while the damage metrics are shown. TMI,
 * which no run ranks on, goes with the chance of death. A Score lists all it may be made of, so its points add up.
 */
export const otherMetricsOf = (ranked: PrecisionMetric, offered: readonly RankingMetric[], damage: boolean): PrecisionMetric[] => {
	if (ranked === PrecisionMetric.PrecisionMetricScore) return SCORE_METRICS.map(({ metric }) => metric);
	return offered
		.flatMap((metric): RankingMetric[] => (metric === 'cod' ? ['tmi', 'cod'] : [metric]))
		.filter(metric => metric !== 'score' && (metric !== 'dps' || damage))
		.map(metric => RANKING_METRICS[metric])
		.filter(metric => metric !== ranked);
};

/** The metric a run in `mode` ranks on now. A stored metric that is not offered ranks as DPS and stays stored. */
const rankingMetricOf = ({ sim, player }: IndividualSimHost<any>, mode: BulkMode): PrecisionMetric => {
	const spec = player.getPlayerSpec();
	const offered = offeredRankingMetrics({
		healing: sim.getShowHealingMetrics(),
		threat: sim.getShowThreatMetrics(),
		healingSpec: spec.isHealingSpec,
		tankSpec: spec.isTankSpec,
		mode,
	});
	return RANKING_METRICS[shownRankingMetric(bulkState(player)[BULK_MODE_FIELDS[mode].metric], offered)];
};

/** What a run ranks on, as its request carries it (`BulkSimOverrides`). */
export interface RankingOverrides {
	rankingMetric: PrecisionMetric;
	scoreWeights?: ScoreWeights;
}

/** What a run in `mode` ranks on now. */
export const rankingOverrides = (host: IndividualSimHost<any>, mode: BulkMode): RankingOverrides => {
	const rankingMetric = rankingMetricOf(host, mode);
	if (rankingMetric !== PrecisionMetric.PrecisionMetricScore) return { rankingMetric };
	return { rankingMetric, scoreWeights: activeScoreWeights(bulkState(host.player), host.sim.getShowPowerTools()) };
};

export const metricLabel = (metric: PrecisionMetric): string => resultMetricShortLabel(metricKeyOf(metric));

// Drops stores its metric with its other settings, and its setter bumps `settings`. Gear's and Builds' bump nothing: a
// metric changes neither the combination count nor the stored BulkSettings.
export const setRankingMetric = (player: Player<any>, mode: BulkMode, metric: PrecisionMetric) => {
	if (mode === 'drops') return setDropsMetric(player, metric);
	patchBulkState(player, mode === 'builds' ? { buildsMetric: metric } : { gearMetric: metric });
	storeBulkRankingMetrics(player);
};
