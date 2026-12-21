import { valuePicked } from '@features/inputs/components/ConnectedIconEnumPicker/utils';
import type { IconPickerConfig } from '@features/inputs/configs';
import { useConnectedField } from '@features/inputs/hooks/useConnectedField';
import { useHideZeroRestore } from '@features/inputs/hooks/useHideZeroRestore';
import { keptTooltipOf, overwrittenOf } from '@features/inputs/input';
import i18n from '@i18n/config';
import { useResolvedIcon } from '@sim/hooks/useResolvedIcon';
import type { Player } from '@sim/player/player';
import { itemTooltipAnchor, spellTooltipAnchor, tooltipFromLink } from '@sim/proto/tooltips';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { IconSwatch } from '@ui-kit/IconSwatch';
import { PillButton } from '@ui-kit/Pill';
import { ACTS_ATTRIBUTE } from '@ui-kit/Tooltip';
import clsx from 'clsx';
import type { ReactNode } from 'react';

import { OptionIcon } from './OptionRow';
import { countCap, isCount, rankSuffix } from './ranks';

type ToggleConfig<V> = IconPickerConfig<Player<any>, V>;

/** An on/off input's level, with the icon picker's hide-and-restore rule: a hidden input zeroes and gets its level back when it shows again. */
export const useToggle = <V,>(player: Player<any>, config: ToggleConfig<V>) => {
	const { value, setValue, hidden: shownHidden, disabled, revision } = useConnectedField(player, config);
	const hidden = config.actionId == null || shownHidden;
	const toSource = (n: number) => (config.states === 2 ? Boolean(n) : n) as V;
	useHideZeroRestore(
		{ value, setValue: (next: V) => setValue(toSource(Number(next))), hidden, revision },
		toSource(0),
		current => !valuePicked(config, current),
	);
	return { value, level: Number(value), set: (n: number) => setValue(toSource(n)), hidden, disabled };
};

/** An on/off input's hide-and-restore rule with no control of its own, for an input another row picks for. */
export const ToggleKeeper = <V,>({ player, config }: { player: Player<any>; config: ToggleConfig<V> }) => {
	useToggle(player, config);
	return null;
};

export interface RankControlsProps {
	config: ToggleConfig<any>;
	/** The input's level, above 0 while it is on. */
	level: number;
	set: (level: number) => void;
	disabled: boolean;
}

/**
 * What an input that is on offers beyond on and off. A buff whose levels are spell ranks shows a toggle naming each
 * higher rank. A buff with talent ranks shows a swatch for each improving talent: 2 adds the improving talent, 3 the
 * second one as well, and each swatch turns its talent on and off with its own tooltip. One that counts (Innervates,
 * Mana Tide Totems) shows its count, up to its cap. A plain on/off input shows nothing.
 */
export const RankControls = ({ config, level, set, disabled }: RankControlsProps) => {
	const improved = useResolvedIcon(config.improvedId);
	const improved2 = useResolvedIcon(config.improvedId2);
	if (isCount(config)) {
		const cap = countCap(config);
		return (
			<>
				<Button variant="link" size="xs" iconOnly aria-label={i18n.t('settings_tab.rows.less')} disabled={disabled} onClick={() => set(level - 1)}>
					<Icon name="minus" />
				</Button>
				<span className="w-4 text-center text-sm tabular-nums">{level}</span>
				<Button
					variant="link"
					size="xs"
					iconOnly
					aria-label={i18n.t('settings_tab.rows.more')}
					disabled={disabled || (cap !== undefined && level >= cap)}
					onClick={() => set(level + 1)}>
					<Icon name="plus" />
				</Button>
			</>
		);
	}
	if (config.states <= 2) return null;
	// A buff whose levels are its spell ranks names its higher rank, as that rank's icon is the buff's own.
	if (config.rankLabels) {
		return (
			<>
				{Array.from({ length: config.states - 2 }, (_, at) => {
					const rank = at + 2;
					const active = level >= rank;
					return (
						<PillButton
							key={rank}
							size="xs"
							tone={active ? 'primary' : 'neutral'}
							aria-pressed={active}
							disabled={disabled}
							onClick={() => set(active ? rank - 1 : rank)}>
							{rankSuffix(config, rank)}
						</PillButton>
					);
				})}
			</>
		);
	}
	const talent = (talentIcon: typeof improved, rank: number) => {
		const active = level >= rank;
		return (
			<IconSwatch
				icon={talentIcon}
				href={talentIcon?.href}
				active={active}
				disabled={disabled}
				aria-label={talentIcon?.name || i18n.t('settings_tab.rows.improved')}
				aria-pressed={active}
				className={clsx('size-6 min-w-6', !active && 'grayscale')}
				onActivate={() => set(active ? rank - 1 : rank)}
			/>
		);
	};
	return (
		<>
			{talent(improved, 2)}
			{config.states > 3 && talent(improved2, 3)}
		</>
	);
};

