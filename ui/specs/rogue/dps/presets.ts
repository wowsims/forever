import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { ConsumesSpec, PseudoStat, Spec, Stat } from '@generated/proto/common';
import { Rogue_Options as RogueOptions, Rogue_Rotation as RogueRotation } from '@generated/proto/rogue';
import { SavedTalents } from '@generated/proto/ui';
import { onyxiaMeleePlan } from '@sim/proto/sim_tables_auto_gen';
import { Stats } from '@sim/proto/stats';
import { Encounter } from '@sim/raid/encounter';
import { onyxiaDPSEncounterProto } from '@sim/raid/onyxia';

import DefaultAPL from './apls/default.apl.json';
import BackstabBisGear from './gear_sets/backstab/backstab.gear.json';
import BackstabPreRaidGear from './gear_sets/backstab/backstab_preraid.gear.json';
import HemoBisGear from './gear_sets/hemo/hemo.gear.json';
import HemoPreRaidGear from './gear_sets/hemo/hemo_preraid.gear.json';
import MutiBisGear from './gear_sets/muti/muti.gear.json';
import MutiPreRaidGear from './gear_sets/muti/muti_preraid.gear.json';
import SinisterArBisGear from './gear_sets/sinister/sinister_ar.gear.json';
import SinisterPreRaidGear from './gear_sets/sinister/sinister_preraid.gear.json';
import SinisterVenomBisGear from './gear_sets/sinister/sinister_venom.gear.json';

// Preset options for this spec.

export const TALENTS_MUTILATE_ASN = {
	name: 'Asn Muti',
	data: SavedTalents.create({
		talentsString: '00530311231251031-32030302020103-001',
	}),
};
export const TALENTS_COMBAT_SS = {
	name: 'Combat SS',
	data: SavedTalents.create({
		talentsString: '00530320201-3200132202012321551',
	}),
};
export const TALENTS_COMBAT_BS = {
	name: 'Combat BS',
	data: SavedTalents.create({
		talentsString: '005303002-3203030202012321351-005',
	}),
};
export const TALENTS_SUB_NO_SLICE = {
	name: 'Death Mark no Slice',
	data: SavedTalents.create({
		talentsString: '005320012-320002-025210231321101151',
	}),
};
export const TALENTS_SUB_WITH_SLICE = {
	name: 'Death Mark with Slice',
	data: SavedTalents.create({
		talentsString: '005303012-320001-025210231321101151',
	}),
};
export const TALENTS_COMBAT_VENOM = {
	name: 'Combat Venom',
	data: SavedTalents.create({
		talentsString: '00530320241001-320013220201232115',
	}),
};
export const TALENTS_HEMO_SF = {
	name: 'Hemo Seal Fate',
	data: SavedTalents.create({
		talentsString: '0053031121135102-02-0052030313210001',
	}),
};

export const DEFAULT_APL = PresetUtils.makePresetAPLRotation('Direct APL', DefaultAPL);

export const DEFAULT_SIMPLE_ROTATION = RogueRotation.create({
	useBackstab: false,
	useExposeArmor: false,
	startInStealth: false,
	useSliceAndDice: true,
});
export const SIMPLE_ROTATION = PresetUtils.makePresetSimpleRotation('Configurable', Spec.SpecRogue, DEFAULT_SIMPLE_ROTATION);
const SIMPLE_BACKSTAB_BUILD_ROTATION = PresetUtils.makePresetSimpleRotation(
	'Configurable',
	Spec.SpecRogue,
	RogueRotation.create({ useBackstab: true, useExposeArmor: false, useSliceAndDice: true }),
);
const SIMPLE_NO_SLICE_BUILD_ROTATION = PresetUtils.makePresetSimpleRotation(
	'Configurable',
	Spec.SpecRogue,
	RogueRotation.create({ useBackstab: false, useExposeArmor: false, useSliceAndDice: false }),
);

