import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { ConsumesSpec, Profession } from '@generated/proto/common';
import { RestorationShaman_Options as RestorationShamanOptions } from '@generated/proto/shaman';
import { SavedTalents } from '@generated/proto/ui';

import ChainHealApl from './rotations/chain_heal.apl.json';
import ManaFirstApl from './rotations/mana_first.apl.json';

export const ChainHealRotation = PresetUtils.makePresetAPLRotation('Chain Heal', ChainHealApl);
export const ManaFirstRotation = PresetUtils.makePresetAPLRotation('Chain Heal (Rank 1 Riptide)', ManaFirstApl);
export const RestorationTalents = PresetUtils.makePresetTalents('Riptide', SavedTalents.create({ talentsString: '--5533523315513151' }));

export const DefaultOptions = RestorationShamanOptions.create({
	classOptions: {},
});

export const DefaultConsumables = ConsumesSpec.create({
	flaskId: Consumables.FlaskOfDistilledWisdom.id,
	foodId: Consumables.SagesTea.id,
	mhImbueId: Consumables.LesserManaOil.id,
	resourcePotId: Consumables.MajorManaPotion.id,
	conjuredId: Consumables.DemonicRune.id,
	elixirIds: [Consumables.GreaterClericsElixir.id, Consumables.ElixirOfTheOwl.id, Consumables.GreaterMagebloodElixir.id, Consumables.ElixirOfThePhalanx.id],
});

export const OtherDefaults = {
	distanceFromTarget: 20,
	profession1: Profession.Leatherworking,
	profession2: Profession.Enchanting,
};
