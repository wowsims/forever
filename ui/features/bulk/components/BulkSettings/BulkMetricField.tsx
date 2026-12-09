import type { PrecisionMetric } from '@generated/proto/api';
import i18n from '@i18n/config';
import { BULK_METRICS } from '@sim/bulk/metric';
import { usePlayer } from '@sim/context/SimHostContext';
import { ChoiceField } from '@ui-kit/ChoiceField';

import { useBulkState } from '../../hooks/useBulkState';
import { bulkMetricLabel, setBulkMetric } from '../../model/run/metric';

export interface BulkMetricFieldViewProps {
	value: PrecisionMetric;
	onChange: (metric: PrecisionMetric) => void;
}

// Every metric is offered to every spec: the list stays the same while the field is mounted, whatever the results
// sidebar shows.
export const BulkMetricFieldView = ({ value, onChange }: BulkMetricFieldViewProps) => (
	<ChoiceField
		id="bulk-metric"
		testId="bulk-metric"
		label={i18n.t('bulk_tab.settings.metric.label')}
		labelTooltip={i18n.t('bulk_tab.settings.metric.tooltip')}
		options={BULK_METRICS.map(metric => ({ value: metric, label: bulkMetricLabel(metric) }))}
		value={value}
		onChange={onChange}
	/>
);

// What the batch ranks by, in both modes.
export const BulkMetricField = () => {
	const player = usePlayer();
	const value = useBulkState(slice => slice.metric);
	return <BulkMetricFieldView value={value} onChange={metric => setBulkMetric(player, metric)} />;
};
