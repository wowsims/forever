import { PrecisionMetric } from '@generated/proto/api';
import type { TopGearResult } from '@sim/bulk/types';
import { metricLead } from '@sim/settings/display_metrics';

import { baselineSignificance, hasPairedDiffToBaseline, pairedMargin95, rowConf95, simsAsBaseline } from './tie_chains';

const isDeath = (metric: PrecisionMetric | undefined): boolean => metric === PrecisionMetric.PrecisionMetricCod;

/**
 * The ranked metric over the baseline's. On a row with a paired difference it is that difference, which may come from a
 * run the cache stored or end at another count than the baseline's, so the averages never decide it. It is 0 on a row
 * that sims as the baseline, and the gap between the averages on any other row.
 */
export const baselineGap = (row: TopGearResult, baseline: TopGearResult): number => {
	if (hasPairedDiffToBaseline(row)) return row.pairedDiffToBaseline;
	return simsAsBaseline(row, baseline) ? 0 : row.dpsMetrics.avg - baseline.dpsMetrics.avg;
};

/** Largest `metricLead` of `baselineGap` first. Equal gains keep their order. */
export const byGain = <T extends TopGearResult>(rows: readonly T[], baseline: TopGearResult, metric: PrecisionMetric): T[] =>
	[...rows].sort((a, b) => metricLead(baselineGap(b, baseline), metric) - metricLead(baselineGap(a, baseline), metric));

export interface BulkRowMetrics {
	avg: number;
	/** The 95% margin of `avg`. Zero leaves it out. */
	plusMinus: number;
	/** The standard deviation of the row's single fights. Zero leaves it out, as for a Score and the chance of death. */
	spread: number;
	/** The row's value over the baseline's. */
	diff: number;
	/** Whether `diff` tells the row apart from the baseline, and by how many errors. */
	significance: { z: number; isDiff: boolean };
}

/**
 * What a result row shows against the run's baseline. In every mode the significance is `baselineSignificance`, the
 * paired test where the row carries one, so a delta's colour, a Drops upgrade and the baseline's tie box follow one rule.
 * - Gear and Builds show the row's own mean, ± the unpaired error of that mean, and the gap between the means.
 * - Drops shows a row paired with the baseline, or one that sims as it, at the baseline's value plus `baselineGap`, ± its
 *   paired error at 95%, so it reads its paired gain at whatever count it ended on. Any other Drops row shows its own
 *   mean and ±. The diff is `baselineGap`.
 * - A Score is its difference to the baseline in every mode, so its ± is that difference's, and the baseline shows none.
 */
export const bulkRowMetrics = (
	row: TopGearResult,
	{ originalGearResults: baseline, iterations, metric }: { originalGearResults: TopGearResult; iterations: number; metric?: PrecisionMetric },
	{ drops = false }: { drops?: boolean } = {},
): BulkRowMetrics => {
	const significance = baselineSignificance(row, baseline, iterations);
	if (metric === PrecisionMetric.PrecisionMetricScore) {
		const diff = baselineGap(row, baseline);
		return { avg: baseline.dpsMetrics.avg + diff, plusMinus: pairedMargin95(row), spread: 0, diff, significance };
	}
	const spread = isDeath(metric) ? 0 : row.dpsMetrics.stdev;
	const own = { avg: row.dpsMetrics.avg, plusMinus: rowConf95(row, iterations) };
	if (!drops) return { ...own, spread, diff: row.dpsMetrics.avg - baseline.dpsMetrics.avg, significance };
	const diff = baselineGap(row, baseline);
	const paired = hasPairedDiffToBaseline(row) || simsAsBaseline(row, baseline);
	return { ...(paired ? { avg: baseline.dpsMetrics.avg + diff, plusMinus: pairedMargin95(row) } : own), spread, diff, significance };
};

const rowInMetric = ({ gear, otherMetrics }: TopGearResult, metric: PrecisionMetric): TopGearResult | null => {
	const other = otherMetrics?.find(result => result.metric === metric);
	if (!other?.distribution) return null;
	const { distribution, pairedErrorToBaseline, pairedDiffToBaseline } = other;
	return { gear, dpsMetrics: distribution, pairedErrorToBaseline, pairedDiffToBaseline };
};

export interface BulkOtherRowMetrics extends BulkRowMetrics {
	metric: PrecisionMetric;
	/** The baseline's value in the metric. */
	baselineAvg: number;
}

/**
 * `bulkRowMetrics` in each of `metrics`, none of them the ranked one. It leaves out a metric the row or the baseline does
 * not hold, and one the baseline reads 0 in, such as the DTPS of a tank nothing hits. A chance of death of 0 stays.
 */
export const otherRowMetrics = (
	row: TopGearResult,
	{ originalGearResults, iterations }: { originalGearResults: TopGearResult; iterations: number },
	metrics: readonly PrecisionMetric[],
	options: { drops?: boolean } = {},
): BulkOtherRowMetrics[] =>
	metrics.flatMap(metric => {
		const own = rowInMetric(row, metric);
		const baseline = rowInMetric(originalGearResults, metric);
		if (!own || !baseline || (!baseline.dpsMetrics.avg && !isDeath(metric))) return [];
		return [{ metric, baselineAvg: baseline.dpsMetrics.avg, ...bulkRowMetrics(own, { originalGearResults: baseline, iterations, metric }, options) }];
	});
