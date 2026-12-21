import { APLRotation } from '@generated/proto/apl';
import { RaidBuffs } from '@generated/proto/buffs';
import { ConsumesSpec, Stat, Target } from '@generated/proto/common';
import i18n from '@i18n/config';
import { ActionId } from '@sim/proto/action_id';
import { UnitStat } from '@sim/proto/stats';
import { renderWithHost } from '@testing/react';
import { filled } from '@testing/sim/hooks';
import { makeIndividualSim, serveRealDatabase } from '@testing/sim/individual_sim';
import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { ConsumesPicker } from './ConsumesPicker';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const ELIXIR_OF_THE_GRIZZLY = 250351;
const JUJU_POWER = 12451;
const BOGLING_ROOT = 5206;
const ELIXIR_OF_MINOR_FORCE = 247755;
const SCROLL_OF_INTELLECT_IV = 10308;
const CRYSTAL_CHARGE = 11566;
const SCROLL_OF_STRENGTH_IV = 10310;
const ELIXIR_OF_THE_MONGOOSE = 13452;
const ELIXIR_OF_GREATER_AGILITY = 9187;
const ELIXIR_OF_CUNNING = 250328;
const STRENGTH_AND_AGILITY = {
	autoRotation: () => APLRotation.create(),
	epStats: [Stat.StatStrength, Stat.StatAgility],
	displayStats: [UnitStat.fromStat(Stat.StatStrength), UnitStat.fromStat(Stat.StatAgility)],
	presets: { epWeights: [] },
};

