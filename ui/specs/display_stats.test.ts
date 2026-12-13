import { Class, PseudoStat, Stat } from '@generated/proto/common';
import { PlayerSpecs } from '@sim/player/specs';
import { epChannelsOf, UnitStat } from '@sim/proto/stats';
import type { SpecDefinition } from '@sim/spec_config';
import { describe, expect, it } from 'vitest';

const specs = Object.entries(import.meta.glob<SpecDefinition<any>>('./*/*/spec.ts', { eager: true, import: 'default' }));

const RANGED_ATTACK_STATS = [
	UnitStat.fromStat(Stat.StatRangedAttackPower),
	...[
		PseudoStat.PseudoStatRangedHitPercent,
		PseudoStat.PseudoStatRangedCritPercent,
		PseudoStat.PseudoStatRangedHastePercent,
		PseudoStat.PseudoStatRangedSpeedMultiplier,
	].map(pseudoStat => UnitStat.fromPseudoStat(pseudoStat)),
];

const RATING_CHANNELS: Array<[Stat, Array<PseudoStat>]> = [
	[Stat.StatHitRating, [PseudoStat.PseudoStatMeleeHitPercent, PseudoStat.PseudoStatRangedHitPercent, PseudoStat.PseudoStatSpellHitPercent]],
	[Stat.StatCritRating, [PseudoStat.PseudoStatMeleeCritPercent, PseudoStat.PseudoStatRangedCritPercent, PseudoStat.PseudoStatSpellCritPercent]],
	[Stat.StatHasteRating, [PseudoStat.PseudoStatMeleeHastePercent, PseudoStat.PseudoStatRangedHastePercent, PseudoStat.PseudoStatSpellHastePercent]],
];

describe('displayStats', () => {
	it.each(specs)('%s shows a channel of each hit, crit and haste rating its EP weighs', (_file, def) => {
		const shown = epChannelsOf(def.displayStats);
		const unshown = RATING_CHANNELS.filter(([rating, channels]) => def.epStats.includes(rating) && !channels.some(channel => shown.includes(channel)));
		expect(unshown.map(([rating]) => UnitStat.fromStat(rating).getKey())).toEqual([]);
	});

	it.each(specs.filter(([, def]) => PlayerSpecs.fromProto(def.spec).classID !== Class.ClassHunter))('%s lists no ranged attack stat', (_file, def) => {
		const ranged = def.displayStats.filter(stat => RANGED_ATTACK_STATS.some(rangedStat => rangedStat.equals(stat)));
		expect(ranged.map(stat => stat.getKey())).toEqual([]);
	});
});
