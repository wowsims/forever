import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { makeSpecChangeWarningToast } from '@features/settings/utils/spec_change_warning_toast';
import { ConsumesSpec, HandType, ItemSlot, Profession, PseudoStat, Race, Spec, Stat } from '@generated/proto/common';
import { SavedTalents } from '@generated/proto/ui';
import { DpsWarrior_Options as WarriorOptions, DpsWarrior_Rotation, DpsWarriorSpec, WarriorStance, WarriorSunder } from '@generated/proto/warrior';
import { Player } from '@sim/player/player';
import type { PresetSettings } from '@sim/presets/types';
import { onyxiaMeleePlan } from '@sim/proto/sim_tables_auto_gen';
import { Stats } from '@sim/proto/stats';
import { Encounter } from '@sim/raid/encounter';
import { onyxiaDPSEncounterProto } from '@sim/raid/onyxia';

import * as WarriorPresets from '../shared/presets';
import DefaultArmsApl from './apls/arms.apl.json';
import DefaultFuryApl from './apls/fury.apl.json';
// import DefaultFury2HApl from './apls/fury_2h.apl.json';
import BiSArmsGearJson from './gear_sets/bis_arms.gear.json';
import BiSFuryGearJson from './gear_sets/bis_fury.gear.json';
// import BiSFury2HGearJson from './gear_sets/bis_fury_2h.gear.json';
import PreBiSArmsGearJson from './gear_sets/prebis_arms.gear.json';
import PreBiSFuryGearJson from './gear_sets/prebis_fury.gear.json';
// import PreBiSFury2HGearJson from './gear_sets/prebis_fury_2h.gear.json';

// Preset options for this spec.
// Eventually we will import these values for the raid sim too, so its good to
// keep them in a separate file.

export const isArmsSpec = (player: Player<Spec.SpecDpsWarrior>) =>
	player.getEquippedItem(ItemSlot.ItemSlotMainHand)?.item.handType === HandType.HandTypeTwoHand;

export const isArmsKebabSpec = (player: Player<Spec.SpecDpsWarrior>) => player.getTalents().mortalStrike && isFurySpec(player);

export const isFurySpec = (player: Player<Spec.SpecDpsWarrior>) =>
	player.getTalents().bloodthirst ||
	player.getEquippedItem(ItemSlot.ItemSlotMainHand)?.item.handType === HandType.HandTypeMainHand ||
	player.getEquippedItem(ItemSlot.ItemSlotMainHand)?.item.handType === HandType.HandTypeOneHand;

const FURY_PRESET_OPTIONS = {
	group: 'Fury',
	onLoad: (player: Player<Spec.SpecDpsWarrior>) => {
		makeSpecChangeWarningToast(
			[
				{
					condition: isArmsSpec,
					message: 'Check your gear: You have a two-handed weapon equipped, but the selected option is for dual wield.',
				},
				{
					condition: (player: Player<Spec.SpecDpsWarrior>) => !player.getTalents().dualWieldSpecialization,
					message: "Check your talents: You have selected a dual-wield spec but don't have [Dual Wield Specialization] talented.",
				},
			],
			player,
		);
	},
};

const ARMS_PRESET_OPTIONS = {
	group: 'Arms',
	onLoad: (player: Player<Spec.SpecDpsWarrior>) => {
		makeSpecChangeWarningToast(
			[
				{
					condition: isFurySpec,
					message: 'Check your gear: You have a one-handed weapon equipped, but the selected option is for two-handed weapons.',
				},
			],
			player,
		);
	},
};

// Dungeon and world drops, quest rewards, vendor items and crafted items whose reagents include no raid
// materials. No raid, raid quest, reputation or PvP rewards, except Alterac Valley's. Furbolg Berserker's Boots have
// no known source.
export const PreBiSFuryGear = PresetUtils.makePresetGear('Pre-BiS', PreBiSFuryGearJson, FURY_PRESET_OPTIONS);

