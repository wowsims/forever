import * as PresetUtils from '@app/preset_utils';
import { PseudoStat, Spec, Stat } from '@generated/proto/common';
import { Hunter_Rotation, Hunter_Rotation_Playstyle as Playstyle } from '@generated/proto/hunter';
import { onyxiaRangedPlan } from '@sim/proto/sim_tables_auto_gen';
import { Stats } from '@sim/proto/stats';
import { onyxiaDPSEncounterProto } from '@sim/raid/onyxia';

import CleanWeaveAPL from './apls/clean_weave.apl.siml';
import WeaveAPL from './apls/default.apl.siml';
import MeleeAPL from './apls/melee.apl.siml';
import NormalWeaveAPL from './apls/normal_weave.apl.siml';
import TurretAPL from './apls/turret.apl.siml';
import TurretHawkAPL from './apls/turret_hawk.apl.siml';
import TurretMultiAPL from './apls/turret_multi.apl.siml';
import BmBuild from './builds/bm.siml';
import MmBuild from './builds/mm.siml';
import SvBuild from './builds/sv.siml';
import SvMeleeBuild from './builds/sv_melee.siml';
import SvWeaveBuild from './builds/sv_weave.siml';
import DefaultsJson from './defaults.siml';
import BisMeleeGearJson from './gear_sets/bis_melee.gear.siml';
import BisTurretGearJson from './gear_sets/bis_turret.gear.siml';
import BisWeaveGearJson from './gear_sets/bis_weave.gear.siml';
import PreBisMeleeGearJson from './gear_sets/prebis_melee.gear.siml';
import PreBisMeleeCheapGearJson from './gear_sets/prebis_melee_cheap.gear.siml';
import PreBisTurretGearJson from './gear_sets/prebis_turret.gear.siml';
import PreBisTurretCheapGearJson from './gear_sets/prebis_turret_cheap.gear.siml';
import PreBisWeaveGearJson from './gear_sets/prebis_weave.gear.siml';
import PreBisWeaveCheapGearJson from './gear_sets/prebis_weave_cheap.gear.siml';

// The spec's defaults, from defaults.siml.
export const Defaults = PresetUtils.specDefaultsFromSettings(Spec.SpecHunter, DefaultsJson);

// The best Phase 1 gear outside raids for each playstyle.
// Cheap leaves out exalted reputation, battleground quartermaster gear, epic crafts, the Beastmaster vendor pieces and
// world drops other than random-suffix ones, Sword of Zeal and Eaglehorn Long Bow. Max takes Exalted with one faction,
// Alterac Valley's, for Don Julio's Band, and no Warsong Gulch gear that needs Exalted. The weave's two-hander and bow
// come as a pair: the melee swing resets Auto Shot, so each weave lasts as long as the slower of the two swings, and a
// slow two-hander only pays with a slow bow.
// The turret sets keep a two-hander for its stats, so under the Auto rotation, which weaves with any two-hander, they
// need a turret rotation.
export const PreBisWeaveGear = PresetUtils.makePresetGear('Pre-BiS', PreBisWeaveGearJson, { group: 'Weave' });
export const PreBisWeaveCheapGear = PresetUtils.makePresetGear('Pre-BiS (Cheap)', PreBisWeaveCheapGearJson, { group: 'Weave' });
export const PreBisTurretGear = PresetUtils.makePresetGear('Pre-BiS', PreBisTurretGearJson, { group: 'Turret' });
export const PreBisTurretCheapGear = PresetUtils.makePresetGear('Pre-BiS (Cheap)', PreBisTurretCheapGearJson, { group: 'Turret' });
export const PreBisMeleeGear = PresetUtils.makePresetGear('Pre-BiS', PreBisMeleeGearJson, { group: 'Melee' });
export const PreBisMeleeCheapGear = PresetUtils.makePresetGear('Pre-BiS (Cheap)', PreBisMeleeCheapGearJson, { group: 'Melee' });

