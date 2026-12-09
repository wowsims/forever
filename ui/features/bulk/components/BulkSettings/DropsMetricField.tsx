import i18n from '@i18n/config';
import { usePlayer } from '@sim/context/SimHostContext';
import { PRECISION_METRICS } from '@sim/settings/display_metrics';
import type { StatSweepMetric } from '@sim/state/sim_store';
import { Field } from '@ui-kit/Field';
import { ToggleGroup } from '@ui-kit/ToggleGroup';

import { useBulkState } from '../../hooks/useBulkState';
import { useDropsMetric } from '../../hooks/useDropsMetric';
import { setDropsMetric } from '../../model/drops/settings';

export interface DropsMetricFieldViewProps {
	options: readonly StatSweepMetric[];
	value: StatSweepMetric;
	disabled: boolean;
	onChange: (metric: StatSweepMetric) => void;
}

const t = (key: string) => i18n.t(`bulk_tab.drops.run.${key}`);

export const DropsMetricFieldView = ({ options, value, disabled, onChange }: DropsMetricFieldViewProps) => (
	<Field role="group" label={t('metric')} labelTooltip={t('metric_tooltip')} testId="drops-metric-field">
		<ToggleGroup<StatSweepMetric>
			size="sm"
			aria-label={t('metric')}
			options={options.map(metric => ({ value: metric, label: i18n.t(`sidebar.results.metrics.${metric}.label`) }))}
			value={value}
			onChange={onChange}
			disabled={disabled}
			testId="drops-metric"
		/>
	</Field>
);

export const DropsMetricField = () => {
	const player = usePlayer();
	const { offered, shown } = useDropsMetric();
	const isRunning = useBulkState(slice => slice.isRunning);
	if (offered.length < 2) return null;
	return <DropsMetricFieldView options={offered} value={shown} disabled={isRunning} onChange={metric => setDropsMetric(player, PRECISION_METRICS[metric])} />;
};
