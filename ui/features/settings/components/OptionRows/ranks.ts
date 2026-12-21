import type { IconPickerConfig } from '@features/inputs/configs';
import type { Player } from '@sim/player/player';

/**
 * A level's spell rank as it follows the buff's name, such as "Rank 2", for a buff whose levels are its spell ranks.
 * Undefined for any other input, whose higher levels add talents or items instead.
 */
export const rankSuffix = (config: IconPickerConfig<Player<any>, any>, level: number): string | undefined => {
	const label = config.rankLabels?.[level - 1];
	if (!label) return undefined;
	const name = config.label ?? '';
	return name && label.startsWith(name) ? label.slice(name.length).trim() : label;
};
