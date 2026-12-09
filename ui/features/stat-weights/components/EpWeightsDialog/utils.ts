import { type EpMetric, EpMetricStatus, type EpPlan, type EpStatResult, type StatWeightsResult } from '@generated/proto/api';
import type { Stat } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateStat } from '@i18n/localization';
import type { UnitStat } from '@sim/proto/stats';
import { formatToNumber } from '@sim/utils/format';

import { EP_METRICS } from '../../model/ep_plan';
import { epMetricResult, type EpValueKind } from '../../model/ep_result';
import type { MetricColumn } from '../../model/stats_table';
import type { EpColumn, EpColumnReference } from './types';

/** One tooltip serves every anchor in the dialog, and each anchor carries its own `data-tooltip-content`. */
export const EP_TOOLTIP_ID = 'ep-weights-tooltip';

export const statName = (stat: Stat | undefined): string => (stat !== undefined ? translateStat(stat) : '??');

export const modalText = (key: string, values: Record<string, string> = {}) => i18n.t(`sidebar.buttons.stat_weights.modal.${key}`, values);

export const metricName = (metric: EpMetric): string => i18n.t(EP_METRICS[metric].nameKey);

/** The target ± with the decimals it was entered with, from two to the precision field's four. */
export const targetText = (target: number): string => formatToNumber(target, { minimumFractionDigits: 2, maximumFractionDigits: 4 });

/**
 * How far the sim moved the stat to measure it, in percent for a stat shown as one, with + for a stat run above the
 * baseline only. It is undefined without a run.
 */
const simulatedStepText = (stat: UnitStat, measured: EpStatResult | undefined): string | undefined => {
	if (!measured?.stepAbove) return undefined;
	const { stepAbove, stepBelow } = measured;
	const sign = stepBelow !== 0 ? '±' : '+';
	if (stat.isPercentRating() || stat.isRatingBackedPercent()) {
		const percent = stat.isStat() ? stat.convertRatingToPercent(stepAbove)! : stepAbove;
		return i18n.t('sidebar.buttons.stat_weights.modal.simulated_step_percent', { sign, percent: formatToNumber(percent) });
	}
	return `${sign}${formatToNumber(stepAbove)}`;
};

/** The step of the last run, or empty before one. */
export const statHelpLines = (stat: UnitStat, measured: EpStatResult | undefined): string[] => {
	const step = simulatedStepText(stat, measured);
	return step ? [i18n.t('sidebar.buttons.stat_weights.modal.simulated_step', { step })] : [];
};

export const missingValuesReason = (result: StatWeightsResult | null, metric: EpMetric, kind: EpValueKind): string | undefined => {
	if (!result) return modalText('problems.not_calculated');
	const measured = epMetricResult(result, metric);
	if (!measured) return modalText('problems.metric_not_weighed', { metric: metricName(metric) });
	if (kind === 'weight' || measured.status === EpMetricStatus.EpMetricStatusMeasured) return undefined;
	const names = { metric: metricName(metric), reference: statName(measured.reference) };
	if (measured.status === EpMetricStatus.EpMetricStatusDropped) return modalText('problems.dropped', names);
	if (measured.status === EpMetricStatus.EpMetricStatusReferenceWeighsNothing) return modalText('problems.reference_weighs_nothing', names);
	return modalText('problems.reference_not_weighed', names);
};

const planReference = (plan: EpPlan, metric: EpMetric) => plan.metrics.find(entry => entry.metric === metric)?.reference;

export const droppedMetricText = (plan: EpPlan, metric: EpMetric): string =>
	modalText('progress.metric_dropped', { metric: metricName(metric), reference: statName(planReference(plan, metric)) });

// A metric is targeted when the run aimed its ± at the target under the reference it ran with. A run that stops at its
// iteration cap may fall short, so the chip names the target and does not claim it was reached.
const columnNotice = (result: StatWeightsResult | null, { metric, type }: MetricColumn, problem: string | undefined): EpColumn['notice'] => {
	if (!result) return undefined;
	if (problem) return { tone: 'warning', label: modalText(type === 'ep' ? 'column_notice.no_eps' : 'column_notice.no_weights'), tooltip: problem };
	const target = result.plan?.target;
	if (type !== 'ep' || !target) return undefined;
	return epMetricResult(result, metric)?.targeted
		? { tone: 'positive', label: modalText('column_notice.target', { target: targetText(target.epCi) }) }
		: { tone: 'neutral', label: modalText('column_notice.not_held'), tooltip: modalText('not_held_to_target') };
};

/** The label names the reference the shown EPs divide by, which is the result's until the result is computed again. */
const columnLabelTooltip = (result: StatWeightsResult | null, plan: EpPlan, { metric, type, labelTooltip }: MetricColumn): string => {
	if (type === 'weight') return labelTooltip;
	const reference = (result && epMetricResult(result, metric)?.reference) ?? planReference(plan, metric);
	return `${labelTooltip} ${modalText('tooltips.normalized_by', { refStatName: statName(reference) })}`;
};

export const buildMetricColumns = (
	columns: MetricColumn[],
	plan: EpPlan,
	result: StatWeightsResult | null,
	onCopy: (column: MetricColumn) => void,
	referencePick: (metric: EpMetric) => EpColumnReference,
): EpColumn[] =>
	columns.map(column => {
		const problem = missingValuesReason(result, column.metric, column.type);
		return {
			...column,
			id: `${column.type}-${column.metric}`,
			labelTooltip: columnLabelTooltip(result, plan, column),
			notice: columnNotice(result, column, problem),
			reference: column.type === 'ep' ? referencePick(column.metric) : undefined,
			copyBlockedReason: problem,
			onCopy: () => onCopy(column),
		};
	});