// The props that open the spell's or the item's tooltip from the whole row, read off the icon's link.
const rowTooltip = (href: string | undefined) => {
	const { spellId, itemId, randomSuffix } = tooltipFromLink(href ?? '');
	return spellId ? spellTooltipAnchor(spellId) : itemId ? itemTooltipAnchor(itemId, { randomSuffix }) : {};
};

export interface ToggleRowProps<V> {
	player: Player<any>;
	config: ToggleConfig<V>;
	/** Hides the row while it is off: the raid buffs that are on cover it, or an add list offers it. */
	hideWhenOff?: boolean;
	/** What it gives, on a muted line under its name, such as a consumable's stats. */
	detail?: ReactNode;
}

/**
 * One buff, debuff or consumable that is on or off, as its icon and name: the icon lights while it is on, and a press
 * anywhere on the row turns it on or off. The icon and the name are one target, no wider than they are, so the tooltip
 * opens right after the name: hovering either opens the spell's or the item's tooltip and lights both, and without hover
 * a held press opens the tooltip. While it is on, a buff with talent ranks shows a swatch for each improving
 * talent under its name, and one that stacks (Innervates) shows its count there.
 */
export const ToggleRow = <V,>({ player, config, hideWhenOff = false, detail }: ToggleRowProps<V>) => {
	const { value, level, set, hidden, disabled } = useToggle(player, config);
	const icon = useResolvedIcon(config.actionId ?? undefined);

	if (hidden || (hideWhenOff && level === 0)) return null;

	const on = level > 0;
	const name = config.label ?? icon?.name ?? '';

	const extra = on && config.states !== 2 && <RankControls config={config} level={level} set={set} disabled={disabled} />;

	return (
		<div
			className={clsx('group flex w-fit max-w-full min-w-0 items-center gap-2', disabled ? 'opacity-50' : 'cursor-pointer')}
			data-testid="option-tile"
			{...rowTooltip(icon?.href)}
			{...{ [ACTS_ATTRIBUTE]: '' }}
			data-active={on ? '' : undefined}
			onClick={event => {
				// The talent swatches and the count's buttons keep their presses.
				if (disabled || (event.target as Element).closest('[data-row-control]')) return;
				set(on ? 0 : 1);
			}}>
			<OptionIcon
				icon={icon}
				active={on}
				linked={false}
				// The icon's colour and border change in step with the name, over the swatch's own border fade.
				className={clsx('transition duration-150 ease-in-out', !on && 'group-hover:border-foreground group-hover:grayscale-50')}
				overwritten={on ? overwrittenOf(config, player, value) : undefined}
				kept={on ? keptTooltipOf(config, player, value) : undefined}
			/>
			<span className="flex min-w-0 flex-col items-start gap-px">
				<Button
					variant="unstyled"
					role="switch"
					aria-checked={on}
					disabled={disabled}
					className={clsx(
						'min-w-0 cursor-[inherit] rounded-sm text-left text-sm leading-tight transition-colors duration-150 ease-in-out focus-visible:focus-ring',
						on ? 'text-foreground' : 'text-muted group-hover:text-foreground',
					)}>
					<span className="line-clamp-2">{name}</span>
				</Button>
				{detail && <span className="text-xs text-muted">{detail}</span>}
				{extra && (
					<span className="flex items-center gap-1" data-row-control>
						{extra}
					</span>
				)}
			</span>
		</div>
	);
};
