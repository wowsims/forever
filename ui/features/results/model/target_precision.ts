import type { ProgressMetrics } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { SimResult } from '@sim/proto/sim_result';
import { isTargetPrecisionRun } from '@sim/settings/precision';
import { formatToNumber, formatToPercent } from '@sim/utils/format';

const formatPrecision = (value: number, digits = 2) => formatToNumber(value, { minimumFractionDigits: digits, maximumFractionDigits: digits });
// A target keeps the decimals it was entered with, from the result line's two to the stat weights field's four.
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

// A running ± takes one decimal more than its target, so it reads as still above a target it rounds to.
const precisionErrorText = (error: number, target: number) => formatPrecision(error, targetDigits(target) + 1);

/** A Target ± run's ± and target, in percent or in `unit`; the target alone with no ± (0), undefined with no target. */
export const runningPrecisionLine = ({ precisionError, precisionTarget }: Pick<ProgressMetrics, 'precisionError' | 'precisionTarget'>, unit?: string) => {
	if (!(precisionTarget > 0)) return undefined;
	const target = formatPrecision(precisionTarget, targetDigits(precisionTarget));
	const key = unit === undefined ? 'sidebar.precision.running' : 'sidebar.precision.running_unit';
	if (!(precisionError > 0)) return i18n.t(`${key}_target`, { target, unit });
	return i18n.t(key, { error: precisionErrorText(precisionError, precisionTarget), target, unit });
};

/**
 * A Target ± run's readout while it goes: with power tools its ± against the target. Without them the target is not the
 * user's to set, so it reads how far the run is: `fraction`, the bar's, in whole percent rounded down, or "calculating"
 * before the run forecasts its end. Undefined with no target.
 */
export const runningReadout = (
	progress: Pick<ProgressMetrics, 'precisionError' | 'precisionTarget'>,
	fraction: number | undefined,
	powerTools: boolean,
	unit?: string,
) => {
	if (powerTools || !(progress.precisionTarget > 0)) return runningPrecisionLine(progress, unit);
	if (fraction === undefined) return i18n.t('sidebar.results.progress.calculating');
	return formatToPercent(Math.floor(fraction * 100), { maximumFractionDigits: 0 });
};
