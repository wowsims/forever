import { iconEnumPickerShown, iconEnumValues, valuePicked } from '@features/inputs/components/ConnectedIconEnumPicker/utils';
import type { IconEnumPickerConfig, IconEnumValueConfig } from '@features/inputs/configs';
import { useConnectedField } from '@features/inputs/hooks/useConnectedField';
import { useHideZeroRestore } from '@features/inputs/hooks/useHideZeroRestore';
import { keptTooltipOf, overwrittenOf } from '@features/inputs/input';
import i18n from '@i18n/config';
import { useActionIds } from '@sim/hooks/useActionIds';
import type { Player } from '@sim/player/player';
import { ChoiceField } from '@ui-kit/ChoiceField';
import type { ReactNode } from 'react';

import { coveredByBuffs } from './covered';
import { NONE, OptionSlot, slotValue, withDetail } from './OptionRow';

export interface ChoiceRowProps<T> {
	player: Player<any>;
	config: IconEnumPickerConfig<Player<any>, T>;
	/** The slot's name; without one the picker's own tooltip names it. */
	label?: string;
	/** Leaves out the consumables the raid buffs that are on already cover, but the pick, and hides the row when none is left. */
	hideCovered?: boolean;
	/** Shows the slot's name on a line above it as well, for a slot whose picks do not say what it is for. */
	labelled?: boolean;
	/** What a choice gives, after its name in the list, such as a consumable's stats. */
	detail?: (value: T) => ReactNode;
}

/**
 * One consumable slot or one buff with several choices, as a field whose list opens on a press and names every choice. It writes the same field as the icon picker, with the same hide-and-restore rule.
 */
export const ChoiceRow = <T,>({ player, config, label, hideCovered = false, labelled = false, detail }: ChoiceRowProps<T>) => {
	const { value, setValue, disabled, revision } = useConnectedField(player, config);
	const shows = (valueConfig: IconEnumValueConfig<Player<any>, T>) => !valueConfig.showWhen || valueConfig.showWhen(player);
	const values = iconEnumValues(config, player);
	const hidden = !iconEnumPickerShown(config, player);
	const { clearStored } = useHideZeroRestore(
		{ value, setValue, hidden: hidden && !config.keepWhenHidden, revision },
		config.zeroValue,
		current => !valuePicked(config, current),
		current => {
			if (values.some(valueConfig => valueConfig.value === current && !shows(valueConfig))) setValue(config.zeroValue);
		},
	);
	// The pick stays offered while the raid buffs cover it, so the row shows it with what overwrites it.
	const offered = values.filter(
		valueConfig =>
			shows(valueConfig) &&
			!config.equals(valueConfig.value, config.zeroValue) &&
			!(hideCovered && !config.equals(valueConfig.value, value) && coveredByBuffs(player, valueConfig.value, [value])),
	);
	const icons = useActionIds(offered.map(valueConfig => valueConfig.actionId));

	if (hidden || (hideCovered && !offered.length)) return null;

	const pickedIndex = offered.findIndex(valueConfig => config.equals(valueConfig.value, value));
	const name = label ?? config.label ?? config.tooltip ?? '';
	const picked = pickedIndex >= 0;
	const names = offered.map((valueConfig, index) => icons[index]?.name || valueConfig.text || String(valueConfig.value));

	return (
		<OptionSlot
			label={labelled ? name : undefined}
			icon={picked ? icons[pickedIndex] : undefined}
			overwritten={picked ? overwrittenOf(config, player, value) : undefined}
			kept={picked ? keptTooltipOf(config, player, value) : undefined}
			active={picked}>
			<ChoiceField<string>
				className="w-full"
				ariaLabel={name}
				value={picked ? String(pickedIndex) : NONE}
				disabled={disabled}
				// The closed list names the pick alone; the open one adds what each choice gives.
				renderValue={slotValue(name, option => names[Number(option.value)])}
				options={[
					{ value: NONE, label: i18n.t('settings_tab.rows.none') },
					...offered.map((valueConfig, index) => ({
						value: String(index),
						label: withDetail(names[index], detail?.(valueConfig.value)),
						icon: icons[index],
					})),
				]}
				onChange={next => {
					clearStored();
					setValue(next === NONE ? config.zeroValue : offered[Number(next)].value);
				}}
			/>
		</OptionSlot>
	);
};
