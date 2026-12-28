import { ItemSlot, ItemType } from '@generated/proto/common';
import { UIItem as Item } from '@generated/proto/ui';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@i18n/localization', async () => (await import('@testing/sim/localization')).localizationStub);

import { EquippedItem } from './equipped_item';
import { Gear } from './gear';

const item = (id: number, type: ItemType, limitQuantity: number) => new EquippedItem({ item: Item.create({ id, type, limitCategory: 1, limitQuantity }) });

describe('Gear.withEquippedItem limit categories', () => {
	it('keeps as many items of a category as its quantity allows', () => {
		const gear = new Gear({})
			.withEquippedItem(ItemSlot.ItemSlotHead, item(1, ItemType.ItemTypeHead, 2))
			.withEquippedItem(ItemSlot.ItemSlotChest, item(2, ItemType.ItemTypeChest, 2));
		expect(gear.getEquippedItem(ItemSlot.ItemSlotHead)?.id).toBe(1);
		expect(gear.getEquippedItem(ItemSlot.ItemSlotChest)?.id).toBe(2);

		const third = gear.withEquippedItem(ItemSlot.ItemSlotLegs, item(3, ItemType.ItemTypeLegs, 2));
		expect(third.getEquippedItem(ItemSlot.ItemSlotHead)?.id).toBe(1);
		expect(third.getEquippedItem(ItemSlot.ItemSlotChest)).toBeNull();
		expect(third.getEquippedItem(ItemSlot.ItemSlotLegs)?.id).toBe(3);

		const swapped = gear.withEquippedItem(ItemSlot.ItemSlotHead, item(4, ItemType.ItemTypeHead, 2));
		expect(swapped.getEquippedItem(ItemSlot.ItemSlotHead)?.id).toBe(4);
		expect(swapped.getEquippedItem(ItemSlot.ItemSlotChest)?.id).toBe(2);
	});

	it('keeps one item of a category with a quantity of 1', () => {
		const gear = new Gear({})
			.withEquippedItem(ItemSlot.ItemSlotFinger1, item(5, ItemType.ItemTypeFinger, 1))
			.withEquippedItem(ItemSlot.ItemSlotFinger2, item(6, ItemType.ItemTypeFinger, 1));
		expect(gear.getEquippedItem(ItemSlot.ItemSlotFinger1)).toBeNull();
		expect(gear.getEquippedItem(ItemSlot.ItemSlotFinger2)?.id).toBe(6);
	});
});
