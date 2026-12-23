import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { ConsumesSpec, Profession, PseudoStat, Race, Stat } from '@generated/proto/common';
import { SavedTalents } from '@generated/proto/ui';
import { ProtectionWarrior_Options as ProtectionWarriorOptions, WarriorStance } from '@generated/proto/warrior';
import { ONYXIA_HEALING_MODEL, RAID_TARGET_HEALING_MODEL } from '@sim/proto/sim_tables_auto_gen';
import { Stats } from '@sim/proto/stats';
import { onyxiaEncounterProto } from '@sim/raid/onyxia';
import { umbrinothPresetEncounter } from '@sim/raid/umbrinoth';
import { OtherDefaults as SimUIOtherDefaults } from '@sim/spec_config';

import GenericApl from './apls/default.apl.json';
import BiSBalancedGearJson from './gear_sets/bis_balanced.gear.json';
import BiSOffensiveGearJson from './gear_sets/bis_offensive.gear.json';
import PreBiSBalancedGearJson from './gear_sets/prebis_balanced.gear.json';
import PreBiSOffensiveGearJson from './gear_sets/prebis_offensive.gear.json';

// Preset options for this spec.
// Eventually we will import these values for the raid sim too, so its good to
// keep them in a separate file.

// An on-use item the rotation does not name goes through Autocast Other Cooldowns as soon as it is ready, except a
// defensive one, which goes only for a warrior in a Tanks slot (R-0028).
export const ROTATION_DEFAULT = PresetUtils.makePresetAPLRotation('Generic', GenericApl);

// Dungeon and world drops, quest rewards, the warrior's dungeon tier set, crafted items whose reagents include no raid
// materials and vendor items. No reputation, PvP or Silithus rewards, except one exalted PvP faction, Alterac Valley.
// Built for threat at the cost of more damage taken.
export const PreBiSOffensiveGear = PresetUtils.makePresetGear('Pre-BiS', PreBiSOffensiveGearJson, { group: 'Offensive' });

// The same sources, built to take less damage at a small cost in threat. Its defense stays far below the 140 that
// makes a level 63 boss unable to crit.
export const PreBiSBalancedGear = PresetUtils.makePresetGear('Pre-BiS', PreBiSBalancedGearJson, { group: 'Balanced' });

// Raid drops of Hyjal Summit, the Barrow Deeps and Onyxia, phase 1 PvP and new items with no known source, on top of
// the Pre-BiS Balanced trinkets and The Watchers' exalted ring, ranked on DPS against TMI on Onyxia. The Offensive set
// wears the Offensive enchants and a leather head and wrist for their threat. The Balanced set is all plate.
export const BiSOffensiveGear = PresetUtils.makePresetGear('BiS', BiSOffensiveGearJson, { group: 'Offensive' });
export const BiSBalancedGear = PresetUtils.makePresetGear('BiS', BiSBalancedGearJson, { group: 'Balanced' });

export const OffensiveTalents = PresetUtils.makePresetTalents('Offensive', SavedTalents.create({ talentsString: '103-0505000500-050032120331021351' }));

export const BalancedTalents = PresetUtils.makePresetTalents('Balanced', SavedTalents.create({ talentsString: '04-05050005-050530120301021351' }));

export const UmbrinothEncounter = umbrinothPresetEncounter();
export const OnyxiaEncounter = PresetUtils.makePresetEncounter('Onyxia - P1', onyxiaEncounterProto(), ONYXIA_HEALING_MODEL);

// Restore Defaults and a fresh session load the Umbrinoth encounter and its healing model.
export const UmbrinothDefaultBuild = PresetUtils.makePresetBuild('Umbrinoth', { encounter: UmbrinothEncounter });

