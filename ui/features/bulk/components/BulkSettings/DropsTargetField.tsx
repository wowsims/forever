import i18n from '@i18n/config';
import { usePlayer } from '@sim/context/SimHostContext';
import type { StatSweepMetric } from '@sim/state/sim_store';
import { NumberField } from '@ui-kit/TextField';

import { useBulkState } from '../../hooks/useBulkState';
import { useRankingMetric } from '../../hooks/useRankingMetric';
import { setDropsTarget } from '../../model/drops/settings';

export interface DropsTargetFieldViewProps {
	/** In percent. */
	value: number;
	/** The metric a run ranks on, which the target is a percent of. */
	metric: StatSweepMetric;
	onChange: (target: number) => void;
}

// A cleared field reads 0, so it keeps the target before, as the Simulate cog's Target ± does.
export const DropsTargetFieldView = ({ value, metric, onChange }: DropsTargetFieldViewProps) => (
	<div className="w-64">
		<NumberField
			id="drops-target"
			testId="drops-target"
			label={i18n.t('sidebar.precision.target')}
			labelTooltip={i18n.t('bulk_tab.drops.run.target_tooltip', { metric: i18n.t(`sidebar.results.metrics.${metric}.label`) })}
			float
			positive
			maxDecimalDigits={2}
			value={value}
			onChange={target => {
				if (target) onChange(target);
			}}
		/>
	</div>
);

export const DropsTargetField = () => {
	const player = usePlayer();
	const value = useBulkState(slice => slice.dropsTarget);
	const { shown } = useRankingMetric();
	return <DropsTargetFieldView value={value} metric={shown} onChange={target => setDropsTarget(player, target)} />;
};
