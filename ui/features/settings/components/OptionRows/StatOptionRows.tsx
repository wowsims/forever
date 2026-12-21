import type { IconEnumPickerConfig, IconPickerConfig, MultiIconPickerConfig } from '@features/inputs/configs';
import { isIconEnumOption, isMultiIconOption, type RenderableStatOptions } from '@features/settings/model/stat_options';
import { usePlayer } from '@sim/context/SimHostContext';
import type { Player } from '@sim/player/player';
import { useMemo } from 'react';

import { ChoiceRow } from './ChoiceRow';
import { GroupRow } from './GroupRow';
import { OptionGrid } from './OptionRow';
import { ToggleRow } from './ToggleRow';

type Item =
	| { kind: 'toggle'; config: IconPickerConfig<Player<any>, any> }
	| { kind: 'choice'; config: IconEnumPickerConfig<Player<any>, any> }
	| { kind: 'group'; config: MultiIconPickerConfig<Player<any>> };

export interface StatOptionRowsProps {
	options: ReadonlyArray<RenderableStatOptions>;
}

/**
 * The buff, party buff or debuff options a section offers: the on/off buffs as rows in one grid, then the buffs with
 * several choices and the groups whose buffs do not stack as fields in another.
 */
export const StatOptionRows = ({ options }: StatOptionRowsProps) => {
	const player = usePlayer();
	const items = useMemo(
		() =>
			options.flatMap((option): Array<Item> => {
				if (isMultiIconOption(option)) {
					const { config } = option;
					if (config.showWhen && !config.showWhen(player)) return [];
					return [{ kind: 'group', config }];
				}
				if (isIconEnumOption(option)) return [{ kind: 'choice', config: option.config }];
				return [{ kind: 'toggle', config: option.config }];
			}),
		[options, player],
	);
	const toggles = items.flatMap((item, index) => (item.kind === 'toggle' ? [<ToggleRow key={index} player={player} config={item.config} />] : []));
	const choices = items.flatMap((item, index) => {
		if (item.kind === 'choice') return [<ChoiceRow key={index} player={player} config={item.config} />];
		if (item.kind === 'group') return [<GroupRow key={index} player={player} label={item.config.label ?? ''} inputs={item.config.inputs} />];
		return [];
	});
	return (
		<>
			{toggles.length > 0 && (
				<OptionGrid rows testId="option-tiles">
					{toggles}
				</OptionGrid>
			)}
			{choices.length > 0 && <OptionGrid testId="option-slots">{choices}</OptionGrid>}
		</>
	);
};
