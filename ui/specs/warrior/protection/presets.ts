import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { ConsumesSpec, HealingModel, Profession, PseudoStat, Race, Stat } from '@generated/proto/common';
import { SavedTalents } from '@generated/proto/ui';
import { ProtectionWarrior_Options as ProtectionWarriorOptions, WarriorStance } from '@generated/proto/warrior';
import { Stats } from '@sim/proto/stats';
import { ONYXIA_HEALING_MODEL, onyxiaEncounterProto } from '@sim/raid/onyxia';
import { OtherDefaults as SimUIOtherDefaults } from '@sim/spec_config';

import GenericApl from './apls/default.apl.json';
import PreBiSBalancedGearJson from './gear_sets/prebis_balanced.gear.json';
import PreBiSOffensiveGearJson from './gear_sets/prebis_offensive.gear.json';

// Preset options for this spec.
// Eventually we will import these values for the raid sim too, so its good to
// keep them in a separate file.

// The rotation hides Autocast Other Cooldowns, so an on-use trinket fires only when the "CD: Offensive Trinkets" group
// names its item id.
export const ROTATION_DEFAULT = PresetUtils.makePresetAPLRotation('Generic', GenericApl);

// Dungeon and world drops, quest rewards, the warrior's dungeon tier set, crafted items whose reagents include no raid
// materials and vendor items. No reputation, PvP or Silithus rewards, except one exalted PvP faction, Alterac Valley.
// Built for threat at the cost of more damage taken.
export const PreBiSOffensiveGear = PresetUtils.makePresetGear('Pre-BiS', PreBiSOffensiveGearJson, { group: 'Offensive' });

// The same sources, built to take less damage at a small cost in threat. Its defense stays far below the 140 that
// makes a level 63 boss unable to crit.
export const PreBiSBalancedGear = PresetUtils.makePresetGear('Pre-BiS', PreBiSBalancedGearJson, { group: 'Balanced' });

export const OffensiveTalents = PresetUtils.makePresetTalents('Offensive', SavedTalents.create({ talentsString: '3-0505000501-050032120331021351' }));

export const BalancedTalents = PresetUtils.makePresetTalents('Balanced', SavedTalents.create({ talentsString: '05-05050005-150531120300001351' }));

export const OnyxiaEncounter = PresetUtils.makePresetEncounter('Onyxia - P1', onyxiaEncounterProto(), ONYXIA_HEALING_MODEL);

// Measured on each Pre-BiS gear set with its talents and the preset rotation, against the sim tests' default target with
// no creature type, on the healing model TestPreBiSEp sets: 0.6 x the threat weights (Strength = 1) plus 1.15 x the TMI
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
			[Stat.StatStrength]: 0.63,
			[Stat.StatAgility]: 0.58,
			[Stat.StatAttackPower]: 0.27,
			[Stat.StatHitRating]: 0.04,
			[Stat.StatCritRating]: 0.43,
			[Stat.StatHasteRating]: 0.26,
			[Stat.StatExpertiseRating]: 2.06,
			[Stat.StatArmorPenetration]: 0.11,
			[Stat.StatDefenseRating]: 0.41,
			[Stat.StatBlockRating]: 0,
			[Stat.StatBlockValue]: 0.8,
			[Stat.StatDodgeRating]: 0.11,
			[Stat.StatParryRating]: 0.13,
			[Stat.StatArmor]: 0.07,
			[Stat.StatBonusArmor]: 0.07,
			[Stat.StatArmorNoMods]: 0.07,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 1.38,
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

// The healing Ancient of Decay's tanks receive, overhealing included (EV-0287). The default target deals only his melee,
// so the HPS is a warrior's healing per damage taken in those logs times what this spec takes from the default target.
// These defaults die in about 10% of fights.
export const OtherDefaults: Partial<SimUIOtherDefaults> = {
	profession1: Profession.Engineering,
	profession2: Profession.Blacksmithing,
	race: Race.RaceOrc,
	distanceFromTarget: 0,
	healingModel: HealingModel.create({
		hps: 750,
		cadenceSeconds: 0.7,
		cadenceVariation: 1.4,
		absorbFrac: 0.04,
		burstWindow: 6,
		inspirationUptime: 0.7,
	}),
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
