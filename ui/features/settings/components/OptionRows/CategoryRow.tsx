import type { IconEnumPickerConfig } from '@features/inputs/configs';
import { useIconEnumField } from '@features/inputs/hooks/useIconEnumField';
import { iconEnumValues, inputPicked, offeredIconEnumValues } from '@features/inputs/icon_input_values';
import { keptTooltipOf, overwrittenOf } from '@features/inputs/input';
import { coveredByBuffs, OVERWRITTEN_PICKER_FIELDS } from '@features/settings/model/consumables';
import i18n from '@i18n/config';
import { useActionIds } from '@sim/hooks/useActionIds';
import { useRedrawOn } from '@sim/hooks/useRedrawOn';
import type { Player } from '@sim/player/player';
import { actionIdTooltipProps } from '@sim/proto/action_id/tooltip_data';
import { consumableOrderOf } from '@sim/settings/consumables';
import { batch } from '@sim/state/batch';
import { ChoiceField } from '@ui-kit/ChoiceField';
import { useEffect, useRef } from 'react';

import { AddSlot, NONE, OptionName, OptionSlot, slotPicks, slotValue, statDetail } from './OptionRow';

type EnumConfig = IconEnumPickerConfig<Player<any>, any>;

/** A slot's hide-and-restore rule with no control of its own, for a slot another row picks for. */
const SlotKeeper = ({ player, config }: { player: Player<any>; config: EnumConfig }) => {
	useIconEnumField(player, config);
	return null;
};

/**
 * Every slot's options, each with the slot it is picked in, but those the raid buffs that are on and the elixirs and
 * scrolls picked in other stats already cover. A slot's pick stays, so the row shows it with what overwrites it.
 */
export const categoryOptions = (player: Player<any>, configs: ReadonlyArray<EnumConfig>) => {
	const picks = configs.map(config => config.getValue(player));
	const covered = coveredByBuffs(player, picks);
	return configs.flatMap((config, slot) =>
		offeredIconEnumValues(config, player)
			.filter(valueConfig => config.equals(valueConfig.value, picks[slot]) || !covered(valueConfig.value))
			.map(valueConfig => ({ slot, value: valueConfig.value, actionId: valueConfig.actionId, text: valueConfig.text })),
	);
};

type CategoryOption = ReturnType<typeof categoryOptions>[number];

// Writes the option into its slot and clears the category's other slots, as a second source of the same stat adds nothing.
const pickIn = (player: Player<any>, configs: ReadonlyArray<EnumConfig>, chosen: CategoryOption | null) =>
	batch(() => {
		configs.forEach((config, slot) => {
			const value = chosen && chosen.slot === slot ? chosen.value : config.zeroValue;
			if (!config.equals(config.getValue(player), value)) config.setValue(player, value);
		});
	});

const categoryPicked = (player: Player<any>, configs: ReadonlyArray<EnumConfig>) => configs.some(config => inputPicked(config, player));

export interface Category {
	/** The slots that give this stat, such as an elixir group and a scroll group, each picked on its own in the sim. */
	configs: ReadonlyArray<EnumConfig>;
	label: string;
}

export interface CategoryRowProps extends Category {
	player: Player<any>;
	/** The add list put the field up: it shows with nothing picked, and its list opens as it shows. */
	added: boolean;
	/** Called once an added field has a pick, or None is picked in it: from then on it shows only while the stat has a pick. */
	onSettled: () => void;
}