// The Fury build for fights of 60 to 300 s. An Enrage point goes to Spearing Strike, which the Fury rotation swaps to
// Battle Stance for: its rage pays on every target, and it deals extra damage to Giants and Dragonkin.
export const FuryTalents = PresetUtils.makePresetTalents('Fury', SavedTalents.create({ talentsString: '30303213102-050530035122100231' }));

// Measured on Pre-BiS Fury gear with Gauntlets of Heroism, Titanic Leggings and Hand of Justice, and with Fury
// talents that take Booming Voice and no Enrage.
export const PreBiSFuryEpWeights = PresetUtils.makePresetEpWeights(
	'Pre-BiS - Fury',
	Stats.fromMap(
		{
			[Stat.StatStrength]: 2.2,
			[Stat.StatAgility]: 1.7,
			[Stat.StatAttackPower]: 1,
			[Stat.StatArmorPenetration]: 0.39,
			[Stat.StatHitRating]: 1.69,
			[Stat.StatHasteRating]: 1.76,
			[Stat.StatCritRating]: 2.26,
			[Stat.StatExpertiseRating]: 2.35,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 12.59,
			[PseudoStat.PseudoStatOffHandDps]: 2.66,
		},
	),
);

// The Fury 2H set with Blackhand's Breadth in place of Hand of Justice and the Strength necklace enchant in place of
// Agility. Destiny has no known source, and its Strength proc rate comes from logs (EV-0132).
export const PreBiSArmsGear = PresetUtils.makePresetGear('Pre-BiS', PreBiSArmsGearJson, ARMS_PRESET_OPTIONS);

// The Battle Stance build: Rend keeps Bloodthrill's Overpower procs coming, and Spearing Strike fills the
// global cooldowns Mortal Strike and Slam leave.
export const ArmsTalents = PresetUtils.makePresetTalents('Arms', SavedTalents.create({ talentsString: '30303213132215201-05050005012-1' }));

// Measured on the Pre-BiS Arms gear with Stance Dance on, and with Arms talents that take Booming Voice and two
// Improved Bloodrage points in place of Enrage and Reckless Swings. The gear sits at the 8% hit cap. Hit is its value
// below it.
export const PreBiSArmsEpWeights = PresetUtils.makePresetEpWeights(
	'Pre-BiS - Arms',
	Stats.fromMap(
		{
			[Stat.StatStrength]: 2.2,
			[Stat.StatAgility]: 1.76,
			[Stat.StatAttackPower]: 1,
			[Stat.StatArmorPenetration]: 0.46,
			[Stat.StatHitRating]: 5.03,
			[Stat.StatHasteRating]: 1.29,
			[Stat.StatCritRating]: 2.32,
			[Stat.StatExpertiseRating]: 1.57,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 16.71,
			[PseudoStat.PseudoStatOffHandDps]: 0,
		},
	),
);

// Fury 2H is hidden: its presets below and its lines in spec.ts and spec.test.ts are commented out.
// const FURY_2H_PRESET_OPTIONS = {
// 	group: 'Fury 2H',
// 	onLoad: (player: Player<Spec.SpecDpsWarrior>) => {
// 		makeSpecChangeWarningToast(
// 			[
// 				{
// 					condition: (player: Player<Spec.SpecDpsWarrior>) => !player.getTalents().twoHandedWeaponSpecialization,
// 					message: "Check your talents: You have selected a two-hander spec but don't have [Two-Handed Weapon Specialization] talented.",
// 				},
// 			],
// 			player,
// 		);
// 	},
// };

// The Pre-BiS Fury sources with Destiny in place of the dual-wield pair. Destiny has no known source, and its Strength
// proc rate comes from logs (EV-0132).
// export const PreBiSFury2HGear = PresetUtils.makePresetGear('Pre-BiS', PreBiSFury2HGearJson, FURY_2H_PRESET_OPTIONS);

