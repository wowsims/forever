import { ItemSlot, ItemType } from '@generated/proto/common';
import { UIItem as Item } from '@generated/proto/ui';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@i18n/localization', async () => (await import('@testing/sim/localization')).localizationStub);

import { EquippedItem } from './equipped_item';
import { Gear } from './gear';

const item = (id: number, type: ItemType, limitCategory: number) => new EquippedItem({ item: Item.create({ id, type, limitCategory }) });

describe('Gear.withEquippedItem limit categories', () => {
	it("keeps two Artisan's Tier pieces and drops one for a third", () => {
		const gear = new Gear({})
			.withEquippedItem(ItemSlot.ItemSlotHead, item(1, ItemType.ItemTypeHead, 708))
			.withEquippedItem(ItemSlot.ItemSlotChest, item(2, ItemType.ItemTypeChest, 708));
		expect(gear.getEquippedItem(ItemSlot.ItemSlotHead)?.id).toBe(1);
		expect(gear.getEquippedItem(ItemSlot.ItemSlotChest)?.id).toBe(2);

		const third = gear.withEquippedItem(ItemSlot.ItemSlotLegs, item(3, ItemType.ItemTypeLegs, 708));
		expect(third.getEquippedItems().filter(equipped => equipped?.item.limitCategory === 708)).toHaveLength(2);
		expect(third.getEquippedItem(ItemSlot.ItemSlotLegs)?.id).toBe(3);

		const swapped = gear.withEquippedItem(ItemSlot.ItemSlotChest, item(4, ItemType.ItemTypeChest, 708));
		expect(swapped.getEquippedItem(ItemSlot.ItemSlotHead)?.id).toBe(1);
		expect(swapped.getEquippedItem(ItemSlot.ItemSlotChest)?.id).toBe(4);
	});

	it('keeps one item of any other limit category', () => {
		const gear = new Gear({})
			.withEquippedItem(ItemSlot.ItemSlotFinger1, item(5, ItemType.ItemTypeFinger, 710))
			.withEquippedItem(ItemSlot.ItemSlotFinger2, item(6, ItemType.ItemTypeFinger, 710));
		expect(gear.getEquippedItem(ItemSlot.ItemSlotFinger1)).toBeNull();
		expect(gear.getEquippedItem(ItemSlot.ItemSlotFinger2)?.id).toBe(6);
	});
});
