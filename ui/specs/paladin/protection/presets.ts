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
import OffensiveBisGear from './gear_sets/offensive_bis.gear.siml';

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
	tooltip: 'Phase 1 raid gear with 455 defense and 8.3% melee hit on a Human.',
});

export const GEAR_OFFENSIVE_BIS = PresetUtils.makePresetGear('BiS', OffensiveBisGear, {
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
			[Stat.StatStamina]: 0.182,
			[Stat.StatHP5]: 0,
			[Stat.StatStrength]: 1.725,
			[Stat.StatSpellDamage]: 4.888,
			[Stat.StatHolyDamage]: 4.888,
			[Stat.StatAgility]: 22.661,
			[Stat.StatAttackPower]: 0.456,
			[Stat.StatHitRating]: 1.548,
			[Stat.StatHasteRating]: 5.321,
			[Stat.StatCritRating]: 3.39,
			[Stat.StatArmorPenetration]: 0.068,
			[Stat.StatExpertiseRating]: 12.646,
			[Stat.StatDefenseRating]: 45.773,
			[Stat.StatBlockRating]: 24.147,
			[Stat.StatBlockValue]: 19.534,
			[Stat.StatDodgeRating]: 28.084,
			[Stat.StatParryRating]: 23.256,
			[Stat.StatArmor]: 0.998,
			[Stat.StatBonusArmor]: 0.998,
			[Stat.StatArmorNoMods]: 0.897,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 5.866,
			[PseudoStat.PseudoStatMainHandWeaponSkill]: 5.756,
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

export const OffensiveBisBuild = PresetUtils.makePresetBuild('BiS', {
	group: 'Offensive',
	gear: GEAR_OFFENSIVE_BIS,
	talents: DefaultTalents,
	rotation: APL_PRESET,
});