export const BACKSTAB_GEAR = PresetUtils.makePresetGear('Pre-raid', BackstabPreRaidGear, { group: 'Backstab' });
export const BACKSTAB_BIS_GEAR = PresetUtils.makePresetGear('BiS', BackstabBisGear, { group: 'Backstab' });
export const MUTI_GEAR = PresetUtils.makePresetGear('Pre-raid', MutiPreRaidGear, { group: 'Mutilate' });
export const MUTI_BIS_GEAR = PresetUtils.makePresetGear('BiS', MutiBisGear, { group: 'Mutilate' });
export const SINISTER_GEAR = PresetUtils.makePresetGear('Pre-raid', SinisterPreRaidGear, { group: 'Sinister Strike' });
export const SINISTER_VENOM_BIS_GEAR = PresetUtils.makePresetGear('Venom BiS', SinisterVenomBisGear, { group: 'Sinister Strike' });
export const SINISTER_AR_BIS_GEAR = PresetUtils.makePresetGear('Deep Combat BiS', SinisterArBisGear, { group: 'Sinister Strike' });
export const HEMO_GEAR = PresetUtils.makePresetGear('Pre-raid', HemoPreRaidGear, { group: 'Hemorrhage' });
export const HEMO_BIS_GEAR = PresetUtils.makePresetGear('BiS', HemoBisGear, { group: 'Hemorrhage' });

// Preset options for EP weights
export const EP_PRESET_COMBAT_SINISTER = PresetUtils.makePresetEpWeights(
	'Combat Sinister',
	Stats.fromMap(
		{
			[Stat.StatStamina]: 0.01,
			[Stat.StatAgility]: 1.96,
			[Stat.StatStrength]: 1.1,
			[Stat.StatCritRating]: 1.7,
			[Stat.StatHasteRating]: 1.72,
			[Stat.StatHitRating]: 2.42,
			[Stat.StatExpertiseRating]: 2.55,
			[Stat.StatArmorPenetration]: 0.41,
			[Stat.StatSpellPiercing]: 0.19,
			[Stat.StatAttackPower]: 1.0,
			[Stat.StatPhysicalDamage]: 7.97,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 10.57,
			[PseudoStat.PseudoStatOffHandDps]: 2.93,
		},
	),
);

export const EP_PRESET_COMBAT_DAGS = PresetUtils.makePresetEpWeights(
	'Combat Daggers',
	Stats.fromMap(
		{
			[Stat.StatStamina]: 0.01,
			[Stat.StatAgility]: 1.95,
			[Stat.StatStrength]: 1.1,
			[Stat.StatCritRating]: 1.68,
			[Stat.StatHasteRating]: 1.7,
			[Stat.StatHitRating]: 2.35,
			[Stat.StatExpertiseRating]: 2.21,
			[Stat.StatArmorPenetration]: 0.43,
			[Stat.StatSpellPiercing]: 0.21,
			[Stat.StatAttackPower]: 1.0,
			[Stat.StatPhysicalDamage]: 9.9,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 10.18,
			[PseudoStat.PseudoStatOffHandDps]: 2.97,
		},
	),
);

export const EP_PRESET_SUBTLETY = PresetUtils.makePresetEpWeights(
	'Subtlety',
	Stats.fromMap(
		{
			[Stat.StatStamina]: 0.01,
			[Stat.StatAgility]: 1.93,
			[Stat.StatStrength]: 1.1,
			[Stat.StatCritRating]: 1.63,
			[Stat.StatHasteRating]: 1.43,
			[Stat.StatHitRating]: 2.12,
			[Stat.StatExpertiseRating]: 2.42,
			[Stat.StatArmorPenetration]: 0.33,
			[Stat.StatSpellPiercing]: 0.16,
			[Stat.StatAttackPower]: 1.0,
			[Stat.StatPhysicalDamage]: 6.83,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 10.47,
			[PseudoStat.PseudoStatOffHandDps]: 2.27,
		},
	),
);

