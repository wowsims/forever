import * as PresetUtils from '@app/preset_utils';
import { APLRotation_Type as APLRotationType } from '@generated/proto/apl';
import { PseudoStat, Spec, Stat } from '@generated/proto/common';
import * as Mechanics from '@sim/constants/mechanics';
import { Stats } from '@sim/proto/stats';

import DefaultApl from './apls/default.apl.siml';
import HolyShockApl from './apls/holy_shock.apl.siml';
import UwSorSofApl from './apls/uw_sor_sof.apl.siml';
import HolyShockBuildJson from './builds/holy_shock.siml';
import UnsealedWrathBuildJson from './builds/unsealed_wrath.siml';
import DefaultsJson from './defaults.siml';
import UnsealedWrathGear from './gear_sets/default.gear.siml';
import HolyShockGear from './gear_sets/holy_shock.gear.siml';
import HolyShockItemSwapGear from './gear_sets/holy_shock_item_swap.gear.siml';
import P1HolyShockGear from './gear_sets/p1_holy_shock.gear.siml';
import P1RealisticHolyShockGear from './gear_sets/p1_realistic_holy_shock.gear.siml';
import P1RealisticUnsealedWrathGear from './gear_sets/p1_realistic_unsealed_wrath.gear.siml';
import P1UnsealedWrathGear from './gear_sets/p1_unsealed_wrath.gear.siml';

// The spec's defaults, from defaults.siml.
export const Defaults = PresetUtils.specDefaultsFromSettings(Spec.SpecRetributionPaladin, DefaultsJson);

export const HolyShockAplPreset = PresetUtils.makePresetAPLRotation('Holy Shock', HolyShockApl);
export const DefaultAplPreset = PresetUtils.makePresetAPLRotation('Default', DefaultApl);
export const UwSorSofAplPreset = PresetUtils.makePresetAPLRotation('Unsealed Wrath SoR/SoF', UwSorSofApl);

export const SimpleRotation = PresetUtils.makePresetSimpleRotation('Simple', Spec.SpecRetributionPaladin, Defaults.simpleRotation!);

// Pre-raid sets: dungeon drops, quest and vendor rewards, the Soulforge set, BoE world drops, at most two crafted
// pieces and at most one battleground reputation reward.
export const HolyShockGearPreset = PresetUtils.makePresetGear('Pre-BiS', HolyShockGear, {
	group: 'Holy Shock',
	tooltip: 'Pre-raid gear for Holy Shock.',
});
export const UnsealedWrathGearPreset = PresetUtils.makePresetGear('Pre-BiS', UnsealedWrathGear, {
	group: 'Unsealed Wrath',
	tooltip: 'Pre-raid gear for Unsealed Wrath.',
});

export const P1HolyShockGearPreset = PresetUtils.makePresetGear('P1 BiS', P1HolyShockGear, {
	group: 'Holy Shock',
	tooltip: 'Phase 1 raid gear for a Human Holy Shock Paladin.',
});
export const P1UnsealedWrathGearPreset = PresetUtils.makePresetGear('P1 BiS', P1UnsealedWrathGear, {
	group: 'Unsealed Wrath',
	tooltip: 'Phase 1 raid gear for a Human Retribution Paladin.',
});

// The best sets with five pieces of Justice Battlegear, nothing above item level 72 and at most two items from one raid
// boss.
export const P1RealisticHolyShockGearPreset = PresetUtils.makePresetGear('P1 Realistic', P1RealisticHolyShockGear, {
	group: 'Holy Shock',
	tooltip: 'Phase 1 gear for Holy Shock with the Justice Battlegear 5-piece, no item level 75 drops and at most two items per raid boss.',
});
export const P1RealisticUnsealedWrathGearPreset = PresetUtils.makePresetGear('P1 Realistic', P1RealisticUnsealedWrathGear, {
	group: 'Unsealed Wrath',
	tooltip: 'Phase 1 gear for Unsealed Wrath with the Justice Battlegear 5-piece, no item level 75 drops and at most two items per raid boss.',
});

// The Manual Crowd Pummeler, which the Holy Shock APL uses when item swap is on.
export const HolyShockItemSwap = PresetUtils.makePresetItemSwapGear('Holy Shock', HolyShockItemSwapGear);

