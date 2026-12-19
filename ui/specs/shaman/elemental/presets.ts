import * as PresetUtils from '@app/preset_utils';
import { Spec, Stat } from '@generated/proto/common';
import { SavedTalents } from '@generated/proto/ui';
import { onyxiaRangedPlan } from '@sim/proto/sim_tables_auto_gen';
import { Stats } from '@sim/proto/stats';
import { onyxiaDPSEncounterProto } from '@sim/raid/onyxia';

import DefaultsJson from './defaults.siml';
import PreRaidGearJson from './gear_sets/pre_raid.gear.siml';
import PreRaidBudgetGearJson from './gear_sets/pre_raid_budget.gear.siml';

// The spec's defaults, from defaults.siml.
export const Defaults = PresetUtils.specDefaultsFromSettings(Spec.SpecElementalShaman, DefaultsJson);

export const ROTATION_PRESET_DEFAULT = PresetUtils.makePresetAPLRotation('Default', DefaultsJson.player.rotation);

export const Phase1BisGear = PresetUtils.makePresetGear('Phase 1 BiS', DefaultsJson.player.equipment);

export const PreRaidGear = PresetUtils.makePresetGear('Pre-Raid BiS', PreRaidGearJson);

export const PreRaidBudgetGear = PresetUtils.makePresetGear('Pre-Raid Budget', PreRaidBudgetGearJson);

export const DefaultBuild = PresetUtils.makePresetBuildFromSiml('Default', Spec.SpecElementalShaman, DefaultsJson, { gear: Phase1BisGear });

// Measured on the earlier Testing gear with the talents 5500331023001351-05500001-053 over a three minute fight. Hit
// is its value below the 17% cap.
export const DefaultEpWeights = PresetUtils.makePresetEpWeights(
	'Default',
	Stats.fromMap({
		[Stat.StatIntellect]: 0.19,
		[Stat.StatSpirit]: 0.02,
		[Stat.StatSpellDamage]: 1,
		[Stat.StatFireDamage]: 0.31,
		[Stat.StatNatureDamage]: 0.69,
		[Stat.StatSpellPiercing]: 1.81,
		[Stat.StatHitRating]: 1.18,
		[Stat.StatCritRating]: 0.61,
		[Stat.StatHasteRating]: 1.23,
		[Stat.StatMP5]: 0.04,
	}),
);

export const ManaTideTalents = PresetUtils.makePresetTalents('Mana Tide', Defaults.talents);

export const ShamanisticFocusTalents = PresetUtils.makePresetTalents(
	'Shamanistic Focus',
	SavedTalents.create({ talentsString: '4500331023101351-05500001-053' }),
);

export const OnyxiaEncounter = PresetUtils.makePresetEncounter('Onyxia - Ranged', onyxiaDPSEncounterProto(onyxiaRangedPlan()));