export const EP_PRESET_ASSASSINATION = PresetUtils.makePresetEpWeights(
	'Assassination',
	Stats.fromMap(
		{
			[Stat.StatStamina]: 0.01,
			[Stat.StatAgility]: 2.06,
			[Stat.StatStrength]: 1.1,
			[Stat.StatCritRating]: 2.02,
			[Stat.StatHasteRating]: 1.93,
			[Stat.StatHitRating]: 2.8,
			[Stat.StatExpertiseRating]: 2.77,
			[Stat.StatArmorPenetration]: 0.4,
			[Stat.StatSpellPiercing]: 0.65,
			[Stat.StatAttackPower]: 1.0,
			[Stat.StatPhysicalDamage]: 10.55,
		},
		{
			[PseudoStat.PseudoStatMainHandDps]: 8.44,
			[PseudoStat.PseudoStatOffHandDps]: 4.16,
		},
	),
);

export const DefaultOptions = RogueOptions.create({
	classOptions: {},
});

export const DefaultConsumables = ConsumesSpec.create({
	flaskId: Consumables.FlaskOfNaturalPrecision.id,
	elixirIds: [Consumables.ElixirOfTheMongoose.id, Consumables.ElixirOfGreaterFortitude.id, Consumables.ElixirOfMinorForce.id],
	extraIds: [Consumables.JujuMight.id, Consumables.JujuPower.id, Consumables.GroundScorpokAssay.id, Consumables.DragonbreathChili.id],
	foodId: Consumables.SwiftstrikeSteak.id,
	offensivePotId: Consumables.MajorFrenzyPotion.id,
	conjuredId: Consumables.ThistleTea.id,
	mhImbueId: Consumables.ElementalSharpeningStone.id,
	ohImbueId: Consumables.ElementalSharpeningStone.id,
	mhWeaponImbueId: Consumables.InstantPoisonVI.id,
	ohWeaponImbueId: Consumables.DeadlyPoisonIV.id,
});

const FlippedPoisons = ConsumesSpec.create({
	...DefaultConsumables,
	mhWeaponImbueId: Consumables.DeadlyPoisonIV.id,
	ohWeaponImbueId: Consumables.InstantPoisonVI.id,
});

const IP_MH_Settings = {
	name: 'Instant MH',
	consumables: DefaultConsumables,
};
const DP_MH_Settings = {
	name: 'Deadly MH',
	consumables: FlippedPoisons,
};

export const PRESET_BUILD_MUTILATE_ASN = PresetUtils.makePresetBuild('Pre-raid', {
	group: 'Mutilate',
	talents: TALENTS_MUTILATE_ASN,
	rotation: SIMPLE_ROTATION,
	gear: MUTI_GEAR,
	settings: IP_MH_Settings,
	epWeights: EP_PRESET_ASSASSINATION,
});
export const PRESET_BUILD_MUTILATE_ASN_BIS = PresetUtils.makePresetBuild('BiS', {
	group: 'Mutilate',
	talents: TALENTS_MUTILATE_ASN,
	rotation: SIMPLE_ROTATION,
	gear: MUTI_BIS_GEAR,
	settings: IP_MH_Settings,
	epWeights: EP_PRESET_ASSASSINATION,
});

export const PRESET_BUILD_COMBAT_SS = PresetUtils.makePresetBuild('Pre-raid', {
	group: 'Combat Sinister Strike',
	talents: TALENTS_COMBAT_SS,
	rotation: SIMPLE_ROTATION,
	gear: SINISTER_GEAR,
	settings: DP_MH_Settings,
	epWeights: EP_PRESET_COMBAT_SINISTER,
});
export const PRESET_BUILD_COMBAT_SS_BIS = PresetUtils.makePresetBuild('BiS', {
	group: 'Combat Sinister Strike',
	talents: TALENTS_COMBAT_SS,
	rotation: SIMPLE_ROTATION,
	gear: SINISTER_AR_BIS_GEAR,
	settings: DP_MH_Settings,
	epWeights: EP_PRESET_COMBAT_SINISTER,
});

