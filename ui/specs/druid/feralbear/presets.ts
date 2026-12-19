import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { RaidBuffs } from '@generated/proto/buffs';
import { ConsumesSpec, Encounter as EncounterProto, Profession, Race, UnitReference_Type } from '@generated/proto/common';
import { FeralBearDruid_Options as DruidOptions } from '@generated/proto/druid';
import { SavedTalents } from '@generated/proto/ui';
import { ENCOUNTER_DEFAULTS } from '@sim/constants/encounter';
import { ONYXIA_HEALING_MODEL, RAID_TARGET_HEALING_MODEL } from '@sim/proto/sim_tables_auto_gen';
import { Encounter } from '@sim/raid/encounter';
import { onyxiaEncounterProto } from '@sim/raid/onyxia';
import { OtherDefaults as SimUIOtherDefaults } from '@sim/spec_config';

import { HybridEp } from '../feral_ep';
import AdaptiveApl from './apls/adaptive.apl.siml';
import { BearEp } from './ep';
import RoleGearSet from './gear_sets/bear.gear.siml';
import HybridGearSet from './gear_sets/hybrid.gear.siml';
export const ROTATION_ADAPTIVE = PresetUtils.makePresetAPLRotation('Adaptive Bear', AdaptiveApl);

export const BearTalents = PresetUtils.makePresetTalents('Bear', SavedTalents.create({ talentsString: '-50230332123110125511-055' }));
export const HybridTalents = PresetUtils.makePresetTalents('Hybrid', SavedTalents.create({ talentsString: '050012-50230302123110125011-055' }));

export const DefaultEncounter = PresetUtils.makePresetEncounter('Default', Encounter.defaultEncounterProto());
export const OnyxiaEncounter = PresetUtils.makePresetEncounter('Onyxia - P1', onyxiaEncounterProto(), ONYXIA_HEALING_MODEL);

export const DefaultEp = BearEp;
export const DefaultEpWeights = PresetUtils.makePresetEpWeights('Bear', DefaultEp);
export const HybridEpWeights = PresetUtils.makePresetEpWeights('Hybrid', HybridEp);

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

export const BearGear = PresetUtils.makePresetGear('Bear', RoleGearSet);
export const HybridGear = PresetUtils.makePresetGear('Hybrid', HybridGearSet, {
	tooltip: 'Shared Hybrid gear for this role, with Unyielding Maul with Weapon Recovery and Idol of Brutality equipped before the pull.',
});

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
	gear: BearGear,
	talents: BearTalents,
	rotation: ROTATION_ADAPTIVE,
	encounter: {
		name: 'Umbrinoth',
		presetPath: 'Barrow Deeps/Umbrinoth',
		// Use the midpoint and half-range of the logged kill times (EV-0317).
		encounter: EncounterProto.create({ ...ENCOUNTER_DEFAULTS, duration: 493, durationVariation: 22 }),
		tanks: OtherDefaults.tanks,
		targetDummies: 0,
	},
	settings: { name: 'Umbrinoth', raidBuffs: DefaultRaidBuffs },
});
