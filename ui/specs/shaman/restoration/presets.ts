import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { ConsumesSpec, Profession } from '@generated/proto/common';
import { RestorationShaman_Options as RestorationShamanOptions } from '@generated/proto/shaman';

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