export const PRESET_BUILD_COMBAT_BS = PresetUtils.makePresetBuild('Pre-raid', {
	group: 'Combat Backstab',
	talents: TALENTS_COMBAT_BS,
	rotation: SIMPLE_BACKSTAB_BUILD_ROTATION,
	gear: BACKSTAB_GEAR,
	settings: DP_MH_Settings,
	epWeights: EP_PRESET_COMBAT_DAGS,
});
export const PRESET_BUILD_COMBAT_BS_BIS = PresetUtils.makePresetBuild('BiS', {
	group: 'Combat Backstab',
	talents: TALENTS_COMBAT_BS,
	rotation: SIMPLE_BACKSTAB_BUILD_ROTATION,
	gear: BACKSTAB_BIS_GEAR,
	settings: DP_MH_Settings,
	epWeights: EP_PRESET_COMBAT_DAGS,
});

export const PRESET_BUILD_SUB_HEMO = PresetUtils.makePresetBuild('Pre-raid', {
	group: 'Subtlety Death Mark',
	talents: TALENTS_SUB_NO_SLICE,
	rotation: SIMPLE_NO_SLICE_BUILD_ROTATION,
	gear: HEMO_GEAR,
	settings: DP_MH_Settings,
	epWeights: EP_PRESET_SUBTLETY,
});
export const PRESET_BUILD_SUB_HEMO_BIS = PresetUtils.makePresetBuild('BiS', {
	group: 'Subtlety Death Mark',
	talents: TALENTS_SUB_NO_SLICE,
	rotation: SIMPLE_NO_SLICE_BUILD_ROTATION,
	gear: HEMO_BIS_GEAR,
	settings: DP_MH_Settings,
	epWeights: EP_PRESET_SUBTLETY,
});

export const PRESET_BUILD_COM_VEN = PresetUtils.makePresetBuild('Pre-raid', {
	group: 'Combat Venom',
	talents: TALENTS_COMBAT_VENOM,
	rotation: SIMPLE_ROTATION,
	gear: SINISTER_GEAR,
	settings: IP_MH_Settings,
	epWeights: EP_PRESET_COMBAT_SINISTER,
});
export const PRESET_BUILD_COM_VEN_BIS = PresetUtils.makePresetBuild('BiS', {
	group: 'Combat Venom',
	talents: TALENTS_COMBAT_VENOM,
	rotation: SIMPLE_ROTATION,
	gear: SINISTER_VENOM_BIS_GEAR,
	settings: IP_MH_Settings,
	epWeights: EP_PRESET_COMBAT_SINISTER,
});

export const PRESET_BUILD_HEMO_SF = PresetUtils.makePresetBuild('Pre-raid', {
	group: 'Hemo Seal Fate',
	talents: TALENTS_HEMO_SF,
	rotation: SIMPLE_ROTATION,
	gear: HEMO_GEAR,
	settings: IP_MH_Settings,
	epWeights: EP_PRESET_SUBTLETY,
});
export const PRESET_BUILD_HEMO_SF_BIS = PresetUtils.makePresetBuild('BiS', {
	group: 'Hemo Seal Fate',
	talents: TALENTS_HEMO_SF,
	rotation: SIMPLE_ROTATION,
	gear: HEMO_BIS_GEAR,
	settings: IP_MH_Settings,
	epWeights: EP_PRESET_SUBTLETY,
});

export const OtherDefaults = {
	distanceFromTarget: 5,
};

export const DefaultEncounter = PresetUtils.makePresetEncounter('Default', Encounter.defaultEncounterProto());

export const OnyxiaEncounter = PresetUtils.makePresetEncounter('Onyxia - Melee', onyxiaDPSEncounterProto(onyxiaMeleePlan()));
