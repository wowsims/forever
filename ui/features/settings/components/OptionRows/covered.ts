import { coveredByOtherPicks } from '@features/settings/model/consumables';
import type { Player } from '@sim/player/player';
import { Database } from '@sim/proto/database';

/**
 * Whether the raid buffs that are on and the other elixirs and scrolls picked already give as much of everything the
 * consumable with this id gives. `replaced` names the picks it would take the place of.
 */
export const coveredByBuffs = (player: Player<any>, value: unknown, replaced: ReadonlyArray<unknown> = []): boolean => {
	const db = Database.getSync();
	const consumable = typeof value === 'number' && value ? db.getConsumable(value) : undefined;
	return !!consumable && coveredByOtherPicks(player, consumable, db, replaced);
};
