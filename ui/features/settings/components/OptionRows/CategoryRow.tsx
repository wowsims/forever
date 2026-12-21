import { iconEnumPickerShown, iconEnumValues, valuePicked } from '@features/inputs/components/ConnectedIconEnumPicker/utils';
import type { IconEnumPickerConfig } from '@features/inputs/configs';
import { useConnectedField } from '@features/inputs/hooks/useConnectedField';
import { useHideZeroRestore } from '@features/inputs/hooks/useHideZeroRestore';
import { keptTooltipOf, overwrittenOf } from '@features/inputs/input';
import { OVERWRITTEN_PICKER_FIELDS } from '@features/settings/model/consumables';
import i18n from '@i18n/config';
import { useActionIds } from '@sim/hooks/useActionIds';
import { useStoreField } from '@sim/hooks/useStoreField';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import type { Player } from '@sim/player/player';
import { consumableOrderOf } from '@sim/settings/consumables';
import { batch } from '@sim/state/batch';
import { ChoiceField } from '@ui-kit/ChoiceField';

import { consumableStats } from './consumable_stats';
import { coveredByBuffs } from './covered';
import { NONE, OptionSlot, slotValue, statDetail, withDetail } from './OptionRow';

type EnumConfig = IconEnumPickerConfig<Player<any>, any>;

/** A slot's hide-and-restore rule with no control of its own, for a slot another row picks for. */
const SlotKeeper = ({ player, config }: { player: Player<any>; config: EnumConfig }) => {
	const { value, setValue, revision } = useConnectedField(player, config);
	const hidden = !iconEnumPickerShown(config, player);
	useHideZeroRestore({ value, setValue, hidden: hidden && !config.keepWhenHidden, revision }, config.zeroValue, current => !valuePicked(config, current));
	return null;
};

/**
 * Every slot's options, each with the slot it is picked in, but those the raid buffs that are on and the elixirs and
 * scrolls picked in other stats already cover. A slot's pick stays, so the row shows it with what overwrites it.
 */
export const categoryOptions = (player: Player<any>, configs: ReadonlyArray<EnumConfig>) => {
	const picks = configs.map(config => config.getValue(player));
	return configs.flatMap((config, slot) => {
		if (!iconEnumPickerShown(config, player)) return [];
		return iconEnumValues(config, player)
			.filter(valueConfig => (!valueConfig.showWhen || valueConfig.showWhen(player)) && !config.equals(valueConfig.value, config.zeroValue))
			.filter(valueConfig => config.equals(valueConfig.value, picks[slot]) || !coveredByBuffs(player, valueConfig.value, picks))
			.map(valueConfig => ({ slot, value: valueConfig.value, actionId: valueConfig.actionId, text: valueConfig.text }));
	});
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

const categoryPicked = (player: Player<any>, configs: ReadonlyArray<EnumConfig>) => configs.some(config => valuePicked(config, config.getValue(player)));

export interface Category {
	/** The slots that give this stat, such as an elixir group and a scroll group, each picked on its own in the sim. */
	configs: ReadonlyArray<EnumConfig>;
	label: string;
}

export interface CategoryRowProps extends Category {
	player: Player<any>;
	/** Shows the field only while something is picked in it; `AddCategoryField` offers it otherwise. */
	onlyPicked?: boolean;
	/** Called when None is picked, so a field the add list put up goes back into it. */
	onCleared?: () => void;
	/** Opens the list as the field shows, for a field the add list just put up. */
	openOnShow?: boolean;
}

/**
 * One stat's elixirs and scrolls as a single pick. The choices list every slot's options but those the raid buffs that
 * are on and the picks of other stats already cover, and the row hides when none is left. Picking one clears the other slots, as a second source of
 * the same stat adds nothing (R-0054).
 */
export const CategoryRow = ({ player, configs, label, onlyPicked = false, onCleared, openOnShow = false }: CategoryRowProps) => {
	useStoreSubscribe(useStoreField(OVERWRITTEN_PICKER_FIELDS)!, () => ({}));
	const options = categoryOptions(player, configs);
	const icons = useActionIds(options.map(option => option.actionId));
	const pickedIndex = options.findIndex(option => configs[option.slot].equals(configs[option.slot].getValue(player), option.value));

	const keepers = configs.map((config, slot) => <SlotKeeper key={slot} player={player} config={config} />);
	if (!options.length || (onlyPicked && pickedIndex < 0)) return <>{keepers}</>;

	const picked = pickedIndex >= 0 ? options[pickedIndex] : undefined;
	const pick = (next: string) => {
		pickIn(player, configs, next === NONE ? null : options[Number(next)]);
		if (next === NONE) onCleared?.();
	};
	const names = options.map((option, index) => icons[index]?.name || option.text || String(option.value));
	const where = consumableOrderOf(player);

	return (
		<>
			{keepers}
			<OptionSlot
				icon={picked ? icons[pickedIndex] : undefined}
				overwritten={picked ? overwrittenOf(configs[picked.slot], player, picked.value) : undefined}
				kept={picked ? keptTooltipOf(configs[picked.slot], player, picked.value) : undefined}
				active={!!picked}>
				<ChoiceField<string>
					className="w-full"
					ariaLabel={label}
					value={picked ? String(pickedIndex) : NONE}
					defaultOpen={openOnShow}
					// The closed list names the pick alone; the open one adds what each elixir or scroll gives.
					renderValue={slotValue(label, option => names[Number(option.value)])}
					options={[
						{ value: NONE, label: i18n.t('settings_tab.rows.none') },
						...options.map((option, index) => ({
							value: String(index),
							label: withDetail(names[index], statDetail(consumableStats(option.value, where))),
							icon: icons[index],
						})),
					]}
					onChange={pick}
				/>
			</OptionSlot>
		</>
	);
};

/** The categories with nothing picked that still offer something. */
export const emptyCategories = (player: Player<any>, categories: ReadonlyArray<Category>) =>
	categories.filter(category => !categoryPicked(player, category.configs) && categoryOptions(player, category.configs).length > 0);

export interface AddCategoryFieldProps {
	player: Player<any>;
	/** The categories it may offer; those with a pick, or no option left, it leaves out. */
	categories: ReadonlyArray<Category>;
	/** Puts up the category's own field, empty, for its elixir or scroll to be picked there. */
	onAdd: (category: Category) => void;
}

/** One list of the stats that `CategoryRow` with `onlyPicked` leaves out. A pick puts up that stat's own field. */
export const AddCategoryField = ({ player, categories, onAdd }: AddCategoryFieldProps) => {
	useStoreSubscribe(useStoreField(OVERWRITTEN_PICKER_FIELDS)!, () => ({}));
	const empty = emptyCategories(player, categories);
	if (!empty.length) return null;
	const label = i18n.t('settings_tab.consumables.add_elixir');
	return (
		<OptionSlot icon={undefined} active={false}>
			<ChoiceField<string>
				className="w-full"
				ariaLabel={label}
				value={NONE}
				placeholder={<span className="text-muted">{label}</span>}
				options={empty.map((category, index) => ({ value: String(index), label: category.label }))}
				onChange={next => onAdd(empty[Number(next)])}
			/>
		</OptionSlot>
	);
};
