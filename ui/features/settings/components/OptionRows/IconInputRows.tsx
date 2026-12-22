import type { IconEnumPickerConfig, IconPickerConfig } from '@features/inputs/configs';
import type { IconInputConfig } from '@features/inputs/icon_inputs';
import type { Player } from '@sim/player/player';
import { useMemo } from 'react';

import { ChoiceRow } from './ChoiceRow';
import { OptionGrid } from './OptionRow';
import { ToggleRow } from './ToggleRow';

type Row = { kind: 'choice'; config: IconEnumPickerConfig<Player<any>, any> } | { kind: 'toggle'; config: IconPickerConfig<Player<any>, any> };

// An input whose one choice besides none is fixed, such as a pet training trained or not, is on or off: its row writes
// the choice when on and none when off.
const asToggle = (config: IconEnumPickerConfig<Player<any>, any>): IconPickerConfig<Player<any>, boolean> | undefined => {
	if (typeof config.values === 'function' || config.keepWhenHidden) return undefined;
	const choices = config.values.filter(valueConfig => !config.equals(valueConfig.value, config.zeroValue));
	if (choices.length !== 1 || !choices[0].actionId) return undefined;
	const [choice] = choices;
	return {
		type: 'icon',
		id: config.id,
		label: config.label,
		labelTooltip: config.labelTooltip,
		storeField: config.storeField,
		storeSubscribe: config.storeSubscribe,
		actionId: choice.actionId!,
		states: 2,
		showWhen: player => (!config.showWhen || config.showWhen(player)) && (!choice.showWhen || choice.showWhen(player)),
		enableWhen: config.enableWhen,
		getValue: player => !config.equals(config.getValue(player), config.zeroValue),
		setValue: (player, on) => config.setValue(player, on ? choice.value : config.zeroValue),
	} as IconPickerConfig<Player<any>, boolean>;
};

export interface IconInputRowsProps {
	player: Player<any>;
	inputs: ReadonlyArray<IconInputConfig<Player<any>, any>>;
}

/**
 * A spec's own icon inputs, such as a quiver, a pet or a stance: the ones with several choices as labelled fields in one
 * grid, as two of them can offer the same picks for different uses (a warlock's pet and its sacrificed demon), then
 * the on/off ones as rows in another.
 */
export const IconInputRows = ({ player, inputs }: IconInputRowsProps) => {
	const rows = useMemo(
		() =>
			inputs.map((config): Row => {
				if (config.type === 'icon') return { kind: 'toggle', config };
				const toggle = asToggle(config);
				return toggle ? { kind: 'toggle', config: toggle } : { kind: 'choice', config };
			}),
		[inputs],
	);
	const choices = rows.flatMap((row, index) => (row.kind === 'choice' ? [<ChoiceRow key={index} player={player} config={row.config} labelled />] : []));
	const toggles = rows.flatMap((row, index) =>
		row.kind === 'toggle' ? [<ToggleRow key={index} player={player} config={row.config} detail={row.config.labelTooltip} />] : [],
	);
	return (
		<>
			{choices.length > 0 && <OptionGrid testId="icon-input-slots">{choices}</OptionGrid>}
			{toggles.length > 0 && (
				<OptionGrid rows testId="icon-input-rows">
					{toggles}
				</OptionGrid>
			)}
		</>
	);
};
