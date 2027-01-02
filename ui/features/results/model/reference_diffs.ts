import type { DistributionMetrics } from '@generated/proto/api';
import type { SimResult } from '@sim/proto/sim_result';
import { type DeltaText, formatDeltaText, formatSignificance } from '@sim/utils/format';
import { zTest } from '@sim/utils/math';

import type { ResultMetrics } from './sim_results';

export type ReferenceDiff = DeltaText & { significance: string };

export type ReferenceDiffs = Partial<Record<keyof ResultMetrics, ReferenceDiff>>;

// dps and hps are read off the raid where every other metric is read off the first player;
// `oom` carries no delta at all.
const COMPARED: Array<{
	metric: keyof ResultMetrics;
	read: (result: SimResult) => DistributionMetrics;
	lowerIsBetter?: boolean;
}> = [
	{ metric: 'dps', read: result => result.raidMetrics.dps },
	{ metric: 'hps', read: result => result.raidMetrics.hps },
	{ metric: 'tto', read: result => result.getFirstPlayer()!.tto },
	{ metric: 'tps', read: result => result.getFirstPlayer()!.tps },
	{ metric: 'dtps', read: result => result.getFirstPlayer()!.dtps, lowerIsBetter: true },
	{ metric: 'tmi', read: result => result.getFirstPlayer()!.tmi, lowerIsBetter: true },
	{ metric: 'cod', read: result => result.getFirstPlayer()!.chanceOfDeath, lowerIsBetter: true },
];

// The standard errors a change has to pass for a colour, here and on a Score's lines. Two runs of one setup pass 3 once in
// 370 times, and the 95% of `zTest` once in 20, so a rerun with nothing changed would often show one of seven metrics in
// red or green.
export const PROVEN_Z = 3;

/** A metric of a run, as the reference labels and the Score read it. */
export const comparedMetric = (result: SimResult, metric: keyof ResultMetrics): DistributionMetrics =>
	COMPARED.find(compared => compared.metric === metric)!.read(result);

/** The standard error of a metric's average. The chance of death's stdev is that already. */
export const standardError = (result: SimResult, metric: keyof ResultMetrics): number => {
	const { stdev } = comparedMetric(result, metric);
	return metric === 'cod' ? stdev : stdev / Math.sqrt(result.iterations);
};

/** Whether a metric differs from the reference by more than chance (`PROVEN_Z`), and by how many standard errors. */
export const referenceTest = (current: SimResult, reference: SimResult, metric: keyof ResultMetrics): { z: number; isDiff: boolean } => {
	const [cur, ref] = [comparedMetric(current, metric).avg, comparedMetric(reference, metric).avg];
	const { z } = zTest(reference.iterations, ref, standardError(reference, metric), current.iterations, cur, standardError(current, metric), true);
	return { z, isDiff: z > PROVEN_Z };
};

export const referenceDiffs = (current: SimResult, reference: SimResult): ReferenceDiffs =>
	Object.fromEntries(
		COMPARED.map(({ metric, read, lowerIsBetter }) => {
			const test = referenceTest(current, reference, metric);
			const { text, tone } = formatDeltaText(read(reference).avg, read(current).avg, 2, lowerIsBetter, !test.isDiff, true);

			return [metric, { text, tone, significance: formatSignificance(test) }];
		}),
	);
