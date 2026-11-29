import i18n from '@i18n/config';
import type { SimResult } from '@sim/proto/sim_result';
import { isTargetPrecisionRun } from '@sim/settings/precision';
import { formatToNumber } from '@sim/utils/format';

// The ± leads, so a truncated line keeps it and the cap mark beside it. The numbers take the page's number format.
export const targetPrecisionLine = ({ request, result }: SimResult): string | undefined => {
	if (!isTargetPrecisionRun(request.simOptions)) return undefined;
	const capReached = result.errorPct > request.simOptions!.precision!.targetErrorPct;
	return i18n.t(capReached ? 'sidebar.precision.result_cap_reached' : 'sidebar.precision.result', {
		iterations: formatToNumber(result.iterationsDone),
		error: formatToNumber(result.errorPct, { minimumFractionDigits: 2, maximumFractionDigits: 2 }),
	});
};
