import type { SimResult } from '@sim/proto/sim_result';

export interface TargetPrecision {
	iterations: number;
	errorPct: number; // The 95% ± reached, in percent of the average.
}

export const targetPrecision = ({ result }: SimResult): TargetPrecision | undefined =>
	result.errorPct > 0 ? { iterations: result.iterationsDone, errorPct: result.errorPct } : undefined;