// The test setup loads no locale, so the tooltips would read as their keys without the names.
beforeAll(() => {
	serveRealDatabase();
	i18n.addResourceBundle('en', 'translation', english, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
});

const renderPicker = async (consumes: ConsumesSpec) => {
	const { player, host } = await makeIndividualSim({ config: STRENGTH_AND_AGILITY });
	player.setConsumes(consumes);
	vi.spyOn(ActionId.prototype, 'fill').mockImplementation(function (this: ActionId) {
		return Promise.resolve(filled(this, String(this.itemId), 'icon.jpg'));
	});
	const { container } = renderWithHost(<ConsumesPicker />, host as unknown as Record<string, unknown>);
	const rows = () => [...container.querySelectorAll<HTMLElement>('[data-testid="option-slot"]')];
	// The row whose icon is this item, which only a picked one shows.
	const rowWith = (itemId: number) =>
		waitFor(() => {
			const row = rows().find(element => element.querySelector(`a[href="${ActionId.makeItemUrl(itemId)}"]`));
			expect(row).toBeDefined();
			return row!;
		});
	const shown = (itemId: number) => !!container.querySelector(`a[href="${ActionId.makeItemUrl(itemId)}"]`);
	// The swatch badge's tooltip: what overwrites the pick.
	const note = async (itemId: number) =>
		(await rowWith(itemId)).querySelector('[data-testid="icon-swatch-overwritten"]')?.getAttribute('data-tooltip-content') ?? undefined;
	return { player, container, rowWith, shown, note };
};

// An option's name is the consumable's, then what it gives.
const pick = async (row: HTMLElement, label: string) => {
	await userEvent.click(within(row).getByRole('combobox'));
	await userEvent.click(screen.getByRole('option', { name: new RegExp(`^${label}\\b`) }));
};

describe('ConsumesPicker', () => {
	it('offers the crit elixirs in a row of their own, so Elixir of the Grizzly goes beside Juju Power from the Strength row', async () => {
		const { rowWith, note } = await renderPicker(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_THE_GRIZZLY], extraIds: [JUJU_POWER] }));
		expect(await rowWith(ELIXIR_OF_THE_GRIZZLY)).not.toBe(await rowWith(JUJU_POWER));
		expect(await note(ELIXIR_OF_THE_GRIZZLY)).toBe('Strength overwritten by Juju Power');
		expect(await note(JUJU_POWER)).toBeUndefined();
	});

	it("picks one stat's elixirs and scrolls in one row, so a scroll picked there clears Juju Power", async () => {
		const { player, rowWith, shown } = await renderPicker(ConsumesSpec.create({ extraIds: [JUJU_POWER] }));
		await pick(await rowWith(JUJU_POWER), String(SCROLL_OF_STRENGTH_IV));

		await rowWith(SCROLL_OF_STRENGTH_IV);
		expect(shown(JUJU_POWER)).toBe(false);
		expect(player.getConsumes().extraIds).toEqual([SCROLL_OF_STRENGTH_IV]);
	});

	it('adds a stat from the add list as its own field with its list open, which a pick fills and None takes back to the list', async () => {
		const { player, container } = await renderPicker(ConsumesSpec.create());
		// Each slot's list, by the slot's name.
		const slotLabels = () => [...container.querySelectorAll('[data-testid="option-slot"] [aria-haspopup]')].map(list => list.getAttribute('aria-label'));
		const addList = () => screen.getByRole('combobox', { name: 'Add an elixir or scroll' });
		expect(slotLabels()).not.toContain('Agility');

		await userEvent.click(addList());
		await userEvent.click(screen.getByRole('option', { name: 'Agility' }));
		await waitFor(() => expect(slotLabels()).toContain('Agility'));
		await userEvent.click(await screen.findByRole('option', { name: new RegExp(`^${ELIXIR_OF_GREATER_AGILITY}\\b`) }));
		await waitFor(() => expect(player.getConsumes().elixirIds).toContain(ELIXIR_OF_GREATER_AGILITY));
		await userEvent.click(addList());
		expect(screen.queryByRole('option', { name: 'Agility' })).toBeNull();
		await userEvent.keyboard('{Escape}');

		await userEvent.click(screen.getByRole('combobox', { name: 'Agility' }));
		await userEvent.click(screen.getByRole('option', { name: 'None' }));
		await waitFor(() => expect(slotLabels()).not.toContain('Agility'));
		await userEvent.click(addList());
		expect(screen.getByRole('option', { name: 'Agility' })).toBeDefined();
	});

	it('leaves out the Agility elixirs and scrolls beside Elixir of the Mongoose, whose Agility covers them', async () => {
		await renderPicker(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_THE_MONGOOSE] }));
		await userEvent.click(screen.getByRole('combobox', { name: 'Add an elixir or scroll' }));
		await userEvent.click(screen.getByRole('option', { name: 'Agility' }));
		await screen.findByRole('option', { name: 'None' });
		// Only Elixir of Cunning, which gives Intellect too, adds anything.
		expect(screen.getAllByRole('option').map(option => option.textContent)).toEqual(['None', `${ELIXIR_OF_CUNNING}+25 Agility, +25 Intellect`]);
	});

	it('lists the miscellaneous consumables that are off in one list, and a pick shows as a row of its own', async () => {
		await renderPicker(ConsumesSpec.create());
		expect(screen.queryAllByRole('switch', { checked: true })).toHaveLength(0);

		await userEvent.click(screen.getByRole('combobox', { name: 'Add a consumable' }));
		const [first] = await screen.findAllByRole('option');
		const offered = first.textContent!;
		await userEvent.click(first);

		// The option reads the consumable's name and then what it gives; the row names the consumable alone.
		const [on] = screen.getAllByRole('switch', { checked: true });
		const name = on.textContent!;
		expect(offered.startsWith(name)).toBe(true);
		await userEvent.click(screen.getByRole('combobox', { name: 'Add a consumable' }));
		expect(screen.queryAllByRole('option').map(option => option.textContent)).not.toContain(offered);
	});

	it('shows a picked Bogling Root in place of Elixir of Minor Force', async () => {
		const { rowWith, shown } = await renderPicker(ConsumesSpec.create({ extraIds: [BOGLING_ROOT] }));
		await rowWith(BOGLING_ROOT);
		expect(shown(ELIXIR_OF_MINOR_FORCE)).toBe(false);
	});

	it('keeps the picked scroll once a raid buff of its stat that grants as much is turned on, and says what overwrites it', async () => {
		const { player, note } = await renderPicker(ConsumesSpec.create({ extraIds: [SCROLL_OF_INTELLECT_IV] }));
		act(() => player.getRaid()!.setBuffs(RaidBuffs.create()));
		expect(await note(SCROLL_OF_INTELLECT_IV)).toBeUndefined();

		act(() => player.getRaid()!.setBuffs(RaidBuffs.create({ arcaneIntellect: true })));
		await waitFor(async () => expect(await note(SCROLL_OF_INTELLECT_IV)).toBe('Intellect overwritten by Arcane Intellect'));
	});

	it('notes a stun explosive while the encounter holds a stun-immune target', async () => {
		const { player, note } = await renderPicker(ConsumesSpec.create({ explosiveId: CRYSTAL_CHARGE }));
		const immune = "Immune: Raid Target (level 63) ignores stuns, which includes this explosive's damage";
		expect(await note(CRYSTAL_CHARGE)).toBe(immune);

		const encounter = player.sim.encounter;
		act(() => encounter.setTargets([Target.create({ name: 'Son of Flame', level: 60 })]));
		await waitFor(async () => expect(await note(CRYSTAL_CHARGE)).toBeUndefined());
	});

	it('offers the outclassed foods from the switch under the food rows, which saves to the filters', async () => {
		const { player } = await renderPicker(ConsumesSpec.create());
		const foods = async () => {
			await userEvent.click(screen.getByRole('combobox', { name: 'Food' }));
			const count = screen.getAllByRole('option').length;
			await userEvent.keyboard('{Escape}');
			return count;
		};
		const hiding = await foods();

		await userEvent.click(screen.getByRole('switch', { name: 'Show all food' }));
		expect(player.sim.getFilters().showAllFood).toBe(true);
		expect(await foods()).toBeGreaterThan(hiding);
	});
});