// The best gear from Hyjal Summit, the Barrow Deeps, Onyxia and the Premier rank 14 rewards, searched on a Giant boss
// in Hyjal Summit, which no item has a bonus against. Weave is the Max weave set, Turret the MM set with a pet, Melee
// the SV Melee set with a pet. A set takes the easier item when it costs at most 1.5 DPS.
export const BisWeaveGear = PresetUtils.makePresetGear('BiS', BisWeaveGearJson, { group: 'Weave' });
export const BisTurretGear = PresetUtils.makePresetGear('BiS', BisTurretGearJson, { group: 'Turret' });
export const BisMeleeGear = PresetUtils.makePresetGear('BiS', BisMeleeGearJson, { group: 'Melee' });

// Measured in Agility on each playstyle's Pre-BiS set and build (MM for the turret) over a three minute fight. The sets
// sit at the 8% hit cap, so hit is measured with 20 hit rating taken off, for its value below the cap.
export const WeaveEpWeights = PresetUtils.makePresetEpWeights(
	'Weave',
	Stats.fromMap(
		{
			[Stat.StatAgility]: 1,
			[Stat.StatStrength]: 0.22,
			[Stat.StatIntellect]: 0.44,
			[Stat.StatSpirit]: 0.03,
			[Stat.StatAttackPower]: 0.2,
			[Stat.StatRangedAttackPower]: 0.19,
			[Stat.StatArmorPenetration]: 0.14,
			[Stat.StatHitRating]: 1.43,
			[Stat.StatCritRating]: 0.83,
			[Stat.StatHasteRating]: 0.52,
			[Stat.StatExpertiseRating]: 0.64,
			[Stat.StatMP5]: 0.1,
		},
		{
			[PseudoStat.PseudoStatMainHandAverageHit]: 0.61,
			[PseudoStat.PseudoStatMainHandWeaponSpeed]: 60.9,
			[PseudoStat.PseudoStatRangedDps]: 0.31,
			[PseudoStat.PseudoStatRangedAverageHit]: 0.5,
			[PseudoStat.PseudoStatRangedAttacksPerSecond]: -264.77,
		},
	),
);
export const TurretEpWeights = PresetUtils.makePresetEpWeights(
	'Turret',
	Stats.fromMap(
		{
			[Stat.StatAgility]: 1,
			[Stat.StatIntellect]: 0.81,
			[Stat.StatSpirit]: 0.21,
			[Stat.StatRangedAttackPower]: 0.34,
			[Stat.StatArmorPenetration]: 0.12,
			[Stat.StatHitRating]: 1.32,
			[Stat.StatCritRating]: 0.87,
			[Stat.StatHasteRating]: 0.84,
			[Stat.StatMP5]: 0.66,
		},
		{
			[PseudoStat.PseudoStatRangedDps]: 2.63,
			[PseudoStat.PseudoStatRangedAverageHit]: 0.21,
			[PseudoStat.PseudoStatRangedAttacksPerSecond]: 120.86,
		},
	),
);
// The SV build has no pet to take the haste rating. Its other weights are the turret's.
export const TurretNoPetEpWeights = PresetUtils.makePresetEpWeights('Turret (No Pet)', TurretEpWeights.epWeights.withStat(Stat.StatHasteRating, 0.68));
export const MeleeEpWeights = PresetUtils.makePresetEpWeights(
	'Melee',
	Stats.fromMap(
		{
			[Stat.StatAgility]: 1,
			[Stat.StatStrength]: 0.38,
			[Stat.StatIntellect]: 0.69,
			[Stat.StatAttackPower]: 0.34,
			[Stat.StatRangedAttackPower]: 0.14,
			[Stat.StatArmorPenetration]: 0.15,
			[Stat.StatHitRating]: 2.32,
			[Stat.StatCritRating]: 1.13,
			[Stat.StatHasteRating]: 1.14,
			[Stat.StatExpertiseRating]: 1.84,
			[Stat.StatMP5]: 0.22,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 2.28,
			[PseudoStat.PseudoStatMainHandAverageHit]: 0.72,
			[PseudoStat.PseudoStatMainHandWeaponSpeed]: 22.43,
			[PseudoStat.PseudoStatOffHandDps]: 1.11,
			[PseudoStat.PseudoStatOffHandAverageHit]: 0.01,
			[PseudoStat.PseudoStatOffHandWeaponSpeed]: -60.4,
			[PseudoStat.PseudoStatRangedDps]: 0.06,
			[PseudoStat.PseudoStatRangedAverageHit]: 0.1,
			[PseudoStat.PseudoStatRangedAttacksPerSecond]: 113.12,
		},
	),
);

