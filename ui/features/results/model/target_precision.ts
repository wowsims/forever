import type { SimResult } from '@sim/proto/sim_result';
import { formatToNumber } from '@sim/utils/format';

export interface TargetPrecision {
	iterations: number;
	errorPct: number; // The 95% ± reached, in percent of the average.
}

export const targetPrecision = ({ result }: SimResult): TargetPrecision | undefined =>
	result.errorPct > 0 ? { iterations: result.iterationsDone, errorPct: result.errorPct } : undefined;

// The count and the ± as the readout strings interpolate them, in the page's number format.
export const formatTargetPrecision = ({ iterations, errorPct }: TargetPrecision) => ({
	iterations: formatToNumber(iterations),
	error: formatToNumber(errorPct, { minimumFractionDigits: 2, maximumFractionDigits: 2 }),
});
