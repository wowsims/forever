import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { AreaType, ConsumesSpec, MobType, Profession, Race } from '@generated/proto/common';
import { FeralCatDruid_Options as FeralDruidOptions } from '@generated/proto/druid';
import { Encounter } from '@sim/raid/encounter';

import { CatEp, HybridEp } from '../feral_ep';
import AdaptiveApl from './apls/adaptive.apl.siml';
import PreRaidGearSet from './gear_sets/cat.gear.siml';
import Phase1GearSet from './gear_sets/phase_1.gear.siml';
import Phase1T1GearSet from './gear_sets/phase_1_t1.gear.siml';
import Phase1ThaloruunGearSet from './gear_sets/phase_1_thaloruun.gear.siml';

// Another raid member's bleed keeps Rend and Tear up.
export const DefaultOptions = FeralDruidOptions.create({ assumeBleedActive: true });

export const DefaultConsumables = ConsumesSpec.create({
	flaskId: Consumables.FlaskOfNaturalAggression.id,
	foodId: Consumables.SwiftstrikeSteak.id,
	conjuredId: Consumables.DemonicRune.id,
	explosiveId: Consumables.EZThroDarkBomb.id,
	mhImbueId: Consumables.DenseWeightstone.id,
	extraIds: [
		Consumables.JujuMight.id,
		Consumables.GroundScorpokAssay.id,
		Consumables.GoblinSapperCharge.id,
		Consumables.JujuPower.id,
		Consumables.RumseyRumBlackLabel.id,
		Consumables.DragonbreathChili.id,
	],
	elixirIds: [
		Consumables.ElixirOfTheMongoose.id,
		Consumables.ElixirOfThePhalanx.id,
		Consumables.GreaterMagebloodElixir.id,
		Consumables.GiftOfArthas.id,
		Consumables.ElixirOfMinorForce.id,
		Consumables.GreaterArcaneElixir.id,
		Consumables.ElixirOfFirePower.id,
	],
	swapMhImbueId: Consumables.DenseWeightstone.id,
	resourcePotId: Consumables.MajorManaPotion.id,
	offensivePotId: Consumables.MightyRagePotion.id,
});

export const OtherDefaults = {
	distanceFromTarget: 25,
	profession1: Profession.Engineering,
	profession2: Profession.Enchanting,
	race: Race.RaceNightElf,
	reactionTime: 150,
	reactionTimeMax: 350,
};

export const DefaultEp = CatEp;
export const DefaultEpWeights = PresetUtils.makePresetEpWeights('Cat', DefaultEp);
export const HybridEpWeights = PresetUtils.makePresetEpWeights('Hybrid', HybridEp);

// Sapper can be used without leaving Cat Form.
export const JVMES_APL = {
	...PresetUtils.makePresetAPLRotation('Adaptive Cat', AdaptiveApl),
	tooltip: 'Maintains Faerie Fire and bleeds, and uses optional consumables and racials. Supports an MCP opener from the weapon swap slot.',
};
export const CatTalents = PresetUtils.makePresetTalents('Cat', '050022-53200032023012125001-055');
export const HybridTalents = PresetUtils.makePresetTalents('Hybrid', '050012-50230302123110125011-055');

export const PreRaidGear = PresetUtils.makePresetGear('Pre-Raid', PreRaidGearSet);
export const Phase1Gear = PresetUtils.makePresetGear('Phase 1', Phase1GearSet);
export const Phase1ThaloruunGear = PresetUtils.makePresetGear('Phase 1 Thaloruun', Phase1ThaloruunGearSet);
export const Phase1T1Gear = PresetUtils.makePresetGear('Phase 1 T1', Phase1T1GearSet);

const encounter = Encounter.defaultEncounterProto();
encounter.duration = 140;
encounter.durationVariation = 70;
encounter.areaTypes.push(AreaType.AreaTypeHaunted);
encounter.targets[0].mobType = MobType.MobTypeHumanoid;
export const DefaultEncounter = PresetUtils.makePresetEncounter('Default', encounter);
