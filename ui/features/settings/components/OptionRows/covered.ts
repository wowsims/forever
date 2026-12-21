import { coveredByRaidBuffs } from '@features/settings/model/consumables';
import type { Player } from '@sim/player/player';
import { Database } from '@sim/proto/database';

/** Whether the raid buffs that are on already give as much of everything the consumable with this id gives. */
export const coveredByBuffs = (player: Player<any>, value: unknown): boolean => {
	const consumable = typeof value === 'number' && value ? Database.getSync().getConsumable(value) : undefined;
	return !!consumable && coveredByRaidBuffs(player, consumable);
};
