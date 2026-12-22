import { OpenSelectorModalContext } from '@features/gear/hooks/useSelectorModal';
import { APLRotation } from '@generated/proto/apl';
import { Class, ConsumableType, ConsumesSpec, ItemSlot, Spec, Stat } from '@generated/proto/common';
import { Consumable } from '@generated/proto/db';
import i18n from '@i18n/config';
import type { Player } from '@sim/player/player';
import { DENSE_SHARPENING_STONE_ID, DENSE_WEIGHTSTONE_ID } from '@sim/proto/sim_tables_auto_gen';
import { renderWithHost } from '@testing/react';
import { fillNames } from '@testing/sim/hooks';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { MACE, swapSet, SWORD, weaponsDatabase } from '@testing/sim/weapons';
import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { OtherSettings } from './OtherSettings';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const INSTANT_POISON_ID = 8928;
const IMBUE_LEVEL = 60;
const SWORDS = 1 << 7;
const MACES = 1 << 4;

const NAMES = new Map([
	[DENSE_SHARPENING_STONE_ID, 'Dense Sharpening Stone'],
	[DENSE_WEIGHTSTONE_ID, 'Dense Weightstone'],
	[INSTANT_POISON_ID, 'Instant Poison'],
]);

const imbue = (id: number, weaponSubclassMask: number, rest: Partial<Consumable> = {}) =>
	Consumable.create({ id, name: NAMES.get(id), type: ConsumableType.ConsumableTypeImbue, lvl: IMBUE_LEVEL, weaponSubclassMask, ...rest });

const SPEC = { autoRotation: () => APLRotation.create(), epStats: [Stat.StatAttackPower], presets: { epWeights: [] } };
const HANDS = [ItemSlot.ItemSlotMainHand, ItemSlot.ItemSlotOffHand];

const MAIN_HAND_STONE = 'Main hand: Stones & Oils';
const OFF_HAND_STONE = 'Off hand: Stones & Oils';
const MAIN_HAND_POISON = 'Main hand: Weapon Imbues';
const OFF_HAND_POISON = 'Off hand: Weapon Imbues';

const equipSwap = (player: Player<any>, weapons: Parameters<typeof swapSet>[0]) =>
	player.itemSwapSettings.setGear(player.sim.db.lookupItemSwap(swapSet(weapons)));

const renderSettings = async (weapons: Parameters<typeof swapSet>[0], consumes: Partial<ConsumesSpec> = {}, spec: Spec = Spec.SpecDpsWarrior) => {
	const { player, host } = await makeIndividualSim({ spec, config: SPEC });
	equipSwap(player, weapons);
	player.itemSwapSettings.setEnableItemSwap(true);
	player.setConsumes(ConsumesSpec.create(consumes));
	fillNames(id => NAMES.get(id.itemId) ?? String(id.itemId));
	renderWithHost(
		<OpenSelectorModalContext value={vi.fn()}>
			<OtherSettings inputs={[]} itemSlots={HANDS} />
		</OpenSelectorModalContext>,
		host as unknown as Record<string, unknown>,
	);
	// The gear icons' names settle in a promise.
	await act(async () => {});
	return player;
};

const fields = () => screen.queryAllByRole('combobox').map(field => field.getAttribute('aria-label'));

const pick = async (field: string, option: string) => {
	await userEvent.click(screen.getByRole('combobox', { name: field }));
	const offered = screen.getAllByRole('option').map(element => element.textContent);
	await userEvent.click(screen.getByRole('option', { name: option }));
	return offered;
};

