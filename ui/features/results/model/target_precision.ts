import i18n from '@i18n/config';
import type { SimResult } from '@sim/proto/sim_result';
import { isTargetPrecisionRun } from '@sim/settings/precision';
import { formatToNumber } from '@sim/utils/format';

export interface TargetPrecision {
	iterations: number;
	errorPct: number; // The 95% ± reached, in percent of the average.
	capReached: boolean; // The cap ended the run above its target.
}

export const targetPrecision = ({ request, result }: SimResult): TargetPrecision | undefined => {
	if (!isTargetPrecisionRun(request.simOptions)) return undefined;
	return { iterations: result.iterationsDone, errorPct: result.errorPct, capReached: result.errorPct > request.simOptions!.precision!.targetErrorPct };
};

// The ± leads, so a truncated line keeps it and the cap mark beside it. The numbers take the page's number format.
export const formatTargetPrecision = ({ iterations, errorPct, capReached }: TargetPrecision) =>
	i18n.t(capReached ? 'sidebar.precision.result_cap_reached' : 'sidebar.precision.result', {
		iterations: formatToNumber(iterations),
		error: formatToNumber(errorPct, { minimumFractionDigits: 2, maximumFractionDigits: 2 }),
	});
