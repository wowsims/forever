import { ItemSlot } from '@generated/proto/common';
import { translateSlotName } from '@i18n/localization';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { SPELL_TOOLTIP_ID } from '@sim/proto/tooltips';
import { renderWithHost } from '@testing/react';
import { describe, expect, it, vi } from 'vitest';

import { getEmptySlotIconUrl } from '../../model/empty_slot_icons';

const useActionId = vi.hoisted(() => vi.fn(() => ({ iconUrl: 'item-icon.jpg', name: '', href: 'https://wowhead.com/item=1', ready: true })));

vi.mock('@sim/hooks/useActionId', () => ({ useActionId }));
vi.mock('@sim/hooks/usePlayerStore', () => ({ usePlayerStore: () => ({}) }));

const { SlotRailIcon } = await import('./SlotRailIcon');

const equippedItem = (id: number) =>
	({
		id,
		asActionId: () => ({ itemId: id, spellId: 0 }),
	}) as unknown as EquippedItem;

const setup = (props: Partial<Parameters<typeof SlotRailIcon>[0]> = {}) => {
	const onOpen = vi.fn();
	const result = renderWithHost(<SlotRailIcon slot={ItemSlot.ItemSlotHead} item={null} active={false} tooltipId="rail-tooltip" onOpen={onOpen} {...props} />);
	return { ...result, onOpen };
};

describe('SlotRailIcon', () => {
	it('marks the wrapper with the slot and only goes active when told to', () => {
		const { container, rerender } = setup({ slot: ItemSlot.ItemSlotFeet, active: false });
		let wrapper = container.querySelector<HTMLElement>('[data-testid="item-picker-icon-wrapper"]')!;
		expect(wrapper.dataset.slot).toBe(String(ItemSlot.ItemSlotFeet));
		expect(wrapper.hasAttribute('data-active')).toBe(false);

		rerender(<SlotRailIcon slot={ItemSlot.ItemSlotFeet} item={null} active={true} tooltipId="rail-tooltip" onOpen={vi.fn()} />);
		wrapper = container.querySelector<HTMLElement>('[data-testid="item-picker-icon-wrapper"]')!;
		expect(wrapper.hasAttribute('data-active')).toBe(true);
	});

	it('shows the equipped item icon when a slot is filled', () => {
		const { container } = setup({ item: equippedItem(1) });
		const anchor = container.querySelector<HTMLElement>('[data-testid="item-picker-icon"]')!;
		expect(anchor.style.backgroundImage).toContain('item-icon.jpg');
	});

	it('falls back to the empty slot icon, which differs per slot, when no item is equipped', () => {
		const head = setup({ slot: ItemSlot.ItemSlotHead, item: null });
		const feet = setup({ slot: ItemSlot.ItemSlotFeet, item: null });
		const headAnchor = head.container.querySelector<HTMLElement>('[data-testid="item-picker-icon"]')!;
		const feetAnchor = feet.container.querySelector<HTMLElement>('[data-testid="item-picker-icon"]')!;
		expect(headAnchor.style.backgroundImage).toContain(getEmptySlotIconUrl(ItemSlot.ItemSlotHead));
		expect(feetAnchor.style.backgroundImage).toContain(getEmptySlotIconUrl(ItemSlot.ItemSlotFeet));
		expect(headAnchor.style.backgroundImage).not.toBe(feetAnchor.style.backgroundImage);
	});

	it('opens the picker exactly once on click and links to the resolved action id', () => {
		const { container, onOpen } = setup({ item: equippedItem(1) });
		const anchor = container.querySelector<HTMLAnchorElement>('[data-testid="item-picker-icon"]')!;
		expect(anchor.href).toBe('https://wowhead.com/item=1');

		anchor.click();
		expect(onOpen).toHaveBeenCalledTimes(1);
	});

	it('carries the shared tooltip id and the translated slot label', () => {
		const { container } = setup({ slot: ItemSlot.ItemSlotWaist, tooltipId: 'rail-tooltip' });
		const anchor = container.querySelector<HTMLElement>('[data-testid="item-picker-icon"]')!;
		expect(anchor.dataset.tooltipId).toBe('rail-tooltip');
		expect(anchor.dataset.slotLabel).toBe(translateSlotName(ItemSlot.ItemSlotWaist));
	});

	it('opens the item’s tooltip on a filled slot, and the rail’s on an empty one', () => {
		const anchor = (container: HTMLElement) => container.querySelector<HTMLElement>('[data-testid="item-picker-icon"]')!;
		const filled = anchor(setup({ item: equippedItem(1) }).container);
		expect(filled.dataset.tooltipId).toBe(SPELL_TOOLTIP_ID);
		expect(filled.dataset.itemTooltip).toBe('1');

		const empty = anchor(setup({ item: null }).container);
		expect(empty.dataset.tooltipId).toBe('rail-tooltip');
		expect(empty.hasAttribute('data-item-tooltip')).toBe(false);
	});
});