// Measured on each Pre-BiS gear set with its talents and the preset rotation, against the sim tests' default target with
// no creature type, on the healing model TestPresetEp sets: 0.6 x the threat weights (Strength = 1) plus 1.15 x the TMI
// weights (Stamina = 1). Both sets sit at or past the 8% hit cap, and hit is its value past it. Block rating measures
// within noise of zero on both. ArmorNoMods weighs as Armor. The healing model's Inspiration scales only Armor, and the
// two measure less than 0.01 apart.
export const PreBiSOffensiveEpWeights = PresetUtils.makePresetEpWeights(
	'Pre-BiS - Offensive',
	Stats.fromMap(
		{
			[Stat.StatStamina]: 1.15,
			[Stat.StatHP5]: 0.13,
			[Stat.StatStrength]: 0.62,
			[Stat.StatAgility]: 0.6,
			[Stat.StatAttackPower]: 0.27,
			[Stat.StatHitRating]: 0.07,
			[Stat.StatCritRating]: 0.44,
			[Stat.StatHasteRating]: 0.27,
			[Stat.StatExpertiseRating]: 3.55,
			[Stat.StatArmorPenetration]: 0.11,
			[Stat.StatDefenseRating]: 0.54,
			[Stat.StatBlockRating]: 0,
			[Stat.StatBlockValue]: 0.78,
			[Stat.StatDodgeRating]: 0.11,
			[Stat.StatParryRating]: 0.17,
			[Stat.StatArmor]: 0.09,
			[Stat.StatBonusArmor]: 0.09,
			[Stat.StatArmorNoMods]: 0.09,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 1.41,
		},
	),
);

export const PreBiSBalancedEpWeights = PresetUtils.makePresetEpWeights(
	'Pre-BiS - Balanced',
	Stats.fromMap(
		{
			[Stat.StatStamina]: 1.15,
			[Stat.StatHP5]: 0.07,
			[Stat.StatStrength]: 0.62,
			[Stat.StatAgility]: 0.56,
			[Stat.StatAttackPower]: 0.27,
			[Stat.StatHitRating]: 0.04,
			[Stat.StatCritRating]: 0.44,
			[Stat.StatHasteRating]: 0.27,
			[Stat.StatExpertiseRating]: 2.16,
			[Stat.StatArmorPenetration]: 0.11,
			[Stat.StatDefenseRating]: 0.32,
			[Stat.StatBlockRating]: 0,
			[Stat.StatBlockValue]: 0.74,
			[Stat.StatDodgeRating]: 0.09,
			[Stat.StatParryRating]: 0.11,
			[Stat.StatArmor]: 0.07,
			[Stat.StatBonusArmor]: 0.07,
			[Stat.StatArmorNoMods]: 0.07,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 1.39,
		},
	),
);

// Measured on each BiS set the same way. The Balanced set sits at 7.3% hit, under the 8% cap. Hit is its value below
// it.
export const BiSOffensiveEpWeights = PresetUtils.makePresetEpWeights(
	'BiS - Offensive',
	Stats.fromMap(
		{
			[Stat.StatStamina]: 1.15,
			[Stat.StatHP5]: 0.07,
			[Stat.StatStrength]: 0.64,
			[Stat.StatAgility]: 0.74,
			[Stat.StatAttackPower]: 0.27,
			[Stat.StatHitRating]: 0.02,
			[Stat.StatCritRating]: 0.47,
			[Stat.StatHasteRating]: 0.33,
			[Stat.StatExpertiseRating]: 0.95,
			[Stat.StatArmorPenetration]: 0.12,
			[Stat.StatDefenseRating]: 0.61,
			[Stat.StatBlockRating]: 0,
			[Stat.StatBlockValue]: 1.1,
			[Stat.StatDodgeRating]: 0.28,
			[Stat.StatParryRating]: 0.27,
			[Stat.StatArmor]: 0.1,
			[Stat.StatBonusArmor]: 0.1,
			[Stat.StatArmorNoMods]: 0.1,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 1.35,
		},
	),
);

export const BiSBalancedEpWeights = PresetUtils.makePresetEpWeights(
	'BiS - Balanced',
	Stats.fromMap(
		{
			[Stat.StatStamina]: 1.15,
			[Stat.StatHP5]: 0.07,
			[Stat.StatStrength]: 0.63,
			[Stat.StatAgility]: 0.66,
			[Stat.StatAttackPower]: 0.27,
			[Stat.StatHitRating]: 0.68,
			[Stat.StatCritRating]: 0.49,
			[Stat.StatHasteRating]: 0.28,
			[Stat.StatExpertiseRating]: 0.79,
			[Stat.StatArmorPenetration]: 0.12,
			[Stat.StatDefenseRating]: 0.5,
			[Stat.StatBlockRating]: 0,
			[Stat.StatBlockValue]: 0.95,
			[Stat.StatDodgeRating]: 0.2,
			[Stat.StatParryRating]: 0.22,
			[Stat.StatArmor]: 0.08,
			[Stat.StatBonusArmor]: 0.08,
			[Stat.StatArmorNoMods]: 0.08,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 1.32,
		},
	),
);

