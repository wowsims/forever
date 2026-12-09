import type { TopGearResult } from '@sim/bulk/types';

import { baselineSignificance, hasPairedDiffToBaseline, pairedMargin95, rowConf95, simsAsBaseline } from './tie_chains';

/** A gain in percent of the baseline's DPS, 0 over a baseline of 0 DPS. */
export const gainPct = (gain: number, baselineDps: number): number => (baselineDps ? (gain / baselineDps) * 100 : 0);

/**
 * DPS over the baseline's. On a row with a paired difference it is that difference, which may come from a run the cache
 * stored or end at another count than the baseline's, so the averages never decide it. It is 0 on a row that sims as
 * the baseline, and the gap between the averages on any other row.
 */
export const baselineGap = (row: TopGearResult, baseline: TopGearResult): number => {
	if (hasPairedDiffToBaseline(row)) return row.pairedDpsDiffToBaseline;
	return simsAsBaseline(row, baseline) ? 0 : row.dpsMetrics.avg - baseline.dpsMetrics.avg;
};

/** Largest `baselineGap` first. Equal gains keep their order. */
export const byGain = <T extends TopGearResult>(rows: readonly T[], baseline: TopGearResult): T[] =>
	[...rows].sort((a, b) => baselineGap(b, baseline) - baselineGap(a, baseline));

export interface BulkRowMetrics {
	dps: number;
	/** The 95% margin of `dps`. Zero leaves it out. */
	plusMinus: number;
	/** DPS over the baseline's. */
	diff: number;
	/** Whether `diff` tells the row apart from the baseline, and by how many errors. */
	significance: { z: number; isDiff: boolean };
}

/**
 * What a result row shows against the run's baseline. In every mode the significance is `baselineSignificance`, the
 * paired test where the row carries one, so a delta's colour, a Drops upgrade and the baseline's tie box follow one rule.
 * - Gear and Builds show the row's own mean, ± the unpaired error of that mean, and the gap between the means.
 * - Drops shows a row paired with the baseline, or one that sims as it, at the baseline's DPS plus `baselineGap`, ± its
 *   paired error at 95%, so it reads its paired gain at whatever count it ended on. Any other Drops row shows its own
 *   mean and ±. The diff is `baselineGap`.
 */
export const bulkRowMetrics = (
	row: TopGearResult,
	{ originalGearResults: baseline, iterations }: { originalGearResults: TopGearResult; iterations: number },
	{ drops = false }: { drops?: boolean } = {},
): BulkRowMetrics => {
	const significance = baselineSignificance(row, baseline, iterations);
	const own = { dps: row.dpsMetrics.avg, plusMinus: rowConf95(row, iterations) };
	if (!drops) return { ...own, diff: row.dpsMetrics.avg - baseline.dpsMetrics.avg, significance };
	const diff = baselineGap(row, baseline);
	const paired = hasPairedDiffToBaseline(row) || simsAsBaseline(row, baseline);
	return { ...(paired ? { dps: baseline.dpsMetrics.avg + diff, plusMinus: pairedMargin95(row) } : own), diff, significance };
};
