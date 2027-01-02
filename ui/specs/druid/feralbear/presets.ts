import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { RaidBuffs } from '@generated/proto/buffs';
import { ConsumesSpec, Profession, Race, UnitReference_Type } from '@generated/proto/common';
import { FeralBearDruid_Options as DruidOptions } from '@generated/proto/druid';
import { RAID_TARGET_HEALING_MODEL } from '@sim/proto/sim_tables_auto_gen';
import { Encounter } from '@sim/raid/encounter';
import { onyxiaPresetEncounter } from '@sim/raid/onyxia';
import { umbrinothPresetEncounter } from '@sim/raid/umbrinoth';
import { OtherDefaults as SimUIOtherDefaults } from '@sim/spec_config';

import AdaptiveApl from './apls/adaptive.apl.siml';
import { DefensiveEp, OffensiveEp } from './ep';
import PreRaidGearSet from './gear_sets/bear.gear.siml';
import Phase1GearSet from './gear_sets/phase_1.gear.siml';

export const ROTATION_ADAPTIVE = PresetUtils.makePresetAPLRotation('Adaptive Bear', AdaptiveApl);

export const DefensiveTalents = PresetUtils.makePresetTalents('Defensive', '-51230302123112125511-055');
export const OffensiveTalents = PresetUtils.makePresetTalents('Offensive', '050022-50230202123110125011-055');

export const DefaultEncounter = PresetUtils.makePresetEncounter('Default', Encounter.defaultEncounterProto());
export const UmbrinothEncounter = umbrinothPresetEncounter();
export const OnyxiaEncounter = onyxiaPresetEncounter();

export const DefensiveEpWeights = PresetUtils.makePresetEpWeights('Defensive', DefensiveEp);
export const OffensiveEpWeights = PresetUtils.makePresetEpWeights('Offensive', OffensiveEp);

// Another raid member's bleed keeps Rend and Tear up.
export const DefaultOptions = DruidOptions.create({
	startingRage: 0,
	assumeBleedActive: true,
});

export const DefaultConsumables = ConsumesSpec.create({
	flaskId: Consumables.FlaskOfNaturalPrecision.id,
	foodId: Consumables.SavoryTurtleStew.id,
	conjuredId: Consumables.MajorHealthstone9421.id,
	extraIds: [
		Consumables.GoblinSapperCharge.id,
		Consumables.JujuMight.id,
		Consumables.LungJuiceCocktail.id,
		Consumables.JujuPower.id,
		Consumables.RumseyRumBlackLabel.id,
	],
	elixirIds: [Consumables.GiftOfArthas.id, Consumables.ElixirOfThePhalanx.id, Consumables.ElixirOfTheMongoose.id, Consumables.TrollsBloodElixir.id],
	defensivePotId: Consumables.GreaterStoneshieldPotion.id,
	offensivePotId: Consumables.MightyRagePotion.id,
});

export const OtherDefaults: Partial<SimUIOtherDefaults> = {
	profession1: Profession.Engineering,
	profession2: Profession.Blacksmithing,
	race: Race.RaceTauren,
	distanceFromTarget: 25,
	inFrontOfTarget: true,
	tanks: [{ type: UnitReference_Type.Player, index: 0 }],
	reactionTime: 150,
	reactionTimeMax: 350,
	// Every tank spec takes Protection Warrior's healing model.
	healingModel: RAID_TARGET_HEALING_MODEL,
};

export const PreRaidGear = PresetUtils.makePresetGear('Pre-Raid', PreRaidGearSet);
export const Phase1Gear = PresetUtils.makePresetGear('Phase 1', Phase1GearSet);

export const DefaultRaidBuffs = RaidBuffs.create({
	arcaneIntellect: true,
	prayerOfSpirit: true,
	markOfTheWild: true,
	powerWordFortitude: true,
	shadowProtection: true,
	fireResistanceAura: true,
	strengthOfEarthTotem: 1,
	graceOfAirTotem: 1,
	windfuryTotem: true,
	battleShout: 1,
});

export const DefaultBuild = PresetUtils.makePresetBuild('Umbrinoth', {
	gear: PreRaidGear,
	talents: DefensiveTalents,
	rotation: ROTATION_ADAPTIVE,
	encounter: UmbrinothEncounter,
	settings: { name: 'Umbrinoth', raidBuffs: DefaultRaidBuffs },
});
