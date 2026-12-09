import { BooleanPicker } from '@ui-kit/BooleanPicker';
import { Button } from '@ui-kit/Button';
import { DisclosureChevron } from '@ui-kit/Icon';
import clsx from 'clsx';

import { tickState } from '../../model/drops/sources';

export interface DropsTickRowProps {
	label: string;
	/** The row's ticked items of its non-worn ones. A row with none has its box off. */
	ticked: number;
	total: number;
	onTick: (checked: boolean) => void;
	/** Set on a parent: the chevron at the end shows whether its children are open. */
	expanded?: boolean;
	onClick: () => void;
	active?: boolean;
}

const ROW = clsx('group flex items-center gap-2 border-e-2 border-transparent ps-2 hover:bg-gray-800 data-active:border-primary data-active:bg-gray-800');
const BUTTON = clsx(
	'flex min-w-0 grow cursor-pointer items-center gap-2 border border-transparent py-1 pe-2 text-left text-sm leading-normal text-gray-400 select-none group-data-active:text-white focus-visible:focus-ring-inset',
);

// The items dialog's rail row: a compact box that ticks the row, then one button named by its text, which holds the grey,
// truncated label, the counts and a parent's chevron. A partly ticked row passes `value={false}` with `indeterminate`, so
// pressing the box reports `true` and ticks the rest.
export const DropsTickRow = ({ label, ticked, total, onTick, expanded, onClick, active }: DropsTickRowProps) => {
	const state = tickState(ticked, total);
	return (
		<div data-active={active ? '' : undefined} className={ROW}>
			<BooleanPicker
				aria-label={label}
				density="compact"
				value={state === 'checked'}
				indeterminate={state === 'mixed'}
				disabled={total === 0}
				onChange={onTick}
			/>
			<Button variant="unstyled" aria-current={active ? 'true' : undefined} aria-expanded={expanded} className={BUTTON} onClick={onClick}>
				<span className="min-w-0 grow truncate">{label}</span>
				<span className="shrink-0 tabular-nums">
					{ticked}/{total}
				</span>
				{expanded !== undefined && <DisclosureChevron open={expanded} className="size-4 shrink-0" />}
			</Button>
		</div>
	);
};