// The Fury build for a two-hander: Two-Handed Weapon Specialization, Blood Craze, a Gore Drinker point and a fifth
// Enrage point in place of Dual Wield Specialization and Furious Precision.
// export const Fury2HTalents = PresetUtils.makePresetTalents('Fury 2H', SavedTalents.create({ talentsString: '30303213032-050500350122110231' }));

// The best gear from Hyjal Summit, the Barrow Deeps and Onyxia on top of each Pre-BiS set, ranked by the bulk sim with
// each spec's preset talents and rotation against the default Raid Target over a three minute fight. The Fury set also
// wears Darkmoon Card: Maelstrom and Quel'Shalla, which has no known source and whose proc rate comes from one player's
// logs (EV-0338). The Arms set also wears a phase 1 PvP greatsword and Hand of Justice.
export const BiSFuryGear = PresetUtils.makePresetGear('BiS', BiSFuryGearJson, FURY_PRESET_OPTIONS);
// export const BiSFury2HGear = PresetUtils.makePresetGear('BiS', BiSFury2HGearJson, FURY_2H_PRESET_OPTIONS);
export const BiSArmsGear = PresetUtils.makePresetGear('BiS', BiSArmsGearJson, ARMS_PRESET_OPTIONS);

// Measured on the Pre-BiS Fury 2H gear and talents. The gear sits at the 8% hit cap. Hit is its value below it.
// export const PreBiSFury2HEpWeights = PresetUtils.makePresetEpWeights(
// 	'Pre-BiS - Fury 2H',
// 	Stats.fromMap(
// 		{
// 			[Stat.StatStrength]: 2.2,
// 			[Stat.StatAgility]: 1.94,
// 			[Stat.StatAttackPower]: 1,
// 			[Stat.StatArmorPenetration]: 0.46,
// 			[Stat.StatHitRating]: 5.17,
// 			[Stat.StatHasteRating]: 2.06,
// 			[Stat.StatCritRating]: 2.55,
// 			[Stat.StatExpertiseRating]: 2.26,
// 		},
// 		{
// 			[PseudoStat.PseudoStatMainHandDps]: 13.89,
// 			[PseudoStat.PseudoStatOffHandDps]: 0,
// 		},
// 	),
// );

// Measured on each BiS set with its talents. The Fury 2H set sits just above the 8% hit cap, where hit is worth almost
// nothing. The Arms set sits 3 rating below it. Its hit is the value below the cap.
export const BiSFuryEpWeights = PresetUtils.makePresetEpWeights(
	'BiS - Fury',
	Stats.fromMap(
		{
			[Stat.StatStrength]: 2.2,
			[Stat.StatAgility]: 1.49,
			[Stat.StatAttackPower]: 1,
			[Stat.StatArmorPenetration]: 0.44,
			[Stat.StatHitRating]: 2.41,
			[Stat.StatHasteRating]: 2.11,
			[Stat.StatCritRating]: 1.98,
			[Stat.StatExpertiseRating]: 2.62,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 10.52,
			[PseudoStat.PseudoStatOffHandDps]: 4.2,
		},
	),
);
// export const BiSFury2HEpWeights = PresetUtils.makePresetEpWeights(
// 	'BiS - Fury 2H',
// 	Stats.fromMap(
// 		{
// 			[Stat.StatStrength]: 2.2,
// 			[Stat.StatAgility]: 1.87,
// 			[Stat.StatAttackPower]: 1,
// 			[Stat.StatArmorPenetration]: 0.47,
// 			[Stat.StatHitRating]: 0.13,
// 			[Stat.StatHasteRating]: 2.09,
// 			[Stat.StatCritRating]: 2.51,
// 			[Stat.StatExpertiseRating]: 1.65,
// 		},
// 		{
// 			[PseudoStat.PseudoStatMainHandDps]: 14.05,
// 			[PseudoStat.PseudoStatOffHandDps]: 0,
// 		},
// 	),
// );
export const BiSArmsEpWeights = PresetUtils.makePresetEpWeights(
	'BiS - Arms',
	Stats.fromMap(
		{
			[Stat.StatStrength]: 2.2,
			[Stat.StatAgility]: 1.92,
			[Stat.StatAttackPower]: 1,
			[Stat.StatArmorPenetration]: 0.5,
			[Stat.StatHitRating]: 4.88,
			[Stat.StatHasteRating]: 1.32,
			[Stat.StatCritRating]: 2.54,
			[Stat.StatExpertiseRating]: 1.78,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 17.24,
			[PseudoStat.PseudoStatOffHandDps]: 0,
		},
	),
);

