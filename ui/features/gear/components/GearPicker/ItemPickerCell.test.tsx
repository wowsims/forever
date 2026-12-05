import { ItemQuality, ItemSlot, Spec } from '@generated/proto/common';
import type { Player } from '@sim/player/player';
import { createSimStore, patchKeyed, PLAYER_FIELDS, seedKeyed, zeroVersions } from '@sim/state/sim_store';
import { renderWithHost } from '@testing/react';
import { act } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@sim/hooks/useActionId', () => ({ useActionId: () => ({ iconUrl: '', name: '', href: 'https://www.wowhead.com/item=1', ready: true }) }));

const { ItemPickerCell } = await import('./ItemPickerCell');

const equippedItem = (id: number) =>
	({
		id,
		item: { id, name: `Item ${id}`, quality: ItemQuality.ItemQualityEpic, nameDescription: '', mobTypes: [], creatureFamilies: [], areaTypes: [] },
		ilvl: 120,
		randomSuffix: undefined,
		enchant: undefined,
		asActionId: () => ({ itemId: id, spellId: 0 }),
		hasRandomSuffixOptions: () => false,
	}) as any;

describe('ItemPickerCell', () => {
	const setup = () => {
		const store = createSimStore();
		const storeKey = 0;
		const gear = (id: number) => ({ getEquippedItem: () => equippedItem(id), asArray: () => [equippedItem(id)] });
		seedKeyed(store, 'players', storeKey, { gear: gear(1), v: zeroVersions(PLAYER_FIELDS) } as never);
		const player = {
			storeKey,
			sim: { store },
			getGear: () => store.getState().players[storeKey].gear,
			getSpec: () => Spec.SpecUnknown,
		} as unknown as Player<any>;
		const { container } = renderWithHost(<ItemPickerCell slot={ItemSlot.ItemSlotHead} ready={false} />, { player, sim: { store } });
		return {
			container,
			equip: (id: number) => act(() => patchKeyed(store, 'players', storeKey, { gear: gear(id) } as never, ['gear'])),
		};
	};

	const anchors = (container: HTMLElement) => [
		container.querySelector<HTMLElement>('[data-testid="item-picker-icon"]')!,
		container.querySelector<HTMLElement>('[data-testid="item-picker-name-container"]')!,
	];

	it('shows the equipped item’s tooltip on both the icon and the name, and follows the item when it changes', () => {
		const { container, equip } = setup();
		expect(anchors(container).map(element => element.dataset.itemTooltip)).toEqual(['1', '1']);

		equip(2);
		expect(anchors(container).map(element => element.dataset.itemTooltip)).toEqual(['2', '2']);
	});
});
