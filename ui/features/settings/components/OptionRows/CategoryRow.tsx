import type { IconEnumPickerConfig } from '@features/inputs/configs';
import { useIconEnumField } from '@features/inputs/hooks/useIconEnumField';
import { iconEnumValues, offeredIconEnumValues } from '@features/inputs/icon_input_values';
import { keptTooltipOf, overwrittenOf } from '@features/inputs/input';
import { besideOtherPicks, OVERWRITTEN_PICKER_FIELDS } from '@features/settings/model/consumables';
import i18n from '@i18n/config';
import { useActionIds } from '@sim/hooks/useActionIds';
import { useRedrawOn } from '@sim/hooks/useRedrawOn';
import type { Player } from '@sim/player/player';
import { actionIdTooltipProps } from '@sim/proto/action_id/tooltip_data';
import { consumableOrderOf } from '@sim/settings/consumables';
import { batch } from '@sim/state/batch';
import { ChoiceField } from '@ui-kit/ChoiceField';

import { NONE, OptionName, OptionSlot, slotPicks, slotValue, statDetail } from './OptionRow';

type EnumConfig = IconEnumPickerConfig<Player<any>, any>;

/** A slot's hide-and-restore rule with no control of its own, for a slot another row picks for. */
const SlotKeeper = ({ player, config }: { player: Player<any>; config: EnumConfig }) => {
	useIconEnumField(player, config);
	return null;
};

/**
 * Every slot's options, each with the slot it is picked in and what the raid buffs that are on and the elixirs and scrolls
 * picked in other stats overwrite of it. None is left out, so a player sees what does not stack before picking it. Those
 * that would add nothing go last. `cover` names what already gives as much of the stat as any option.
 */
const categoryOptions = (player: Player<any>, configs: ReadonlyArray<EnumConfig>) => {
	const field = configs.flatMap(config => iconEnumValues(config, player).map(({ value }) => value));
	const { overwritten, coverOf } = besideOtherPicks(player, field);
	const options = configs.flatMap((config, slot) =>
		offeredIconEnumValues(config, player).map(({ value, actionId, text }) => ({
			slot,
			value,
			actionId,
			text,
			picked: config.equals(value, config.getValue(player)),
			overwritten: overwritten(value),
		})),
	);
	const addsNothing = (option: (typeof options)[number]) => !!option.overwritten && !option.overwritten.partly;
	return {
		options: [...options.filter(option => !addsNothing(option)), ...options.filter(addsNothing)],
		cover: coverOf(options.map(({ value }) => value)),
	};
};

type CategoryOption = ReturnType<typeof categoryOptions>['options'][number];

// Writes the option into its slot and clears the category's other slots, as a second source of the same stat adds nothing.
const pickIn = (player: Player<any>, configs: ReadonlyArray<EnumConfig>, chosen: CategoryOption | null) =>
	batch(() => {
		configs.forEach((config, slot) => {
			const value = chosen && chosen.slot === slot ? chosen.value : config.zeroValue;
			if (!config.equals(config.getValue(player), value)) config.setValue(player, value);
		});
	});

export interface Category {
	/** The slots that give this stat, such as an elixir group and a scroll group, each picked on its own in the sim. */
	configs: ReadonlyArray<EnumConfig>;
	label: string;
}

export interface CategoryRowProps extends Category {
	player: Player<any>;
}

const CategoryField = ({ player, configs, label }: CategoryRowProps) => {
	useRedrawOn(OVERWRITTEN_PICKER_FIELDS);
	const { options, cover } = categoryOptions(player, configs);
	const icons = useActionIds(options.map(option => option.actionId));
	// A preset or a saved setup can hold an elixir and a scroll of the stat. The first gives the row its icon.
	const pickedIndexes = options.flatMap((option, index) => (option.picked ? [index] : []));
	const pickedIndex = pickedIndexes[0] ?? -1;

	if (!options.length) return null;

	const picked = pickedIndex >= 0 ? options[pickedIndex] : undefined;
	const names = options.map((option, index) => icons[index]?.name || option.text || String(option.value));
	const where = consumableOrderOf(player);

	return (
		<OptionSlot
			icon={picked ? icons[pickedIndex] : undefined}
			overwritten={picked ? overwrittenOf(configs[picked.slot], player, picked.value) : undefined}
			kept={picked ? keptTooltipOf(configs[picked.slot], player, picked.value) : undefined}
			active={!!picked}>
			<ChoiceField<string>
				className="w-full"
				ariaLabel={label}
				{...slotPicks(
					picked ? String(pickedIndex) : NONE,
					pickedIndexes.map(index => names[index]),
				)}
				renderValue={slotValue(
					label,
					option => names[Number(option.value)],
					option =>
						option.value === NONE
							? cover && i18n.t('settings_tab.consumables.covered_by', { name: cover })
							: statDetail(options[Number(option.value)].value, where),
				)}
				options={[
					{ value: NONE, label: i18n.t('settings_tab.rows.none') },
					...options.map((option, index) => ({
						value: String(index),
						label: <OptionName name={names[index]} detail={() => statDetail(option.value, where)} overwritten={option.overwritten} />,
						icon: icons[index],
						tooltipAnchor: actionIdTooltipProps(option.actionId),
					})),
				]}
				onChange={next => pickIn(player, configs, next === NONE ? null : options[Number(next)])}
			/>
		</OptionSlot>
	);
};

/**
 * One stat's elixirs and scrolls as a single pick, named by the stat while nothing is picked, with what already covers it.
 * The field hides only when the filters leave the stat no option. The slots' keepers outlast it, so they still hold a pick
 * as it hides. Picking one clears the other slots, as a second source of the same stat adds nothing (R-0054).
 */
export const CategoryRow = (props: CategoryRowProps) => (
	<>
		{props.configs.map((config, slot) => (
			<SlotKeeper key={slot} player={props.player} config={config} />
		))}
		<CategoryField {...props} />
	</>
);
