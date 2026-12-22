import type { overwrittenOf } from '@features/inputs/input';
import type { ChoiceOption } from '@ui-kit/ChoiceField';
import { Field, type ResolvedIcon } from '@ui-kit/Field';
import { IconSwatch } from '@ui-kit/IconSwatch';
import clsx from 'clsx';
import { createContext, Fragment, type ReactNode, use } from 'react';

import type { StatPart } from './consumable_stats';

export interface OptionIconProps {
	icon: ResolvedIcon | undefined;
	/** The option is picked, which lights the swatch's border. */
	active: boolean;
	/** What overwrites the pick, shown on a corner badge. */
	overwritten?: ReturnType<typeof overwrittenOf>;
	/** Why a pick the stat filters hide is still offered, shown on a corner badge. */
	kept?: string;
	/** Opens the spell's or the item's tooltip on its own. A row that opens the tooltip for its whole width passes false. */
	linked?: boolean;
	className?: string;
}

// As high as the list beside it. With a corner badge the swatch sits in a box that takes these classes, and fills it.
const ICON_SIZE = clsx('size-(--control-sm-height) min-w-(--control-sm-height) *:first:size-full *:first:min-w-0');

/**
 * An option's icon, as the classic pickers draw it. Hovering it opens the spell's or the item's tooltip, a press on it
 * goes nowhere, and its corner badges say what overwrites the pick or why it is kept.
 */
export const OptionIcon = ({ icon, active, overwritten, kept, linked = true, className }: OptionIconProps) => (
	<IconSwatch
		icon={icon}
		href={linked ? icon?.href : undefined}
		navigate={false}
		aria-label={icon?.name || undefined}
		active={active}
		className={clsx(ICON_SIZE, !active && 'grayscale', className)}
		keptTooltip={kept}
		overwrittenTooltip={overwritten?.overwrittenTooltip}
		overwrittenPartly={overwritten?.overwrittenPartly}
	/>
);

/**
 * Options laid out two to a line. Slots go one to a line on a phone, where a list two to a line leaves too little of its
 * name; on/off rows (`rows`) stay two to a line. A hidden option renders nothing and takes no cell.
 */
export const OptionGrid = ({ children, rows = false, testId }: { children: ReactNode; rows?: boolean; testId?: string }) => (
	<div
		className={clsx('grid gap-x-4 gap-y-2', use(SingleColumnContext) ? 'grid-cols-1' : ['grid-cols-2', !rows && 'max-md:grid-cols-1'])}
		data-testid={testId}>
		{children}
	</div>
);

/** Puts each option of the grids inside on a line of its own, for a column too narrow for two. */
export const SingleColumnContext = createContext(false);

/**
 * An option's name in a list, with what it gives after it in a muted tone, such as a food's "+30 Stamina". Where the
 * row runs out of room, what it gives moves under the name and wraps, as its end can be what sets two options apart.
 */
export const withDetail = (name: string, detail: ReactNode): ReactNode =>
	detail ? (
		<span className="flex min-w-0 flex-wrap items-baseline gap-x-2">
			<span className="max-w-full truncate">{name}</span>
			<span className="min-w-0 text-sm whitespace-normal text-muted">{detail}</span>
		</span>
	) : (
		name
	);

/** A consumable's stats, those that do not apply to the encounter faded. */
export const statDetail = (parts: ReadonlyArray<StatPart> | undefined): ReactNode =>
	parts?.map((part, index) => (
		<Fragment key={index}>
			{index > 0 && ', '}
			<span className={clsx(!part.active && 'opacity-50')}>{part.text}</span>
		</Fragment>
	));

/** The value of a slot list's "None" option. */
export const NONE = 'none';

/**
 * A slot list's trigger: the picked option's name alone, as its icon stands beside the list. With nothing picked it
 * shows the slot's name in place of "None", so the slot needs no label line above it.
 */
export const slotValue =
	(label: string, name: (option: ChoiceOption<string>) => ReactNode = option => option.label) =>
	(option: ChoiceOption<string>) => (
		<span className={clsx('truncate', option.value === NONE && 'text-muted')}>{option.value === NONE ? label : name(option)}</span>
	);

export interface OptionSlotProps extends Omit<OptionIconProps, 'active'> {
	/** Something is picked in the slot. */
	active: boolean;
	/** The slot's list, which names the slot while nothing is picked in it. */
	children: ReactNode;
	/** A label line above the slot, for a slot whose picks do not say what it is for, such as a sacrificed demon. */
	label?: string;
}

/** One slot: the picked option's icon beside the list. */
export const OptionSlot = ({ children, label, ...icon }: OptionSlotProps) => {
	const row = (
		<div className="flex w-full min-w-0 items-center gap-2" data-testid={label ? undefined : 'option-slot'} data-active={icon.active ? '' : undefined}>
			<OptionIcon {...icon} />
			<div className="min-w-0 flex-1">{children}</div>
		</div>
	);
	if (!label) return row;
	return (
		<div className="min-w-0" data-testid="option-slot" data-active={icon.active ? '' : undefined}>
			<Field label={label}>{row}</Field>
		</div>
	);
};