const CategoryField = ({ player, configs, label, added, onSettled }: CategoryRowProps) => {
	useRedrawOn(OVERWRITTEN_PICKER_FIELDS);
	const options = categoryOptions(player, configs);
	const icons = useActionIds(options.map(option => option.actionId));
	// A preset or a saved setup can hold an elixir and a scroll of the stat. The first gives the row its icon.
	const pickedIndexes = options.flatMap((option, index) => (configs[option.slot].equals(configs[option.slot].getValue(player), option.value) ? [index] : []));
	const pickedIndex = pickedIndexes[0] ?? -1;

	// The list opens as the add list puts the field up, and not again when raid buffs take the options away and back.
	const opened = useRef(false);
	useEffect(() => {
		opened.current = added;
	}, [added]);
	// The add list keeps a stat's field up only until the stat has a pick, so a loaded setup that takes the pick away takes
	// the field too.
	useEffect(() => {
		if (added && pickedIndex >= 0) onSettled();
	});

	if (!options.length || (!added && pickedIndex < 0)) return null;

	const picked = pickedIndex >= 0 ? options[pickedIndex] : undefined;
	const pick = (next: string) => {
		pickIn(player, configs, next === NONE ? null : options[Number(next)]);
		if (next === NONE) onSettled();
	};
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
				defaultOpen={added && !opened.current}
				// The closed list names the pick alone; the open one adds what each elixir or scroll gives.
				renderValue={slotValue(label, option => names[Number(option.value)])}
				options={[
					{ value: NONE, label: i18n.t('settings_tab.rows.none') },
					...options.map((option, index) => ({
						value: String(index),
						label: <OptionName name={names[index]} detail={() => statDetail(option.value, where)} />,
						icon: icons[index],
						tooltipAnchor: actionIdTooltipProps(option.actionId),
					})),
				]}
				onChange={pick}
			/>
		</OptionSlot>
	);
};

/**
 * One stat's elixirs and scrolls as a single pick. The choices list every slot's options but those the raid buffs that
 * are on and the picks of other stats already cover, and the field hides when none is left, or while nothing is picked
 * and the add list did not put it up. The slots' keepers outlast it, so they still hold a pick as it hides. Picking one
 * clears the other slots, as a second source of the same stat adds nothing (R-0054).
 */
export const CategoryRow = (props: CategoryRowProps) => (
	<>
		{props.configs.map((config, slot) => (
			<SlotKeeper key={slot} player={props.player} config={config} />
		))}
		<CategoryField {...props} />
	</>
);

// The categories with nothing picked that still offer something. `sole` is the option of a category the database has only
// one for, counted before the filters, so they never change what the list calls it.
const emptyCategories = (player: Player<any>, categories: ReadonlyArray<Category>) =>
	categories.flatMap(category => {
		const { configs } = category;
		const [first] = categoryPicked(player, configs) ? [] : categoryOptions(player, configs);
		if (!first) return [];
		const all = configs.flatMap(config => iconEnumValues(config, player).filter(({ value }) => !config.equals(value, config.zeroValue)));
		return [{ category, sole: all.length === 1 ? first : undefined }];
	});

export interface AddCategoryFieldProps {
	player: Player<any>;
	/** The categories it may offer; those with a pick, or no option left, it leaves out. */
	categories: ReadonlyArray<Category>;
	/** Puts up the category's own field, empty, for its elixir or scroll to be picked there. */
	onAdd: (category: Category) => void;
}

/**
 * One list of the stats whose `CategoryRow` is not on the page. A pick puts up that stat's own field. A category the
 * database has only one option for goes by that option's name, and picking it turns it on: "Gift of Arthas" says more than
 * "Shadow Resistance".
 */
export const AddCategoryField = ({ player, categories, onAdd }: AddCategoryFieldProps) => {
	useRedrawOn(OVERWRITTEN_PICKER_FIELDS);
	const empty = emptyCategories(player, categories);
	const icons = useActionIds(empty.map(({ sole }) => sole?.actionId));
	if (!empty.length) return null;
	const where = consumableOrderOf(player);
	return (
		<AddSlot
			label={i18n.t('settings_tab.consumables.add_elixir')}
			options={empty.map(({ category, sole }, index) =>
				sole
					? {
							label: <OptionName name={icons[index]?.name || category.label} detail={() => statDetail(sole.value, where)} />,
							icon: icons[index],
							tooltipAnchor: actionIdTooltipProps(sole.actionId),
						}
					: { label: category.label },
			)}
			onAdd={index => {
				const { category, sole } = empty[index];
				if (sole) pickIn(player, category.configs, sole);
				else onAdd(category);
			}}
		/>
	);
};
