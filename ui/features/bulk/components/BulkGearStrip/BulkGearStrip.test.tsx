import type { SelectorModalProps } from '@features/gear/components/SelectorModal';
import { ALL_ITEM_SLOTS } from '@features/gear/model/gear_data';
import { SelectorModalTabs } from '@features/gear/types';
import { ItemSlot } from '@generated/proto/common';
import { Gear } from '@sim/proto/gear';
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

const mount = () => {
	const gear = new Gear({ [ItemSlot.ItemSlotHands]: WORN });
	const player = makeBulkPlayer({ getEquippedItem: (slot: ItemSlot) => gear.getEquippedItem(slot) });
	seedKeyed(player.sim.store, 'players', player.storeKey, { gear, v: zeroVersions(PLAYER_FIELDS) } as never);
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

	it('keeps the selector closed while the sim is not ready', () => {
		sim.ready = false;
		const icons = mount();

		fireEvent.click(icons[0]);

		expect(screen.getByTestId('selector').dataset.open).toBe('false');
	});
});