// The test setup loads no locale, so the fields would read as their keys without the names.
beforeAll(() => {
	const db = weaponsDatabase();
	db.consumables = [
		imbue(DENSE_SHARPENING_STONE_ID, SWORDS),
		imbue(DENSE_WEIGHTSTONE_ID, MACES),
		imbue(INSTANT_POISON_ID, SWORDS | MACES, { type: ConsumableType.ConsumableTypeWeaponImbue, classAllowlist: [Class.ClassRogue] }),
	];
	serveDatabase(db);
	i18n.addResourceBundle('en', 'translation', english, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
});

describe('OtherSettings swap imbues', () => {
	it("stores each hand's pick for that hand, and None clears it", async () => {
		const player = await renderSettings({ mainHand: SWORD, offHand: MACE });

		expect(await pick(MAIN_HAND_STONE, 'Dense Sharpening Stone')).toEqual(['None', 'Dense Sharpening Stone']);
		expect(await pick(OFF_HAND_STONE, 'Dense Weightstone')).toEqual(['None', 'Dense Weightstone']);
		expect(player.getConsumes()).toMatchObject({ mhImbueId: 0, swapMhImbueId: DENSE_SHARPENING_STONE_ID, swapOhImbueId: DENSE_WEIGHTSTONE_ID });

		await pick(MAIN_HAND_STONE, 'None');
		expect(player.getConsumes()).toMatchObject({ swapMhImbueId: 0, swapOhImbueId: DENSE_WEIGHTSTONE_ID });
	});

	it("names a rogue's poison fields apart from the stones", async () => {
		const player = await renderSettings({ mainHand: SWORD, offHand: SWORD }, {}, Spec.SpecRogue);
		expect(fields()).toEqual([MAIN_HAND_STONE, OFF_HAND_STONE, MAIN_HAND_POISON, OFF_HAND_POISON]);

		await pick(OFF_HAND_POISON, 'Instant Poison');
		expect(player.getConsumes()).toMatchObject({ swapOhImbueId: 0, swapMhWeaponImbueId: 0, swapOhWeaponImbueId: INSTANT_POISON_ID });
	});

	it('shows no field for a hand with no swap weapon, and gives the pick back with the weapon', async () => {
		// A poison, as the player itself clears a dense stone once its weapon goes.
		const player = await renderSettings({ mainHand: SWORD }, { swapMhWeaponImbueId: INSTANT_POISON_ID }, Spec.SpecRogue);
		expect(fields()).toEqual([MAIN_HAND_STONE, MAIN_HAND_POISON]);

		await act(async () => equipSwap(player, {}));
		expect(fields()).toEqual([]);
		expect(player.getConsumes().swapMhWeaponImbueId).toBe(0);

		await act(async () => equipSwap(player, { mainHand: SWORD }));
		expect(fields()).toEqual([MAIN_HAND_STONE, MAIN_HAND_POISON]);
		expect(player.getConsumes().swapMhWeaponImbueId).toBe(INSTANT_POISON_ID);
	});

	it('follows the minimum level filter, which can leave a field nothing to offer', async () => {
		const player = await renderSettings({ mainHand: SWORD });
		const setMinLevel = (level: number) =>
			act(async () => player.sim.setFilters({ ...player.sim.getFilters(), minConsumableLvl: { [ConsumableType.ConsumableTypeImbue]: level } }));

		await setMinLevel(IMBUE_LEVEL + 1);
		expect(fields()).toEqual([]);
		await setMinLevel(IMBUE_LEVEL);
		expect(fields()).toEqual([MAIN_HAND_STONE]);
	});

	it('takes the picks out while item swapping is off and gives them back once it is on', async () => {
		const player = await renderSettings({ mainHand: SWORD }, { swapMhImbueId: DENSE_SHARPENING_STONE_ID });

		await userEvent.click(screen.getByRole('checkbox', { name: 'Enable Item Swapping' }));
		expect(fields()).toEqual([]);
		expect(player.getConsumes().swapMhImbueId).toBe(0);

		await userEvent.click(screen.getByRole('checkbox', { name: 'Enable Item Swapping' }));
		expect(fields()).toEqual([MAIN_HAND_STONE]);
		expect(player.getConsumes().swapMhImbueId).toBe(DENSE_SHARPENING_STONE_ID);
	});
});
