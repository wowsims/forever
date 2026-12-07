import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { ConsumesSpec, HealingModel, Profession, Race, UnitReference_Type } from '@generated/proto/common';
import { FeralBearDruid_Options as DruidOptions } from '@generated/proto/druid';
import { SavedTalents } from '@generated/proto/ui';
import { Encounter } from '@sim/raid/encounter';
import { OtherDefaults as SimUIOtherDefaults } from '@sim/spec_config';

import { BearEp, HybridEp } from '../feral_ep';
import AdaptiveApl from './apls/adaptive.apl.siml';
import RoleGearSet from './gear_sets/bear.gear.siml';
import HybridGearSet from './gear_sets/hybrid.gear.siml';
export const ROTATION_ADAPTIVE = PresetUtils.makePresetAPLRotation('Adaptive Bear', AdaptiveApl);

export const BearTalents = PresetUtils.makePresetTalents('Bear', SavedTalents.create({ talentsString: '050022-5023030212310112501-055' }));
export const HybridTalents = PresetUtils.makePresetTalents('Hybrid', SavedTalents.create({ talentsString: '050012-50230302123110125011-055' }));

const encounter = Encounter.defaultEncounterProto();
encounter.duration = 180;
encounter.durationVariation = 5;
export const DefaultEncounter = PresetUtils.makePresetEncounter('Default', encounter);

export const DefaultEp = BearEp;
export const DefaultEpWeights = PresetUtils.makePresetEpWeights('Bear', DefaultEp);
export const HybridEpWeights = PresetUtils.makePresetEpWeights('Hybrid', HybridEp);

// Another raid member's bleed keeps Rend and Tear up.
export const DefaultOptions = DruidOptions.create({
	startingRage: 0,
	assumeBleedActive: true,
});

export const DefaultConsumables = ConsumesSpec.create({
	flaskId: Consumables.FlaskOfTheTitans.id,
	foodId: Consumables.SavoryTurtleStew.id,
	conjuredId: Consumables.MajorHealthstone9421.id,
	explosiveId: Consumables.EZThroDarkBomb.id,
	mhImbueId: Consumables.DenseWeightstone.id,
	extraIds: [
		Consumables.GoblinSapperCharge.id,
		Consumables.JujuMight.id,
		Consumables.LungJuiceCocktail.id,
		Consumables.RumseyRumBlackLabel.id,
		Consumables.JujuPower.id,
		Consumables.DragonbreathChili.id,
	],
	elixirIds: [
		Consumables.GiftOfArthas.id,
		Consumables.ElixirOfTheMongoose.id,
		Consumables.ElixirOfThePhalanx.id,
		Consumables.ElixirOfMinorForce.id,
		Consumables.GreaterArcaneElixir.id,
		Consumables.ElixirOfFirePower.id,
	],
	defensivePotId: Consumables.GreaterStoneshieldPotion.id,
	offensivePotId: Consumables.MightyRagePotion.id,
});

export const OtherDefaults: Partial<SimUIOtherDefaults> = {
	profession1: Profession.Engineering,
	profession2: Profession.Enchanting,
	race: Race.RaceTauren,
	distanceFromTarget: 25,
	inFrontOfTarget: true,
	tanks: [{ type: UnitReference_Type.Player, index: 0 }],
	reactionTime: 150,
	reactionTimeMax: 350,
	// 2.4 x the 806 damage taken per second of the Bear gear against the default target, as for Protection Warrior.
	healingModel: HealingModel.create({
		hps: 1930,
		cadenceSeconds: 0.4,
		cadenceVariation: 1.2,
		absorbFrac: 0.02,
		burstWindow: 6,
		inspirationUptime: 0.25,
	}),
};

export const BearGear = PresetUtils.makePresetGear('Bear', RoleGearSet);
export const HybridGear = PresetUtils.makePresetGear('Hybrid', HybridGearSet, {
	tooltip: 'Shared Hybrid gear for this role, with Unyielding Maul with Weapon Recovery and Idol of Brutality equipped before the pull.',
});

export const DefaultBuild = PresetUtils.makePresetBuild('Default', {
	gear: BearGear,
	talents: HybridTalents,
});