// An on-use item the rotations do not name goes through Autocast Other Cooldowns as soon as it is ready, except a
// defensive one, which goes only for a warrior in a Tanks slot (R-0028). Blackhand's Breadth has no self buff for
// Multiple CD Usages, so its two lines in the "CD: Trinkets" group time the end of the fight with Remaining Time and,
// with Recklessness on, keep the mark from running under it.
export const FURY_DEFAULT_ROTATION = PresetUtils.makePresetAPLRotation('Fury', DefaultFuryApl);
// The Fury rotation with a two-hander's thresholds.
// export const FURY_2H_ROTATION = PresetUtils.makePresetAPLRotation('Fury 2H', DefaultFury2HApl);
export const ARMS_DEFAULT_ROTATION = PresetUtils.makePresetAPLRotation('Arms', DefaultArmsApl);

export const SIMPLE_ROTATION = DpsWarrior_Rotation.create({
	spec: DpsWarriorSpec.DpsWarriorSpecFury,
	sunderArmor: WarriorSunder.WarriorSunderHelp,
	useOverpower: true,
	useRend: true,
	useRecklessness: false,
	useStanceDance: true,
	useHamstring: true,
	useHeroicStrikeRank9: false,
	useBattleShoutRank7: false,
});
export const SIMPLE_DEFAULT_ROTATION = PresetUtils.makePresetSimpleRotation('Simple', Spec.SpecDpsWarrior, SIMPLE_ROTATION);
export const SIMPLE_ARMS_DEFAULT_ROTATION = PresetUtils.makePresetSimpleRotation('Simple', Spec.SpecDpsWarrior, {
	...SIMPLE_ROTATION,
	spec: DpsWarriorSpec.DpsWarriorSpecArms,
});

export const DefaultOptions = WarriorOptions.create({
	classOptions: {
		queueDelay: 250,
		startingRage: 50,
		useBattleShout: true,
		defaultStance: WarriorStance.WarriorStanceBerserker,
		hasBsT2: false,
		stanceSnapshot: true,
	},
});

export const DefaultConsumables = ConsumesSpec.create({
	flaskId: Consumables.FlaskOfNaturalAggression.id,
	foodId: Consumables.SmokedDesertDumplings.id,
	// A dynamite states no stun, so a level 63 boss does not shrug it off the way it does the EZ-Thro Dark Bomb.
	explosiveId: Consumables.SAFTCleverDynamite.id,
	// The Elemental Sharpening Stone fits any weapon type.
	mhImbueId: Consumables.ElementalSharpeningStone.id,
	ohImbueId: Consumables.ElementalSharpeningStone.id,
	extraIds: [
		Consumables.GoblinSapperCharge.id,
		Consumables.JujuPower.id,
		Consumables.JujuMight.id,
		Consumables.BoglingRoot.id,
		Consumables.ROIDS.id,
		Consumables.DragonbreathChili.id,
	],
	elixirIds: [Consumables.ElixirOfTheMongoose.id],
	resourcePotId: Consumables.MightyRagePotion.id,
});

export const ArmsConsumables = ConsumesSpec.create({
	...DefaultConsumables,
	ohImbueId: 0,
});

