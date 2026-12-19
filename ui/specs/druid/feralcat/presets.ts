import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { ConsumesSpec, Profession, PseudoStat, Race, Stat } from '@generated/proto/common';
import { FeralCatDruid_Options as FeralDruidOptions } from '@generated/proto/druid';
import { SavedTalents } from '@generated/proto/ui';
import { Stats } from '@sim/proto/stats';
import { Encounter } from '@sim/raid/encounter';

import { HybridEp } from '../feral_ep';
import AdaptiveApl from './apls/adaptive.apl.siml';
import RoleGearSet from './gear_sets/cat.gear.siml';
import HybridGearSet from './gear_sets/hybrid.gear.siml';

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

// Personal DPS per point from Phase 1 Cat gear across the 13 Hyjal bosses.
export const DefaultEp = Stats.fromMap(
	{
		[Stat.StatStrength]: 0.736975761,
		[Stat.StatAgility]: 0.828382127,
		[Stat.StatIntellect]: 0.016771784,
		[Stat.StatSpirit]: 0.011084746,
		[Stat.StatAttackPower]: 0.305684448,
		[Stat.StatFeralAttackPower]: 0.305577092,
		[Stat.StatHitRating]: 0.491357385,
		[Stat.StatCritRating]: 0.643690134,
		[Stat.StatHasteRating]: 0.423767987,
		[Stat.StatArmorPenetration]: 0.11299901,
		[Stat.StatExpertiseRating]: 0.620337266,
		[Stat.StatMP5]: 0.03628392,
		[Stat.StatPhysicalDamage]: 2.260044312,
	},
	{
		[PseudoStat.PseudoStatMainHandDps]: 2.740935923,
		[PseudoStat.PseudoStatFeralCombatSkill]: 5.017608819,
	},
);
export const DefaultEpWeights = PresetUtils.makePresetEpWeights('Cat', DefaultEp);
export const HybridEpWeights = PresetUtils.makePresetEpWeights('Hybrid', HybridEp);

// Sapper can be used without leaving Cat Form.
export const JVMES_APL = {
	...PresetUtils.makePresetAPLRotation('Adaptive Cat', AdaptiveApl),
	tooltip: 'Maintains Faerie Fire and bleeds, and uses optional consumables and racials. Supports an MCP opener from the weapon swap slot.',
};
export const CatTalents = PresetUtils.makePresetTalents('Cat', SavedTalents.create({ talentsString: '050021-53200032123012125001-055' }));
export const HybridTalents = PresetUtils.makePresetTalents('Hybrid', SavedTalents.create({ talentsString: '050012-50230302123110125011-055' }));

export const CatGear = PresetUtils.makePresetGear('Pre-Raid', RoleGearSet);
export const HybridGear = PresetUtils.makePresetGear('Hybrid', HybridGearSet, {
	tooltip: 'Shared Hybrid gear for this role, with The Unstoppable Force with Superior Impact and Idol of Ferocity equipped before the pull.',
});

const encounter = Encounter.defaultEncounterProto();
encounter.duration = 180;
encounter.durationVariation = 5;
export const DefaultEncounter = PresetUtils.makePresetEncounter('Default', encounter);
