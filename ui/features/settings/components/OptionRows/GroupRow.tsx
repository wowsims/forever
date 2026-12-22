import { valuePicked } from '@features/inputs/components/ConnectedIconEnumPicker/utils';
import type { IconPickerConfig } from '@features/inputs/configs';
import { useIconField } from '@features/inputs/hooks/useIconField';
import { keptTooltipOf, overwrittenOf } from '@features/inputs/input';
import { hasLevels, isCount } from '@features/settings/model/ranks';
import i18n from '@i18n/config';
import { useActionIds } from '@sim/hooks/useActionIds';
import { useStoreField } from '@sim/hooks/useStoreField';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import type { Player } from '@sim/player/player';
import { batch } from '@sim/state/batch';
import { ChoiceField, type ChoiceOption, UnitIcon } from '@ui-kit/ChoiceField';
import type { ReactNode } from 'react';

import { CountControls } from './CountControls';
import { NONE, OptionSlot, slotValue } from './OptionRow';

type ToggleConfig = IconPickerConfig<Player<any>, any>;

const shown = (player: Player<any>, input: ToggleConfig) => input.actionId != null && (!input.showWhen || input.showWhen(player));
const isPicked = (player: Player<any>, input: ToggleConfig) => valuePicked(input, input.getValue(player));
const pickedIn = (player: Player<any>, inputs: ReadonlyArray<ToggleConfig>) => inputs.findIndex(input => isPicked(player, input));

// The levels a pick in the list sets: a buff with spell ranks or talent ranks offers each level, the talents' 2 with
// the improving talent and 3 with the second one as well. A count (Innervates) starts at one and changes beside the list.
const ranksOf = (input: ToggleConfig) => (hasLevels(input) ? Array.from({ length: input.states - 1 }, (_, rank) => rank + 1) : [1]);

const valueOf = (index: number, rank: number) => `${index}:${rank}`;
// The list's value while several inputs are on, which no option has.
const SEVERAL = 'several';

// An input's hide-and-restore rule with no control of its own, as the group's list picks for it.
const InputKeeper = ({ player, config }: { player: Player<any>; config: ToggleConfig }) => {
	useIconField(player, config);
	return null;
};

export interface GroupRowProps {
	player: Player<any>;
	label: string;
	/** Inputs of which only the strongest applies, so the row picks one. */
	inputs: ReadonlyArray<ToggleConfig>;
}

/**
 * A group of buffs or debuffs that do not stack, as one field: its list names each, with a buff's spell ranks or
 * talent ranks as options of their own, and a pick turns the others off. Each input keeps the icon picker's
 * hide-and-restore rule. One input with levels makes a group of its own, which shows its icon, greyed, with none picked.
 */
export const GroupRow = ({ player, label, inputs }: GroupRowProps) => {
	const fields = [...new Set(inputs.flatMap(input => input.storeField ?? []))];
	// Redraws on every notification, as `showWhen` and `enableWhen` are read below and can change while no pick does.
	useStoreSubscribe(useStoreField(fields)!, () => ({}));
	const picked = pickedIn(player, inputs);
	const level = picked >= 0 ? Number(inputs[picked].getValue(player)) : 0;
	const offered = inputs.flatMap((input, index) => (shown(player, input) || index === picked ? [index] : []));
	// Each offered input's icon, then its two talents'.
	const icons = useActionIds(offered.flatMap(index => [inputs[index].actionId, inputs[index].improvedId, inputs[index].improvedId2]));
	const disabled = inputs.some(input => input.enableWhen && !input.enableWhen(player));

	const keepers = inputs.map((input, index) => <InputKeeper key={index} player={player} config={input} />);
	// The same two children as below, or the keepers would mount anew as the row hides and lose the pick they hold.
	if (!offered.length)
		return (
			<>
				{keepers}
				{null}
			</>
		);

	// Each option's list entry, and what the closed list shows for it: a spell rank as text after the name in both, and
	// the talents or items a level adds by name in the list but as their icons on the closed list, where room is short.
	const closed = new Map<string, ReactNode>();
	const options = offered.flatMap((index, position) => {
		const input = inputs[index];
		const [icon, ...talents] = icons.slice(position * 3, position * 3 + 3);
		const name = input.label ?? icon?.name ?? '';
		return ranksOf(input).map(rank => {
			const value = valueOf(index, rank);
			const suffix = input.rankLabels?.[rank - 1];
			const added = suffix ? [] : talents.slice(0, rank - 1);
			const entry = (after: ReactNode) => (
				<span className="flex min-w-0 items-center gap-1">
					<span className="truncate">{name}</span>
					{suffix && <span className="shrink-0 text-muted">{suffix}</span>}
					{after}
				</span>
			);
			closed.set(value, entry(added.map((talent, at) => talent && <UnitIcon key={at} iconUrl={talent.iconUrl} />)));
			return {
				value,
				label: entry(
					added.map((talent, at) => (
						<span key={at} className="flex shrink-0 items-center text-muted">
							+{talent && <UnitIcon iconUrl={talent.iconUrl} />}
							{talent?.name}
						</span>
					)),
				),
				icon,
			} satisfies ChoiceOption<string>;
		});
	});

	const pickedInput = picked >= 0 ? inputs[picked] : undefined;
	// A preset or a saved setup can hold several of the group. The closed list then names each, and any pick leaves one.
	const pickedNames = offered.flatMap((index, position) => (isPicked(player, inputs[index]) ? [inputs[index].label ?? icons[position * 3]?.name ?? ''] : []));
	const several = pickedNames.length > 1;
	const pickedValue = pickedInput?.getValue(player);
	const current = pickedInput ? valueOf(picked, hasLevels(pickedInput) ? level : 1) : NONE;
	const shownPick = options.find(option => option.value === current);
	const pick = (next: string) =>
		batch(() => {
			const [chosen, rank] = next === NONE ? [-1, 0] : next.split(':').map(Number);
			inputs.forEach((input, index) => {
				const now = input.getValue(player);
				// A count that stays picked keeps its count.
				if (index === chosen && isCount(input) && valuePicked(input, now)) return;
				const target = index === chosen ? rank : 0;
				if (input.states === 2 ? Boolean(now) !== Boolean(target) : Number(now) !== target)
					input.setValue(player, input.states === 2 ? Boolean(target) : target);
			});
		});

	return (
		<>
			{keepers}
			<OptionSlot
				icon={shownPick?.icon ?? (inputs.length === 1 && hasLevels(inputs[0]) ? icons[0] : undefined)}
				overwritten={pickedInput ? overwrittenOf(pickedInput, player, pickedValue) : undefined}
				kept={pickedInput ? keptTooltipOf(pickedInput, player, pickedValue) : undefined}
				active={!!shownPick}>
				<div className="flex w-full min-w-0 items-center gap-2">
					<ChoiceField<string>
						// The select writes the pick it mounted with back when its options change, so new options get a new select.
						key={offered.join()}
						className="min-w-0 flex-1"
						ariaLabel={label}
						value={several ? SEVERAL : shownPick ? current : NONE}
						placeholder={several ? <span className="truncate">{pickedNames.join(', ')}</span> : undefined}
						disabled={disabled}
						renderValue={slotValue(label, option => closed.get(option.value))}
						options={[{ value: NONE, label: i18n.t('settings_tab.rows.none') }, ...options]}
						onChange={pick}
					/>
					{shownPick && pickedInput && isCount(pickedInput) && (
						<CountControls config={pickedInput} level={level} set={next => pickedInput.setValue(player, next)} disabled={disabled} />
					)}
				</div>
			</OptionSlot>
		</>
	);
};
