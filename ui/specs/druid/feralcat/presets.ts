import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { ConsumesSpec, Profession, Race } from '@generated/proto/common';
import { FeralCatDruid_Options as FeralDruidOptions } from '@generated/proto/druid';
import { SavedTalents } from '@generated/proto/ui';
import { Encounter } from '@sim/raid/encounter';

import { CatEp, HybridEp } from '../feral_ep';
import AdaptiveApl from './apls/adaptive.apl.siml';
import RoleGearSet from './gear_sets/cat.gear.siml';
import HybridGearSet from './gear_sets/hybrid.gear.siml';
import Phase1GearSet from './gear_sets/phase1.gear.siml';
import Phase1T1GearSet from './gear_sets/phase1_t1.gear.siml';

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
	race: Race.RaceTauren,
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
export const CatTalents = PresetUtils.makePresetTalents('Cat', SavedTalents.create({ talentsString: '050022-53200032023012125001-055' }));
export const HybridTalents = PresetUtils.makePresetTalents('Hybrid', SavedTalents.create({ talentsString: '050012-50230302123110125011-055' }));

export const CatGear = PresetUtils.makePresetGear('Cat', RoleGearSet);
export const Phase1Gear = PresetUtils.makePresetGear('Phase 1', Phase1GearSet);
export const Phase1T1Gear = PresetUtils.makePresetGear('Phase 1 T1', Phase1T1GearSet);
export const HybridGear = PresetUtils.makePresetGear('Hybrid', HybridGearSet, {
	tooltip: 'Shared Hybrid gear for this role, with The Unstoppable Force with Superior Impact and Idol of Ferocity equipped before the pull.',
});

const encounter = Encounter.defaultEncounterProto();
encounter.duration = 180;
encounter.durationVariation = 5;
export const DefaultEncounter = PresetUtils.makePresetEncounter('Default', encounter);
