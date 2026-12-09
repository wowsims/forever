import type { EpMetric } from '@generated/proto/api';
import i18n from '@i18n/config';

import type { EpMetricInfo } from './ep_plan';
import type { EpValueKind } from './ep_result';

interface ColumnTexts {
	label: string;
	labelTooltip: string;
	actionTooltip: string;
}

export interface MetricColumn extends ColumnTexts {
	type: EpValueKind;
	metric: EpMetric;
}

export interface CurrentEpColumn extends ColumnTexts {
	type: 'action';
}

export type StatsTableColumn = MetricColumn | CurrentEpColumn;

const modalText = (key: string) => i18n.t(`sidebar.buttons.stat_weights.modal.${key}`);

export const metricColumns = (metrics: readonly EpMetricInfo[]): MetricColumn[] =>
	metrics.flatMap(({ metric, columnKey }) =>
		(['weight', 'ep'] as const).map(type => ({
			type,
			metric,
			label: modalText(`${columnKey}_${type}.label`),
			labelTooltip: modalText(`${columnKey}_${type}.tooltip`),
			actionTooltip: modalText('tooltips.copy_to_current_ep'),
		})),
	);

export const currentEpColumn = (): CurrentEpColumn => ({
	type: 'action',
	label: modalText('current_ep.label'),
	labelTooltip: modalText('current_ep.tooltip'),
	actionTooltip: modalText('tooltips.restore_default_ep'),
});
