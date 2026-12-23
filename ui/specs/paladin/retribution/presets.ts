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
import DefaultGear from './gear_sets/default.gear.siml';
import HolyShockGear from './gear_sets/holy_shock.gear.siml';
import HolyShockItemSwapGear from './gear_sets/holy_shock_item_swap.gear.siml';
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
export const DefaultGearPreset = PresetUtils.makePresetGear('Pre-BiS', DefaultGear, {
	group: 'Unsealed Wrath',
	tooltip: 'Pre-raid gear for Unsealed Wrath.',
});

export const P1UnsealedWrathGearPreset = PresetUtils.makePresetGear('P1 BiS', P1UnsealedWrathGear, {
	group: 'Unsealed Wrath',
	tooltip: 'Phase 1 raid gear for a Human Retribution Paladin.',
});

// The Manual Crowd Pummeler, which the Holy Shock APL equips before the pull and swaps back in when its cooldown is nearly up.
export const HolyShockItemSwap = PresetUtils.makePresetItemSwapGear('Holy Shock', HolyShockItemSwapGear);

// Simmed on the build's gear set and talents with Shadow Oil on the main hand and Frost Oil on the swap. The set reaches
// the 8% melee hit cap, where more hit adds only spell hit, so the hit weights come from a run 2% under the cap and the
// other weights from the set itself.
export const HolyShockEpWeights = PresetUtils.makePresetEpWeights(
	'Holy Shock',
	Stats.fromMap(
		{
			[Stat.StatStrength]: 2.4,
			[Stat.StatAgility]: 1.91,
			[Stat.StatIntellect]: 1.77,
			[Stat.StatSpellDamage]: 2.47,
			[Stat.StatHolyDamage]: 2.06,
			[Stat.StatSpellPiercing]: 0.84,
			[Stat.StatAttackPower]: 1,
			[Stat.StatHitRating]: 7.23,
			[Stat.StatCritRating]: 3,
			[Stat.StatHasteRating]: 2.73,
			[Stat.StatArmorPenetration]: 0.22,
			[Stat.StatExpertiseRating]: 4.81,
			[Stat.StatMP5]: 0.01,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 14.02,
			[PseudoStat.PseudoStatSchoolHitPercentHoly]: 1.35 * Mechanics.HIT_RATING_PER_HIT_PERCENT,
			[PseudoStat.PseudoStatRangedHitPercent]: 0.34 * Mechanics.HIT_RATING_PER_HIT_PERCENT,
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

export const DefaultBuild = build('Unsealed Wrath', UnsealedWrathBuildJson, { gear: DefaultGearPreset });
export const HolyShockBuild = build('Holy Shock', HolyShockBuildJson, { gear: HolyShockGearPreset, itemSwap: HolyShockItemSwap });

export const UnsealedWrathTalents = DefaultBuild.talents!;
export const HolyShockTalents = HolyShockBuild.talents!;

// Each build's consumables, buffs and player settings, the Holy Shock ones with the Manual Crowd Pummeler swap on.
export const DefaultSettings = { ...DefaultBuild.settings!, name: 'Default' };
export const HolyShockSettings = {
	...HolyShockBuild.settings!,
	playerOptions: { ...HolyShockBuild.settings!.playerOptions, enableItemSwap: true, itemSwap: HolyShockItemSwap.itemSwap },
};