export const OtherDefaults = {
	race: Race.RaceOrc,
	profession1: Profession.Engineering,
	profession2: Profession.Blacksmithing,
	distanceFromTarget: 25,
	reactionTime: 150,
	reactionTimeMax: 350,
};

export const DefaultSettings: PresetSettings = {
	name: 'Defaults',
	race: OtherDefaults.race,
	specOptions: DefaultOptions,
	consumables: DefaultConsumables,
	buffs: WarriorPresets.DefaultIndividualBuffs,
	partyBuffs: WarriorPresets.DefaultPartyBuffs,
	raidBuffs: WarriorPresets.DefaultRaidBuffs,
	debuffs: WarriorPresets.DefaultDebuffs,
	playerOptions: {
		profession1: OtherDefaults.profession1,
		profession2: OtherDefaults.profession2,
		distanceFromTarget: OtherDefaults.distanceFromTarget,
		reactionTimeMs: OtherDefaults.reactionTime,
		reactionTimeMaxMs: OtherDefaults.reactionTimeMax,
	},
};

export const PreBiSFuryBuild = PresetUtils.makePresetBuild('Pre-BiS', {
	group: 'Fury',
	gear: PreBiSFuryGear,
	talents: FuryTalents,
	rotation: SIMPLE_DEFAULT_ROTATION,
	epWeights: PreBiSFuryEpWeights,
	settings: { name: 'Pre-BiS - Fury', consumables: DefaultConsumables },
});

// export const PreBiSFury2HBuild = PresetUtils.makePresetBuild('Pre-BiS', {
// 	group: 'Fury 2H',
// 	gear: PreBiSFury2HGear,
// 	talents: Fury2HTalents,
// 	rotation: SIMPLE_DEFAULT_ROTATION,
// 	epWeights: PreBiSFury2HEpWeights,
// 	settings: { name: 'Pre-BiS - Fury 2H', consumables: ArmsConsumables },
// });

export const PreBiSArmsBuild = PresetUtils.makePresetBuild('Pre-BiS', {
	group: 'Arms',
	gear: PreBiSArmsGear,
	talents: ArmsTalents,
	rotation: SIMPLE_ARMS_DEFAULT_ROTATION,
	epWeights: PreBiSArmsEpWeights,
	settings: { name: 'Pre-BiS - Arms', consumables: ArmsConsumables },
});

export const BiSFuryBuild = PresetUtils.makePresetBuild('BiS', {
	group: 'Fury',
	gear: BiSFuryGear,
	talents: FuryTalents,
	rotation: SIMPLE_DEFAULT_ROTATION,
	epWeights: BiSFuryEpWeights,
	settings: { name: 'BiS - Fury', consumables: DefaultConsumables },
});

// export const BiSFury2HBuild = PresetUtils.makePresetBuild('BiS', {
// 	group: 'Fury 2H',
// 	gear: BiSFury2HGear,
// 	talents: Fury2HTalents,
// 	rotation: SIMPLE_DEFAULT_ROTATION,
// 	epWeights: BiSFury2HEpWeights,
// 	settings: { name: 'BiS - Fury 2H', consumables: ArmsConsumables },
// });

export const BiSArmsBuild = PresetUtils.makePresetBuild('BiS', {
	group: 'Arms',
	gear: BiSArmsGear,
	talents: ArmsTalents,
	rotation: SIMPLE_ARMS_DEFAULT_ROTATION,
	epWeights: BiSArmsEpWeights,
	settings: { name: 'BiS - Arms', consumables: ArmsConsumables },
});

export const DefaultEncounter = PresetUtils.makePresetEncounter('Default', Encounter.defaultEncounterProto());

export const OnyxiaEncounter = PresetUtils.makePresetEncounter('Onyxia - Melee', onyxiaDPSEncounterProto(onyxiaMeleePlan()));
