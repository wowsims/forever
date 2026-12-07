import type { SelectorModalProps } from '@features/gear/components/SelectorModal';
import { ALL_ITEM_SLOTS } from '@features/gear/model/gear_data';
import { SelectorModalTabs } from '@features/gear/types';
import { ItemSlot } from '@generated/proto/common';
import { BulkSimItemSlot } from '@sim/bulk/constants_auto_gen';
import { Gear } from '@sim/proto/gear';
import { patchBulkState } from '@sim/settings/bulk_settings';
import type { BulkSlice } from '@sim/state/sim_store';
import { PLAYER_FIELDS, seedKeyed, zeroVersions } from '@sim/state/sim_store';
import { renderWithHost } from '@testing/react';
import { makeBulkPlayer } from '@testing/sim/bulk_player';
import { makeEquippedItem } from '@testing/storybook/fixtures/gear';
import { fireEvent, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { BulkGearStrip } from './BulkGearStrip';

const sim = vi.hoisted(() => ({ ready: true }));
vi.mock('@sim/hooks/useSimReady', () => ({ useSimReady: () => sim.ready }));
// A worn item's icon and tooltip load the item database, which no test serves.
vi.mock('@sim/hooks/useActionId', () => ({ useActionId: () => ({ iconUrl: '', name: '', href: '', ready: true }) }));
vi.mock('@sim/proto/action_id/tooltip_data', () => ({ equippedItemWowheadTooltipData: () => new Promise<string>(() => {}) }));
vi.mock('@features/gear/components/SelectorModal', () => ({
	SelectorModal: ({ state }: SelectorModalProps) => (
		<div
			data-testid="selector"
			data-open={state.open}
			data-slot={state.request?.slot}
			data-tab={state.request?.tab}
			data-item={state.request?.gearData.getEquippedItem()?.item.name}
		/>
	),
}));

const WORN = makeEquippedItem({ item: { id: 16863, name: 'Gauntlets of Might', icon: 'inv_gauntlets_10' } });
const HANDS = ALL_ITEM_SLOTS.indexOf(ItemSlot.ItemSlotHands);
const RING = makeEquippedItem({ item: { id: 17713, name: 'Blackstone Ring', icon: 'inv_jewelry_ring_17' } });
const RING_2 = ALL_ITEM_SLOTS.indexOf(ItemSlot.ItemSlotFinger2);
const RING_FROZEN = { frozenItems: new Map([[BulkSimItemSlot.ItemSlotFinger, RING]]) };

const mount = (bulk: Partial<BulkSlice> = {}) => {
	const gear = new Gear({ [ItemSlot.ItemSlotHands]: WORN, [ItemSlot.ItemSlotFinger2]: RING });
	const player = makeBulkPlayer({ getEquippedItem: (slot: ItemSlot) => gear.getEquippedItem(slot) });
	seedKeyed(player.sim.store, 'players', player.storeKey, { gear, v: zeroVersions(PLAYER_FIELDS) } as never);
	patchBulkState(player, bulk);
	renderWithHost(<BulkGearStrip />, { player, sim: player.sim });
	return screen.getAllByTestId('bulk-gear-strip-icon');
};

describe('BulkGearStrip', () => {
	beforeEach(() => {
		sim.ready = true;
	});

	it('shows one icon per gear slot, and names the item a slot holds', () => {
		const icons = mount();

		expect(icons).toHaveLength(ALL_ITEM_SLOTS.length);
		expect(icons[HANDS].getAttribute('aria-label')).toContain('Gauntlets of Might');
		expect(screen.getByTestId('selector').dataset.open).toBe('false');
	});

	it('opens the gear selector on the worn item of the slot whose icon is clicked', () => {
		const icons = mount();

		fireEvent.click(icons[HANDS]);

		const selector = screen.getByTestId('selector');
		expect(selector.dataset.open).toBe('true');
		expect(Number(selector.dataset.slot)).toBe(ItemSlot.ItemSlotHands);
		expect(selector.dataset.tab).toBe(SelectorModalTabs.Items);
		expect(selector.dataset.item).toBe('Gauntlets of Might');
	});

	it('locks the icon of a frozen slot and describes it as frozen', () => {
		const icons = mount(RING_FROZEN);

		const locks = screen.getAllByTestId('bulk-gear-strip-frozen');
		expect(locks).toHaveLength(1);
		expect(icons[RING_2].parentElement!.contains(locks[0])).toBe(true);
		expect(document.getElementById(icons[RING_2].getAttribute('aria-describedby')!)).toBeTruthy();
		expect(icons[HANDS].hasAttribute('aria-describedby')).toBe(false);
	});

	it('locks the frozen hand', () => {
		const icons = mount({ frozenWeaponSlot: ItemSlot.ItemSlotMainHand });

		const mainHand = icons[ALL_ITEM_SLOTS.indexOf(ItemSlot.ItemSlotMainHand)];
		expect(mainHand.parentElement!.contains(screen.getByTestId('bulk-gear-strip-frozen'))).toBe(true);
	});

	it('shows no lock in Drops mode, whose runs send no frozen slots', () => {
		mount({ ...RING_FROZEN, mode: 'drops' });

		expect(screen.queryByTestId('bulk-gear-strip-frozen')).toBeNull();
	});

	it('keeps the selector closed while the sim is not ready', () => {
		sim.ready = false;
		const icons = mount();

		fireEvent.click(icons[0]);

		expect(screen.getByTestId('selector').dataset.open).toBe('false');
	});
});
