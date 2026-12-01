import type { ProgressMetrics } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { SimResult } from '@sim/proto/sim_result';
import { isTargetPrecisionRun } from '@sim/settings/precision';
import { formatToNumber } from '@sim/utils/format';

const formatPrecision = (value: number, digits = 2) => formatToNumber(value, { minimumFractionDigits: digits, maximumFractionDigits: digits });
// A target keeps the decimals it was entered with, from the result line's two to the stat weights field's four, and its ± shows as many.
const targetDigits = (target: number) => Math.min(4, Math.max(2, (String(target).split('.')[1] ?? '').length));

// The ± leads, so a truncated line keeps it and the cap mark beside it. The numbers take the page's number format.
export const targetPrecisionLine = ({ request, result }: SimResult): string | undefined => {
	if (!isTargetPrecisionRun(request.simOptions)) return undefined;
	const capReached = result.errorPct > request.simOptions!.precision!.targetErrorPct;
	return i18n.t(capReached ? 'sidebar.precision.result_cap_reached' : 'sidebar.precision.result', {
		iterations: formatToNumber(result.iterationsDone),
		error: formatPrecision(result.errorPct),
	});
};

/**
 * A Target ± run's ± and target, in percent or in `unit`; the target alone with no ± (0), beside the run's `iterations`
 * when it gives them, undefined with no target.
 */
export const runningPrecisionLine = (
	{ precisionError, precisionTarget }: Pick<ProgressMetrics, 'precisionError' | 'precisionTarget'>,
	unit?: string,
	iterations?: number,
) => {
	if (!(precisionTarget > 0)) return undefined;
	const digits = targetDigits(precisionTarget);
	const target = formatPrecision(precisionTarget, digits);
	const key = unit === undefined ? 'sidebar.precision.running' : 'sidebar.precision.running_unit';
	if (!(precisionError > 0)) {
		if (iterations !== undefined) return i18n.t('sidebar.precision.running_count', { iterations: formatToNumber(iterations), target });
		return i18n.t(`${key}_target`, { target, unit });
	}
	return i18n.t(key, { error: formatPrecision(precisionError, digits), target, unit });
};
