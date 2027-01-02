import { resultMetricShortLabel } from '@features/results/model/sim_results';
import i18n from '@i18n/config';
import type { RankingMetric } from '@sim/settings/display_metrics';
import { Field } from '@ui-kit/Field';
import { ToggleGroup } from '@ui-kit/ToggleGroup';

export interface RankingMetricFieldProps {
	options: readonly RankingMetric[];
	value: RankingMetric;
	disabled: boolean;
	onChange: (metric: RankingMetric) => void;
}

const t = (key: string) => i18n.t(`bulk_tab.settings.ranking_metric.${key}`);

export const RankingMetricField = ({ options, value, disabled, onChange }: RankingMetricFieldProps) => (
	<Field role="group" label={t('label')} labelTooltip={t('tooltip')} testId="bulk-ranking-metric-field">
		<ToggleGroup<RankingMetric>
			size="sm"
			aria-label={t('label')}
			options={options.map(metric => ({ value: metric, label: resultMetricShortLabel(metric) }))}
			value={value}
			onChange={onChange}
			disabled={disabled}
			testId="bulk-ranking-metric"
		/>
	</Field>
);
