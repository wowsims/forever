import { ItemRandomSuffix } from '@generated/proto/common';
import { UIEnchant as Enchant, UIItem as Item } from '@generated/proto/ui';
import { translateProtoStatName } from '@i18n/localization';
import { Player } from '@sim/player/player';
import { ActionId } from '@sim/proto/action_id';
import { EquippedItem } from '@sim/proto/equipped_item';
import { baseIlvl } from '@sim/proto/items';

import { GearData, ItemData } from '../types';

export const itemsTabData = (player: Player<any>, gearData: GearData, items: Item[]): ItemData<Item, string>[] =>
	items.map(item => {
		const equippedItem = new EquippedItem({ item });
		return {
			item: item,
			id: item.id,
			actionId: equippedItem.asActionId(),
			ilvl: baseIlvl(item),
			name: item.name,
			searchText: item.name,
			quality: item.quality,
			nameDescription: item.nameDescription,
			phase: item.phase,
			ignoreEPFilter: false,
			onEquip: item => {
				const current = gearData.getEquippedItem();
				const equipped = current ? current.withItem(item) : new EquippedItem({ item });
				gearData.equipItem(equipped.withRandomSuffix(player.getBestRandomSuffix(item)));
			},
		};
	});

export const byLvlDescending = (itemA: Enchant, itemB: Enchant) => itemB.lvl - itemA.lvl || itemB.effectId - itemA.effectId;

// An enchant shows the item that puts it on, such as an armor kit, else the spell that does, never its recipe. Its spellId
// can be the spell the enchant grants.
export const enchantActionId = (enchant: Enchant): ActionId =>
	enchant.itemId ? ActionId.fromItemId(enchant.itemId) : ActionId.fromSpellId(enchant.applySpellIds[0] ?? enchant.spellId);

const enchantRow = (
	enchant: Enchant,
	equip: (equippedItem: EquippedItem, enchant: Enchant) => EquippedItem,
	gearData: GearData,
): ItemData<Enchant, string> => ({
	item: enchant,
	id: enchant.effectId,
	actionId: enchantActionId(enchant),
	name: enchant.name,
	searchText: enchant.name,
	quality: enchant.quality,
	phase: enchant.phase || 1,
	ignoreEPFilter: true,
	nameDescription: '',
	onEquip: enchant => {
		const equippedItem = gearData.getEquippedItem();
		if (equippedItem) gearData.equipItem(equip(equippedItem, enchant));
	},
});

export const enchantsTabData = (gearData: GearData, enchants: Enchant[]): ItemData<Enchant, string>[] =>
	enchants.sort(byLvlDescending).map(enchant => enchantRow(enchant, (equippedItem, value) => equippedItem.withEnchant(value), gearData));

export const randomSuffixesTabData = (player: Player<any>, gearData: GearData, equippedItem: EquippedItem): ItemData<ItemRandomSuffix, string>[] => {
	const itemProto = equippedItem.item;
	return player.getRandomSuffixes(itemProto).map((randomSuffix: ItemRandomSuffix) => {
		const label = translateProtoStatName(randomSuffix.name);

		return {
			item: randomSuffix,
			id: randomSuffix.id,
			actionId: ActionId.fromRandomSuffix(itemProto, randomSuffix),
			name: label,
			searchText: label,
			quality: itemProto.quality,
			phase: itemProto.phase,
			nameDescription: '',
			ignoreEPFilter: true,
			onEquip: randomSuffix => {
				const equippedItem = gearData.getEquippedItem();
				if (equippedItem) {
					gearData.equipItem(equippedItem.withItem(equippedItem.item).withRandomSuffix(randomSuffix));
				}
			},
		};
	});
};
