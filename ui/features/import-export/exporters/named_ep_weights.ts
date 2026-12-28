import type { PseudoStat, Stat } from '@generated/proto/common';
import type { Player } from '@sim/player/player';
import { withAverageHitInDps } from '@sim/proto/equipped_item';
import { UnitStat } from '@sim/proto/stats';

/** Each EP weight under the site's name for its stat, stats sharing a name summed. A stat without a name, or worth nothing, is left out. */
export const namedEpWeights = (
	player: Player<any>,
	stats: Record<Stat, string>,
	pseudoStats: Partial<Record<PseudoStat, string>>,
	shown: (stat: UnitStat, ep: number) => number,
): Record<string, number> => {
	const epValues = withAverageHitInDps(player.getEpWeights(), slot => player.getEquippedItem(slot)?.item.weaponSpeed ?? 0);
	const namesToWeights: Record<string, number> = {};
	UnitStat.getAll().forEach(stat => {
		const statName = stat.isStat() ? stats[stat.getStat()] : (pseudoStats[stat.getPseudoStat()] ?? '');
		if (statName == '') {
			return;
		}
		const weight = shown(stat, epValues.getUnitStat(stat));
		if (weight == 0) {
			return;
		}

		if (namesToWeights[statName]) {
			namesToWeights[statName] += weight;
		} else {
			namesToWeights[statName] = weight;
		}
	});
	return namesToWeights;
};
