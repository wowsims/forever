import * as PresetUtils from '@app/preset_utils';
import { Spec, Stat } from '@generated/proto/common';
import { onyxiaRangedPlan } from '@sim/proto/sim_tables_auto_gen';
import { Stats } from '@sim/proto/stats';
import { onyxiaDPSEncounterProto } from '@sim/raid/onyxia';

import DefaultsJson from './defaults.siml';
import PreRaidGearJson from './gear_sets/pre_raid.gear.siml';

// The spec's defaults, from defaults.siml.
export const Defaults = PresetUtils.specDefaultsFromSettings(Spec.SpecBalanceDruid, DefaultsJson);

export const StandardRotation = PresetUtils.makePresetAPLRotation('Default', DefaultsJson.player.rotation);

export const StandardTalents = PresetUtils.makePresetTalents('Moonkin', Defaults.talents);

export const Phase1BisGear = PresetUtils.makePresetGear('Phase 1 BiS', DefaultsJson.player.equipment);

export const PreRaidGear = PresetUtils.makePresetGear('Pre-Raid BiS', PreRaidGearJson);

export const DefaultBuild = PresetUtils.makePresetBuildFromSiml('Default', Spec.SpecBalanceDruid, DefaultsJson, { gear: Phase1BisGear });

// Measured with the sim's stat weights on the default build in the Pre-Raid BiS gear.
export const DefaultEpWeights = PresetUtils.makePresetEpWeights(
	'Pre-Raid BiS',
	Stats.fromMap({
		[Stat.StatIntellect]: 0.23,
		[Stat.StatSpirit]: 0.02,
		[Stat.StatSpellDamage]: 1,
		[Stat.StatArcaneDamage]: 0.62,
		[Stat.StatNatureDamage]: 0.38,
		[Stat.StatHitRating]: 1.15,
		[Stat.StatCritRating]: 0.72,
		[Stat.StatHasteRating]: 1,
		[Stat.StatMP5]: 0.08,
	}),
);

export const OnyxiaEncounter = PresetUtils.makePresetEncounter('Onyxia - Ranged', onyxiaDPSEncounterProto(onyxiaRangedPlan()));
