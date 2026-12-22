import type { IconEnumPickerConfig } from '@features/inputs/configs';
import { useIconEnumField } from '@features/inputs/hooks/useIconEnumField';
import { keptTooltipOf, overwrittenOf } from '@features/inputs/input';
import i18n from '@i18n/config';
import { actionIdHref } from '@sim/hooks/useActionId';
import { useActionIds } from '@sim/hooks/useActionIds';
import type { Player } from '@sim/player/player';
import { ChoiceField } from '@ui-kit/ChoiceField';
import type { ReactNode } from 'react';

import { NONE, OptionSlot, slotValue, withDetail } from './OptionRow';

export interface ChoiceRowProps<T> {
	player: Player<any>;
	config: IconEnumPickerConfig<Player<any>, T>;
	/** The slot's name; without one the picker's own tooltip names it. */
	label?: string;
	/** Shows the slot's name on a line above it as well, for a slot whose picks do not say what it is for. */
	labelled?: boolean;
	/** What a choice gives, after its name in the list, such as a consumable's stats. */
	detail?: (value: T) => ReactNode;
}

/**
 * One consumable slot or one buff with several choices, as a field whose list opens on a press and names every choice. It
 * writes the same field as the icon picker, with the same hide-and-restore rule.
 */
export const ChoiceRow = <T,>({ player, config, label, labelled = false, detail }: ChoiceRowProps<T>) => {
	const { value, values, shows, pick, hidden, disabled } = useIconEnumField(player, config);
	const offered = values.filter(valueConfig => shows(valueConfig) && !config.equals(valueConfig.value, config.zeroValue));
	const icons = useActionIds(offered.map(valueConfig => valueConfig.actionId));

	if (hidden) return null;

	const pickedIndex = offered.findIndex(valueConfig => config.equals(valueConfig.value, value));
	const name = label ?? config.label ?? config.tooltip ?? '';
	const picked = pickedIndex >= 0;
	const names = offered.map((valueConfig, index) => icons[index]?.name || valueConfig.text || String(valueConfig.value));
	const buff = offered[pickedIndex]?.buffActionId;
	const icon = icons[pickedIndex];

	return (
		<OptionSlot
			label={labelled ? name : undefined}
			labelTooltip={labelled ? config.labelTooltip : undefined}
			icon={icon && buff ? { ...icon, href: actionIdHref(buff) || undefined } : icon}
			overwritten={picked ? overwrittenOf(config, player, value) : undefined}
			kept={picked ? keptTooltipOf(config, player, value) : undefined}
			active={picked}>
			<ChoiceField<string>
				// The select writes the pick it mounted with back when its options change, so new options get a new select.
				key={values.map(valueConfig => Number(shows(valueConfig))).join('')}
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
				onChange={next => pick(next === NONE ? config.zeroValue : offered[Number(next)].value)}
			/>
		</OptionSlot>
	);
};
