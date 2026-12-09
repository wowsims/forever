import type { EpValue } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { UnitStat } from '@sim/proto/stats';
import { TableCell } from '@ui-kit/Table';
import { toneTextClass } from '@ui-kit/utils/css';

import { StatWeightValue } from './StatWeightValue';
import type { MissingValue } from './types';

export interface StatWeightCellsProps {
	stat: UnitStat;
	value?: EpValue;
	epRatio: number;
	/** In the stored unit, like the value. The cells show both per percentage point for a rating with a percent, as stored otherwise. */
	epDelta: number;
	missing?: MissingValue;
	cellClassName: string;
}

const MISSING_TEXT: Record<MissingValue, string> = {
	not_applicable: 'not_applicable',
	not_weighed: 'weigh.not_weighed',
	next_run: 'weigh.next_run',
};

const Missing = ({ reason }: { reason: MissingValue }) => (
	<span data-testid="results-avg" data-missing={reason} className={reason === 'not_applicable' ? 'pr-6 font-bold' : 'text-muted'}>
		{i18n.t(`sidebar.buttons.stat_weights.modal.${MISSING_TEXT[reason]}`)}
	</span>
);

export const StatWeightCells = ({ stat, value, epRatio, epDelta, missing = 'not_applicable', cellClassName }: StatWeightCellsProps) => {
	const shownDelta = stat.storedEpToShown(epDelta);
	const unused = !!value && epRatio === 0;
	const rounded = shownDelta.toFixed(2);
	const delta = !value || unused || rounded === '0.00' ? undefined : shownDelta > 0 ? 'positive' : 'negative';

	return (
		<>
			<TableCell
				testId="stdev-cell"
				data-column-type="weight"
				className={['text-right in-data-[stats-type=ep]:hidden', cellClassName, unused && 'text-white/70']}
				data-unused={unused ? '' : undefined}>
				{value ? (
					<StatWeightValue value={stat.storedEpToShown(value.weight)} ci={stat.storedEpToShown(value.weightCi)} />
				) : (
					<Missing reason={missing} />
				)}
			</TableCell>
			<TableCell
				testId="stdev-cell"
				data-column-type="ep"
				className={['text-right in-data-[stats-type=weight]:hidden', cellClassName, unused && 'text-white/70']}
				data-unused={unused ? '' : undefined}>
				{value ? (
					<StatWeightValue
						value={stat.storedEpToShown(value.ep)}
						ci={stat.storedEpToShown(value.epCi)}
						className={toneTextClass(delta)}
						sign={delta}
					/>
				) : (
					<Missing reason={missing} />
				)}
			</TableCell>
		</>
	);
};
