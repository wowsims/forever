import * as PresetUtils from '@app/preset_utils';
import { PseudoStat, Spec, Stat } from '@generated/proto/common';
import { SavedTalents } from '@generated/proto/ui';
import { Stats } from '@sim/proto/stats';

import DefaultBuildJson from './builds/default.build.json';

// The spec's defaults, from the Default build.
export const Defaults = PresetUtils.specDefaultsFromSettings(Spec.SpecEnhancementShaman, DefaultBuildJson);

export const ROTATION_PRESET_DEFAULT = PresetUtils.makePresetAPLRotation('Default', DefaultBuildJson.player.rotation);

export const DefaultGear = PresetUtils.makePresetGear('Default', DefaultBuildJson.player.equipment);

export const DefaultBuild = PresetUtils.makePresetBuildFromJSON('Default', Spec.SpecEnhancementShaman, DefaultBuildJson, { gear: DefaultGear });

export const StandardTalents = {
	name: 'Standard',
	data: SavedTalents.create({
		talentsString: DefaultBuildJson.player.talentsString,
	}),
};

// Measured on the Default build over a three minute fight. The gear sits at the 8% melee hit cap, where more hit adds
// only spell hit, so hit is measured with 40 hit rating taken off, for its value below the cap.
export const PreBiSEpWeights = PresetUtils.makePresetEpWeights(
	'Pre-BiS',
	Stats.fromMap(
		{
			[Stat.StatStrength]: 2.2,
			[Stat.StatAgility]: 1.54,
			[Stat.StatIntellect]: 2.21,
			[Stat.StatSpirit]: 0.28,
			[Stat.StatAttackPower]: 1,
			[Stat.StatHitRating]: 7.7,
			[Stat.StatCritRating]: 2.91,
			[Stat.StatHasteRating]: 2.52,
			[Stat.StatExpertiseRating]: 5.02,
			[Stat.StatArmorPenetration]: 0.39,
			[Stat.StatSpellDamage]: 1.38,
			[Stat.StatFireDamage]: 0.69,
			[Stat.StatNatureDamage]: 0.69,
			[Stat.StatSpellPiercing]: 3.09,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 14.44,
		},
	),
);