// The priority list of each playstyle. Their "Use ..." variables are the simple rotation's toggles.
export const PlaystyleAPLs: Record<Playstyle, any> = {
	[Playstyle.Turret]: TurretAPL,
	[Playstyle.Weave]: WeaveAPL,
	[Playstyle.Melee]: MeleeAPL,
	[Playstyle.NormalWeave]: NormalWeaveAPL,
};

type Toggle = 'useAimed' | 'useMulti' | 'useArcane' | 'useSniper' | 'useHawk';
// Each toggle of the simple rotation and the variable it sets.
export const ToggleVariables: Record<Toggle, string> = {
	useAimed: 'Use Aimed Shot',
	useMulti: 'Use Multi-Shot',
	useArcane: 'Use Arcane Shot',
	useSniper: 'Use Sniper Shot',
	useHawk: 'Use Summon Hawk',
};

// The toggles a playstyle's priority list reads, each at the value the list gives its variable.
export const playstyleToggles = (playstyle: Playstyle): Partial<Pick<Hunter_Rotation, Toggle>> => {
	const variables = new Map<string, string>(
		(PlaystyleAPLs[playstyle].valueVariables ?? []).map((variable: any) => [variable.name, variable.value?.const?.val]),
	);
	return Object.fromEntries(
		Object.entries(ToggleVariables)
			.filter(([, name]) => variables.has(name))
			.map(([field, name]) => [field, variables.get(name) === 'true']),
	);
};

export const TurretAPLRotation = PresetUtils.makePresetAPLRotation('Turret', TurretAPL);
export const TurretMultiAPLRotation = PresetUtils.makePresetAPLRotation('Turret (Multi-Shot)', TurretMultiAPL);
export const TurretHawkAPLRotation = PresetUtils.makePresetAPLRotation('Turret (Hawks)', TurretHawkAPL);
// The max weave walks in after every Auto Shot. The normal weave walks in only once the shots are cooling and stays
// for the melee cooldowns.
export const WeaveAPLRotation = PresetUtils.makePresetAPLRotation('Melee Weave (Max)', WeaveAPL);
export const NormalWeaveAPLRotation = PresetUtils.makePresetAPLRotation('Melee Weave (Normal)', NormalWeaveAPL);
// The weave with no toggles: every shot goes ahead of the weave, which walks in once Auto Shot has gone off and back
// out once the hunter has swung.
export const CleanWeaveAPLRotation = PresetUtils.makePresetAPLRotation('Clean Weave', CleanWeaveAPL);
export const MeleeAPLRotation = PresetUtils.makePresetAPLRotation('Melee', MeleeAPL);

export const DefaultRotation = WeaveAPLRotation;

// The simple rotation of the spec's defaults.
export const SimpleRotation = PresetUtils.makePresetSimpleRotation('Simple', Spec.SpecHunter, Defaults.simpleRotation!);

const build = (name: string, json: any, gear: PresetUtils.PresetGear, epWeights: PresetUtils.PresetEpWeights): PresetUtils.PresetBuild =>
	PresetUtils.makePresetBuildFromSiml(name, Spec.SpecHunter, json, { gear, epWeights });

// Only Survival has a weave build: Beast Mastery deals more damage shooting from range, and a weave's talents put most
// points into Survival.
export const Builds = [
	build('SV Weave', SvWeaveBuild, PreBisWeaveGear, WeaveEpWeights),
	build('MM', MmBuild, PreBisTurretGear, TurretEpWeights),
	build('BM', BmBuild, PreBisTurretGear, TurretEpWeights),
	build('SV', SvBuild, PreBisTurretGear, TurretNoPetEpWeights),
	build('SV Melee', SvMeleeBuild, PreBisMeleeGear, MeleeEpWeights),
];

// Each build's talents, under its name.
export const BuildTalents = Builds.map(build => build.talents!);

export const OnyxiaEncounter = PresetUtils.makePresetEncounter('Onyxia - Ranged', onyxiaDPSEncounterProto(onyxiaRangedPlan()));
