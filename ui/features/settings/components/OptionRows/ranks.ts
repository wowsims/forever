import type { IconPickerConfig } from '@features/inputs/configs';
import type { Player } from '@sim/player/player';

/**
 * Whether the input counts something rather than having levels, such as Innervates or Mana Tide Totems: one with no cap
 * (`states` 0), or capped at `states - 1` with neither spell ranks nor improving talents behind its higher levels.
 */
export const isCount = (config: IconPickerConfig<Player<any>, any>): boolean =>
	config.states === 0 || (config.states > 2 && !config.rankLabels && config.improvedId == null);

/** The most a count goes up to, or undefined when it has no cap. */
export const countCap = (config: IconPickerConfig<Player<any>, any>): number | undefined => (config.states === 0 ? undefined : config.states - 1);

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
