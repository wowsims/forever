import * as PresetUtils from '@app/preset_utils';
import { PseudoStat, Spec, Stat } from '@generated/proto/common';
import { SavedTalents } from '@generated/proto/ui';
import { onyxiaMeleePlan } from '@sim/proto/sim_tables_auto_gen';
import { Stats } from '@sim/proto/stats';
import { onyxiaDPSEncounterProto } from '@sim/raid/onyxia';

import DefaultsJson from './defaults.siml';
import PreRaidGearJson from './gear_sets/pre_raid.gear.siml';

// The spec's defaults, from defaults.siml.
export const Defaults = PresetUtils.specDefaultsFromSettings(Spec.SpecEnhancementShaman, DefaultsJson);

export const ROTATION_PRESET_DEFAULT = PresetUtils.makePresetAPLRotation('Default', DefaultsJson.player.rotation);

export const Phase1BisGear = PresetUtils.makePresetGear('Phase 1 BiS', DefaultsJson.player.equipment);

export const PreRaidGear = PresetUtils.makePresetGear('Pre-Raid BiS', PreRaidGearJson);

export const DefaultBuild = PresetUtils.makePresetBuildFromSiml('Default', Spec.SpecEnhancementShaman, DefaultsJson, { gear: Phase1BisGear });

export const StandardTalents = {
	name: 'Standard',
	data: SavedTalents.create({
		talentsString: DefaultsJson.player.talentsString,
	}),
};

// Measured over a three minute fight on a pre-raid set at the 8% melee hit cap, where more hit adds only spell hit, so
// hit is measured with 40 hit rating taken off, for its value below the cap.
export const PreRaidEpWeights = PresetUtils.makePresetEpWeights(
	'Pre-Raid BiS',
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

export const OnyxiaEncounter = PresetUtils.makePresetEncounter('Onyxia - Melee', onyxiaDPSEncounterProto(onyxiaMeleePlan()));
