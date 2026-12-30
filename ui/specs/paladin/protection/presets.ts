import * as PresetUtils from '@app/preset_utils';
import { PseudoStat, Spec, Stat } from '@generated/proto/common';
import { Stats } from '@sim/proto/stats';
import { onyxiaPresetEncounter } from '@sim/raid/onyxia';
import { umbrinothPresetEncounter } from '@sim/raid/umbrinoth';

import DefaultApl from './apls/default.apl.siml';
import DefaultsJson from './defaults.siml';
import BalancedBisGear from './gear_sets/balanced_bis.gear.siml';
import BalancedPreBisGear from './gear_sets/balanced_prebis.gear.siml';
import DefaultGear from './gear_sets/default.gear.siml';
import OffensivePreBisGear from './gear_sets/offensive_prebis.gear.siml';

// The spec's defaults, from defaults.siml.
export const Defaults = PresetUtils.specDefaultsFromSettings(Spec.SpecProtectionPaladin, DefaultsJson);

export const APL_PRESET = PresetUtils.makePresetAPLRotation('Default', DefaultApl);

export const GEAR_DEFAULT = PresetUtils.makePresetGear('Default', DefaultGear, {
	devOnly: true,
	tooltip: 'Level 60 blues from dungeons, quests, reputations and crafting. A placeholder until the Phase 1 gear is known.',
});

export const GEAR_BALANCED_PREBIS = PresetUtils.makePresetGear('Pre-BiS', BalancedPreBisGear, {
	group: 'Balanced',
	tooltip: 'Below the defense cap, sturdy, with high damage and threat.',
});

export const GEAR_BALANCED_BIS = PresetUtils.makePresetGear('BiS', BalancedBisGear, {
	group: 'Balanced',
	tooltip: 'Phase 1 raid gear with 440 defense and 8.3% melee hit on a Human.',
});

export const GEAR_OFFENSIVE_PREBIS = PresetUtils.makePresetGear('Pre-BiS', OffensivePreBisGear, {
	group: 'Offensive',
	tooltip: 'Built for damage and threat at the cost of more damage taken.',
});

export const UmbrinothEncounter = umbrinothPresetEncounter();
export const OnyxiaEncounter = onyxiaPresetEncounter();

// Restore Defaults and a fresh session load the Umbrinoth encounter and its healing model.
export const UmbrinothDefaultBuild = PresetUtils.makePresetBuild('Umbrinoth', { encounter: UmbrinothEncounter });

export const DefaultTalents = PresetUtils.makePresetTalents('Default', Defaults.talents);

// Measured on Umbrinoth with the default talents and rotation. Each set adds threat EP relative to Strength
// and damage taken EP relative to Armor. Both sets reach the melee hit cap, so hit measures the gain above it.
export const BalancedPreBisEpWeights = PresetUtils.makePresetEpWeights(
	'Pre-BiS - Balanced',
	Stats.fromMap(
		{
			[Stat.StatStamina]: 0.335,
			[Stat.StatHP5]: 0,
			[Stat.StatStrength]: 1.411,
			[Stat.StatSpellDamage]: 4.245,
			[Stat.StatHolyDamage]: 4.245,
			[Stat.StatAgility]: 13.799,
			[Stat.StatAttackPower]: 0.455,
			[Stat.StatHitRating]: 1.718,
			[Stat.StatHasteRating]: 4.022,
			[Stat.StatCritRating]: 3.075,
			[Stat.StatArmorPenetration]: 0.065,
			[Stat.StatExpertiseRating]: 14.777,
			[Stat.StatDefenseRating]: 30.344,
			[Stat.StatBlockRating]: 5.773,
			[Stat.StatBlockValue]: 11.271,
			[Stat.StatDodgeRating]: 15.582,
			[Stat.StatParryRating]: 12.897,
			[Stat.StatArmor]: 0.998,
			[Stat.StatBonusArmor]: 0.998,
			[Stat.StatArmorNoMods]: 0.895,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 5.845,
			[PseudoStat.PseudoStatMainHandWeaponSkill]: 11.357,
		},
	),
);

export const BalancedBisEpWeights = PresetUtils.makePresetEpWeights(
	'BiS - Balanced',
	Stats.fromMap(
		{
			[Stat.StatStamina]: 0.169,
			[Stat.StatHP5]: 0,
			[Stat.StatStrength]: 1.801,
			[Stat.StatSpellDamage]: 4.596,
			[Stat.StatHolyDamage]: 4.596,
			[Stat.StatAgility]: 22.164,
			[Stat.StatAttackPower]: 0.461,
			[Stat.StatHitRating]: 1.05,
			[Stat.StatHasteRating]: 5.453,
			[Stat.StatCritRating]: 3.225,
			[Stat.StatArmorPenetration]: 0.082,
			[Stat.StatExpertiseRating]: 10.461,
			[Stat.StatDefenseRating]: 46.062,
			[Stat.StatBlockRating]: 22.405,
			[Stat.StatBlockValue]: 19.455,
			[Stat.StatDodgeRating]: 26.863,
			[Stat.StatParryRating]: 21.991,
			[Stat.StatArmor]: 0.998,
			[Stat.StatBonusArmor]: 0.998,
			[Stat.StatArmorNoMods]: 0.894,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 6.106,
			[PseudoStat.PseudoStatMainHandWeaponSkill]: 6.989,
		},
	),
);

export const BalancedPreBisBuild = PresetUtils.makePresetBuild('Pre-BiS', {
	group: 'Balanced',
	gear: GEAR_BALANCED_PREBIS,
	talents: DefaultTalents,
	rotation: APL_PRESET,
	epWeights: BalancedPreBisEpWeights,
});

export const BalancedBisBuild = PresetUtils.makePresetBuild('BiS', {
	group: 'Balanced',
	gear: GEAR_BALANCED_BIS,
	talents: DefaultTalents,
	rotation: APL_PRESET,
	epWeights: BalancedBisEpWeights,
});

export const OffensivePreBisBuild = PresetUtils.makePresetBuild('Pre-BiS', {
	group: 'Offensive',
	gear: GEAR_OFFENSIVE_PREBIS,
	talents: DefaultTalents,
	rotation: APL_PRESET,
});