export const DefaultOptions = ProtectionWarriorOptions.create({
	classOptions: {
		queueDelay: 250,
		startingRage: 0,
		useBattleShout: true,
		defaultStance: WarriorStance.WarriorStanceDefensive,
		hasBsT2: false,
		stanceSnapshot: true,
	},
});

export const DefaultConsumables = ConsumesSpec.create({
	flaskId: Consumables.FlaskOfNaturalPrecision.id,
	foodId: Consumables.SmokedDesertDumplings.id,
	conjuredId: Consumables.MajorHealthstone9421.id,
	// A dynamite states no stun, so a level 63 boss does not shrug it off the way it does the EZ-Thro Dark Bomb.
	explosiveId: Consumables.SAFTCleverDynamite.id,
	mhImbueId: Consumables.DenseWeightstone.id,
	extraIds: [
		Consumables.GoblinSapperCharge.id,
		Consumables.RumseyRum.id,
		Consumables.JujuPower.id,
		Consumables.JujuMight.id,
		Consumables.BoglingRoot.id,
		Consumables.ROIDS.id,
		Consumables.DragonbreathChili.id,
	],
	elixirIds: [
		Consumables.ElixirOfTheMongoose.id,
		Consumables.GiftOfArthas.id,
		Consumables.ElixirOfGreaterFortitude.id,
		Consumables.ElixirOfGreaterDefense.id,
	],
	offensivePotId: Consumables.MajorFrenzyPotion.id,
});

export const BiSConsumables = ConsumesSpec.create({
	flaskId: Consumables.FlaskOfTheTitans.id,
	foodId: Consumables.SmokedDesertDumplings.id,
	conjuredId: Consumables.MajorHealthstone9421.id,
	explosiveId: Consumables.SAFTCleverDynamite.id,
	// The stone fits any melee weapon.
	mhImbueId: Consumables.ElementalSharpeningStone.id,
	extraIds: [Consumables.RumseyRumBlackLabel.id, Consumables.JujuPower.id, Consumables.JujuMight.id, Consumables.ROIDS.id, Consumables.DragonbreathChili.id],
	elixirIds: [Consumables.ElixirOfTheMongoose.id, Consumables.ElixirOfThePhalanx.id, Consumables.GiftOfArthas.id],
	resourcePotId: Consumables.MightyRagePotion.id,
	defensivePotId: Consumables.GreaterStoneshieldPotion.id,
	offensivePotId: Consumables.MajorFrenzyPotion.id,
});

// The healing Ancient of Decay's tanks receive, overhealing included (EV-0287). The default target deals only his melee,
// so the HPS is a warrior's healing per damage taken in those logs times what this spec takes from the default target.
export const OtherDefaults: Partial<SimUIOtherDefaults> = {
	profession1: Profession.Engineering,
	profession2: Profession.Blacksmithing,
	race: Race.RaceOrc,
	distanceFromTarget: 0,
	healingModel: RAID_TARGET_HEALING_MODEL,
};

export const PreBiSOffensiveBuild = PresetUtils.makePresetBuild('Pre-BiS', {
	group: 'Offensive',
	gear: PreBiSOffensiveGear,
	talents: OffensiveTalents,
	rotation: ROTATION_DEFAULT,
	epWeights: PreBiSOffensiveEpWeights,
	settings: { name: 'Pre-BiS - Offensive', consumables: DefaultConsumables },
});

export const PreBiSBalancedBuild = PresetUtils.makePresetBuild('Pre-BiS', {
	group: 'Balanced',
	gear: PreBiSBalancedGear,
	talents: BalancedTalents,
	rotation: ROTATION_DEFAULT,
	epWeights: PreBiSBalancedEpWeights,
	settings: { name: 'Pre-BiS - Balanced', consumables: DefaultConsumables },
});

export const BiSOffensiveBuild = PresetUtils.makePresetBuild('BiS', {
	group: 'Offensive',
	gear: BiSOffensiveGear,
	talents: OffensiveTalents,
	rotation: ROTATION_DEFAULT,
	epWeights: BiSOffensiveEpWeights,
	settings: { name: 'BiS - Offensive', consumables: BiSConsumables },
});

export const BiSBalancedBuild = PresetUtils.makePresetBuild('BiS', {
	group: 'Balanced',
	gear: BiSBalancedGear,
	talents: BalancedTalents,
	rotation: ROTATION_DEFAULT,
	epWeights: BiSBalancedEpWeights,
	settings: { name: 'BiS - Balanced', consumables: BiSConsumables },
});