// Simmed with the build's talents and consumables on the P1 BiS gear set, with melee hit and expertise lowered to 1%
// under their 8% and 6.5% caps. The set itself passes the hit cap and is just under the expertise cap.
export const HolyShockEpWeights = PresetUtils.makePresetEpWeights(
	'Holy Shock',
	Stats.fromMap(
		{
			[Stat.StatStrength]: 2.4,
			[Stat.StatAgility]: 1.64,
			[Stat.StatIntellect]: 0.97,
			[Stat.StatSpellDamage]: 1.76,
			[Stat.StatHolyDamage]: 1.76,
			[Stat.StatSpellPiercing]: 0.17,
			[Stat.StatAttackPower]: 1,
			[Stat.StatHitRating]: 5.958,
			[Stat.StatCritRating]: 2.457,
			[Stat.StatHasteRating]: 1.603,
			[Stat.StatArmorPenetration]: 0.24,
			[Stat.StatExpertiseRating]: 4.614,
			[Stat.StatMP5]: 0.3,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 14.36,
			[PseudoStat.PseudoStatMainHandWeaponSkill]: 27.8,
			[PseudoStat.PseudoStatSchoolHitPercentHoly]: 1.017 * Mechanics.HIT_RATING_PER_HIT_PERCENT,
			[PseudoStat.PseudoStatRangedHitPercent]: 0.131 * Mechanics.HIT_RATING_PER_HIT_PERCENT,
		},
	),
);

// Simmed with the build's talents and consumables on the P1 BiS gear set, which passes the 8% melee hit and 6.5%
// expertise caps. The hit, expertise and weapon skill weights are their values below the caps.
export const UnsealedWrathEpWeights = PresetUtils.makePresetEpWeights(
	'Unsealed Wrath',
	Stats.fromMap(
		{
			[Stat.StatStrength]: 2.4,
			[Stat.StatAgility]: 1.79,
			[Stat.StatIntellect]: 1.11,
			[Stat.StatSpellDamage]: 1.46,
			[Stat.StatHolyDamage]: 1.46,
			[Stat.StatSpellPiercing]: 0.17,
			[Stat.StatAttackPower]: 1,
			[Stat.StatHitRating]: 6.726,
			[Stat.StatCritRating]: 2.458,
			[Stat.StatHasteRating]: 2.067,
			[Stat.StatArmorPenetration]: 0.25,
			[Stat.StatExpertiseRating]: 5.341,
			[Stat.StatMP5]: 0.03,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 14.25,
			[PseudoStat.PseudoStatMainHandWeaponSkill]: 31.7,
			[PseudoStat.PseudoStatSchoolHitPercentHoly]: 0.393 * Mechanics.HIT_RATING_PER_HIT_PERCENT,
			[PseudoStat.PseudoStatRangedHitPercent]: 0.189 * Mechanics.HIT_RATING_PER_HIT_PERCENT,
		},
	),
);

// A build that keeps the page's simple rotation, which picks the Default or the Holy Shock APL from the talents.
const build = (name: string, json: any, options: PresetUtils.PresetBuildOptions): PresetUtils.PresetBuild =>
	PresetUtils.makePresetBuildFromSiml(name, Spec.SpecRetributionPaladin, json, { rotationType: APLRotationType.TypeSimple, ...options });

export const DefaultBuild = build('Unsealed Wrath', UnsealedWrathBuildJson, { gear: P1UnsealedWrathGearPreset, epWeights: UnsealedWrathEpWeights });
const holyShockBuild = build('Holy Shock', HolyShockBuildJson, { gear: P1HolyShockGearPreset, epWeights: HolyShockEpWeights });

export const UnsealedWrathTalents = DefaultBuild.talents!;
export const HolyShockTalents = holyShockBuild.talents!;

// Each build's consumables, buffs and player settings.
export const DefaultSettings = { ...DefaultBuild.settings!, name: 'Default' };
// Item swap is off because it gains DPS on the Pre-BiS set and loses DPS on the P1 BiS set.
export const HolyShockSettings = {
	...holyShockBuild.settings!,
	playerOptions: { ...holyShockBuild.settings!.playerOptions, enableItemSwap: false, itemSwap: HolyShockItemSwap.itemSwap },
};
export const HolyShockBuild: PresetUtils.PresetBuild = { ...holyShockBuild, settings: HolyShockSettings };
