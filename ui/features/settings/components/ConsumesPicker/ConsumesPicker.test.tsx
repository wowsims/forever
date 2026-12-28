import { APLRotation } from '@generated/proto/apl';
import { RaidBuffs } from '@generated/proto/buffs';
import { ConsumableType, ConsumesSpec, ItemSlot, Spec, Stat, Target } from '@generated/proto/common';
import i18n from '@i18n/config';
import { ActionId } from '@sim/proto/action_id';
import { Stats, UnitStat } from '@sim/proto/stats';
import { renderWithHost } from '@testing/react';
import { fillNames } from '@testing/sim/hooks';
import { makeIndividualSim, serveRealDatabase } from '@testing/sim/individual_sim';
import { makeEquipmentSpec } from '@testing/storybook/fixtures/protos';
import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';

import character from '../../../../../assets/locales/en/character.json';
import english from '../../../../../assets/locales/en/translation.json';
import { ConsumesPicker } from './ConsumesPicker';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const ELIXIR_OF_THE_GRIZZLY = 250351;
const JUJU_POWER = 12451;
const BOGLING_ROOT = 5206;
const ELIXIR_OF_MINOR_FORCE = 247755;
const SCROLL_OF_INTELLECT_IV = 10308;
const CRYSTAL_CHARGE = 11566;
const EZ_THRO_GRENADE = 260803;
const SCROLL_OF_STRENGTH_IV = 10310;
const ELIXIR_OF_THE_MONGOOSE = 13452;
const ELIXIR_OF_GREATER_AGILITY = 9187;
const ELIXIR_OF_FEROCITY = 250350;
const ELIXIR_OF_GREATER_STRENGTH = 9206;
const SCROLL_OF_AGILITY_III = 4425;
const CALL_OF_THE_RAPTOR = 4546;
const GIFT_OF_ARTHAS = 9088;
const ELIXIR_OF_FIRE_POWER = 6373;
const KROL_BLADE = 2244;
const MIRAHS_SONG = 15806;
const DRACONIAN_DEFLECTOR = 12602;
const PERSUADER = 22384;
const DENSE_SHARPENING_STONE = 12404;
const DENSE_WEIGHTSTONE = 12643;
const INSTANT_POISON_VI = 8928;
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
	i18n.addResourceBundle('en', 'character', character, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
	i18n.removeResourceBundle('en', 'character');
});

const renderPicker = async (consumes: ConsumesSpec, config: object = STRENGTH_AND_AGILITY, spec?: Spec) => {
	const { player, host } = await makeIndividualSim({ config, spec });
	player.setConsumes(consumes);
	fillNames(id => String(id.itemId));
	const { container } = renderWithHost(<ConsumesPicker />, host);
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

	// A preset or a saved setup can hold both.
	it('names the elixir and the scroll of one stat that are both on, and picking the elixir leaves it alone', async () => {
		const { player, rowWith } = await renderPicker(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_GREATER_AGILITY], extraIds: [SCROLL_OF_AGILITY_III] }));
		const list = screen.getByRole('combobox', { name: 'Agility' });
		await waitFor(() => expect(list.textContent).toBe(`${ELIXIR_OF_GREATER_AGILITY}, ${SCROLL_OF_AGILITY_III}`));

		await pick(await rowWith(ELIXIR_OF_GREATER_AGILITY), String(ELIXIR_OF_GREATER_AGILITY));
		expect(player.getConsumes()).toMatchObject({ elixirIds: [ELIXIR_OF_GREATER_AGILITY], extraIds: [] });
		expect(screen.getByRole('combobox', { name: 'Agility' }).textContent).toMatch(new RegExp(`^${ELIXIR_OF_GREATER_AGILITY}\\+`));
	});

	it('names the field of a stat with no pick by the stat, which a pick fills and None empties again', async () => {
		const { player } = await renderPicker(ConsumesSpec.create());
		const agility = () => screen.getByRole('combobox', { name: 'Agility' });
		expect(agility().textContent).toBe('Agility');

		await userEvent.click(agility());
		await userEvent.click(screen.getByRole('option', { name: new RegExp(`^${ELIXIR_OF_GREATER_AGILITY}\\b`) }));
		expect(player.getConsumes().elixirIds).toEqual([ELIXIR_OF_GREATER_AGILITY]);
		await waitFor(() => expect(agility().textContent).toMatch(new RegExp(`^${ELIXIR_OF_GREATER_AGILITY}\\+`)));

		await userEvent.click(agility());
		await userEvent.click(screen.getByRole('option', { name: 'None' }));
		expect(player.getConsumes().elixirIds).toEqual([]);
		expect(agility().textContent).toBe('Agility');
	});

	it('reads what the pick of a closed field gives, as its option in the list does', async () => {
		await renderPicker(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_THE_MONGOOSE], explosiveId: CRYSTAL_CHARGE }));
		const field = (name: string) => screen.getByRole('combobox', { name });
		await waitFor(() => expect(field('Critical Strike').textContent).toMatch(new RegExp(`^${ELIXIR_OF_THE_MONGOOSE}.*Agility.*Crit`)));
		const closed = field('Critical Strike').textContent;
		await userEvent.click(field('Critical Strike'));
		expect(screen.getByRole('option', { selected: true }).textContent).toBe(closed);
		await userEvent.keyboard('{Escape}');

		// What overwrites a pick, which the list says after it, is on the icon's badge.
		expect(field('Explosive').textContent).toBe(String(CRYSTAL_CHARGE));
	});

	it("offers a stat's only elixir as an on/off row under its own name, in place of a field of the stat", async () => {
		const { player } = await renderPicker(ConsumesSpec.create(), { ...STRENGTH_AND_AGILITY, epStats: [Stat.StatStamina] });
		const giftOfArthas = await screen.findByRole('switch', { name: String(GIFT_OF_ARTHAS) });
		expect(screen.queryByRole('combobox', { name: 'Shadow Resistance' })).toBeNull();

		await userEvent.click(giftOfArthas);
		expect(player.getConsumes().elixirIds).toEqual([GIFT_OF_ARTHAS]);
		expect(giftOfArthas.getAttribute('aria-checked')).toBe('true');
		await userEvent.click(giftOfArthas);
		expect(player.getConsumes().elixirIds).toEqual([]);
	});

	it("marks a stat's only elixir as kept while the level filter would hide it, and takes its row away once it is off", async () => {
		const { player } = await renderPicker(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_FIRE_POWER] }));
		const name = String(ELIXIR_OF_FIRE_POWER);
		const row = await screen.findByRole('switch', { name });
		screen.getByTestId('icon-swatch-kept');

		await userEvent.click(row);
		expect(player.getConsumes().elixirIds).toEqual([]);
		expect(screen.queryByRole('switch', { name })).toBeNull();
	});

	it('says in the open list what overwrites each option before it is picked, those that would add nothing last', async () => {
		await renderPicker(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_THE_GRIZZLY] }));
		const list = screen.getByRole('combobox', { name: 'Strength' });
		await userEvent.click(list);
		const texts = screen.getAllByRole('option').map(option => option.textContent!);
		const at = (id: number) => texts.findIndex(text => text.startsWith(String(id)));
		// Juju Power's 30 Strength beats the Grizzly's 25, and Elixir of Ferocity's Agility still counts.
		expect(texts[at(JUJU_POWER)]).not.toContain('overwritten');
		for (const id of [ELIXIR_OF_FEROCITY, ELIXIR_OF_GREATER_STRENGTH]) expect(texts[at(id)]).toMatch(/Strength overwritten by Elixir of the Grizzly$/);
		expect(at(ELIXIR_OF_GREATER_STRENGTH)).toBeGreaterThan(at(ELIXIR_OF_FEROCITY));
	});

	it('names no pick the option would replace as overwriting it', async () => {
		await renderPicker(ConsumesSpec.create({ extraIds: [JUJU_POWER], elixirIds: [ELIXIR_OF_THE_MONGOOSE] }));
		await userEvent.click(screen.getByRole('combobox', { name: 'Strength' }));
		const texts = screen.getAllByRole('option').map(option => option.textContent!);
		expect(texts.some(text => text.startsWith(String(SCROLL_OF_STRENGTH_IV)))).toBe(true);
		for (const text of texts) expect(text).not.toContain('Strength overwritten');
		// Elixir of Ferocity's Agility goes beside the Mongoose's all the same.
		expect(texts.find(text => text.startsWith(String(ELIXIR_OF_FEROCITY)))).toMatch(/Agility overwritten by Elixir of the Mongoose$/);
	});

	// A preset or a saved setup can hold two picks of a field or of an exclusive group.
	it('counts neither a second pick of the field nor one the sim leaves out of its group', async () => {
		const { player } = await renderPicker(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_GREATER_STRENGTH], extraIds: [JUJU_POWER] }));
		const notes = async () => {
			await userEvent.click(screen.getByRole('combobox', { name: 'Strength' }));
			const texts = screen.getAllByRole('option').map(option => option.textContent!);
			await userEvent.keyboard('{Escape}');
			return texts.filter(text => text.includes('Strength overwritten'));
		};
		expect(await notes()).toEqual([]);

		// The sim takes the first of the two crit elixirs.
		act(() => player.setConsumes(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_THE_MONGOOSE, ELIXIR_OF_THE_GRIZZLY] })));
		expect(await notes()).toEqual([]);
	});

	it('says on an empty field what already gives its stat, unless one of its options would add to it', async () => {
		const { player } = await renderPicker(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_THE_MONGOOSE] }));
		const agility = () => screen.getByRole('combobox', { name: 'Agility' }).textContent;
		expect(agility()).toBe('Agilitycovered by Elixir of the Mongoose');

		// The level filter leaves Elixir of Cunning, whose Intellect is not what the field is for.
		const filters = player.sim.getFilters();
		const levels = { ...filters.minConsumableLvl, [ConsumableType.ConsumableTypeElixir]: 55, [ConsumableType.ConsumableTypeScroll]: 60 };
		act(() => player.sim.setFilters({ ...filters, minConsumableLvl: levels }));
		expect(agility()).toBe('Agilitycovered by Elixir of the Mongoose');
		act(() => player.sim.setFilters(filters));

		// 18 Agility, less than the 25 of Elixir of Greater Agility.
		act(() => player.setConsumes(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_FEROCITY] })));
		expect(agility()).toBe('Agility');
	});

	it("sets a hand's stone and poison under the hand's heading, which shows while the hand holds a weapon", async () => {
		const { player } = await renderPicker(ConsumesSpec.create(), STRENGTH_AND_AGILITY, Spec.SpecRogue);
		const equip = (hands: Parameters<typeof makeEquipmentSpec>[0]) =>
			act(async () => player.setGear(player.sim.db.lookupEquipmentSpec(makeEquipmentSpec(hands))));
		await equip({ [ItemSlot.ItemSlotMainHand]: { id: KROL_BLADE } });
		screen.getByRole('heading', { name: 'Main Hand' });
		expect(screen.queryByRole('heading', { name: 'Off Hand' })).toBeNull();

		await equip({ [ItemSlot.ItemSlotMainHand]: { id: KROL_BLADE }, [ItemSlot.ItemSlotOffHand]: { id: MIRAHS_SONG } });
		const pickFor = async (hand: string, field: string, id: number) => {
			const section = screen.getByRole('heading', { name: hand }).closest('section')!;
			await userEvent.click(within(section).getByRole('combobox', { name: field }));
			await userEvent.click(screen.getByRole('option', { name: new RegExp(`^${id}\\b`) }));
		};
		await pickFor('Off Hand', 'Stone or oil', DENSE_SHARPENING_STONE);
		await pickFor('Main Hand', 'Weapon imbue', INSTANT_POISON_VI);
		expect(player.getConsumes()).toMatchObject({
			mhImbueId: 0,
			mhWeaponImbueId: INSTANT_POISON_VI,
			ohImbueId: DENSE_SHARPENING_STONE,
			ohWeaponImbueId: 0,
		});
	});

	it('gives a Dense stone back after a shield, as the one that fits the next weapon', async () => {
		const { player } = await renderPicker(ConsumesSpec.create(), STRENGTH_AND_AGILITY, Spec.SpecDpsWarrior);
		const holding = async (id: number) => {
			await act(async () =>
				player.setGear(
					player.sim.db.lookupEquipmentSpec(
						makeEquipmentSpec({ [ItemSlot.ItemSlotMainHand]: { id: KROL_BLADE }, [ItemSlot.ItemSlotOffHand]: { id } }),
					),
				),
			);
			return player.getConsumes().ohImbueId;
		};
		await holding(MIRAHS_SONG);
		act(() => player.setConsumes(ConsumesSpec.create({ ohImbueId: DENSE_SHARPENING_STONE })));

		expect(await holding(DRACONIAN_DEFLECTOR)).toBe(0);
		expect(await holding(MIRAHS_SONG)).toBe(DENSE_SHARPENING_STONE);
		expect(await holding(DRACONIAN_DEFLECTOR)).toBe(0);
		expect(await holding(PERSUADER)).toBe(DENSE_WEIGHTSTONE);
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

	it('says after a stun explosive in the open list which target takes none of its damage', async () => {
		const { player } = await renderPicker(ConsumesSpec.create());
		const option = (itemId: number) => screen.getByRole('option', { name: new RegExp(`^${itemId}\\b`) });
		await userEvent.click(screen.getByRole('combobox', { name: 'Explosive' }));
		expect(option(CRYSTAL_CHARGE).textContent).toBe(
			`${CRYSTAL_CHARGE}Immune: Raid Target (level 63) ignores stuns, which includes this explosive's damage`,
		);
		expect(option(EZ_THRO_GRENADE).textContent).toBe(String(EZ_THRO_GRENADE));

		act(() => player.sim.encounter.setTargets([Target.create({ name: 'Son of Flame', level: 60 })]));
		await waitFor(() => expect(option(CRYSTAL_CHARGE).textContent).toBe(String(CRYSTAL_CHARGE)));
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

	it('keeps the row of a picked consumable when new EP weights move it in the list', async () => {
		const { player } = await renderPicker(ConsumesSpec.create({ extraIds: [CALL_OF_THE_RAPTOR] }));
		const picked = () => screen.queryAllByRole('switch', { checked: true }).map(row => row.textContent);
		await waitFor(() => expect(picked()).toEqual([String(CALL_OF_THE_RAPTOR)]));

		act(() => player.setEpWeights(new Stats().withStat(Stat.StatAgility, 1)));
		expect(picked()).toEqual([String(CALL_OF_THE_RAPTOR)]);
	});

	it('offers a Stamina food beside Power Word: Fortitude, as food stacks with it', async () => {
		const { player } = await renderPicker(ConsumesSpec.create(), { ...STRENGTH_AND_AGILITY, epStats: [Stat.StatStamina] });
		const foods = async () => {
			await userEvent.click(screen.getByRole('combobox', { name: 'Food' }));
			const names = screen.getAllByRole('option').map(option => option.textContent);
			await userEvent.keyboard('{Escape}');
			return names;
		};
		act(() => player.getRaid()!.setBuffs(RaidBuffs.create()));
		const offered = await foods();
		expect(offered.length).toBeGreaterThan(1);

		act(() => player.getRaid()!.setBuffs(RaidBuffs.create({ powerWordFortitude: true })));
		// Another pick redraws the food row.
		act(() => player.setConsumes(ConsumesSpec.create({ explosiveId: CRYSTAL_CHARGE })));
		expect(await foods()).toEqual(offered);
	});

	it('keeps a pick as an elixir of another stat reorders its list', async () => {
		const { player } = await renderPicker(ConsumesSpec.create());
		const strength = () => screen.getByRole('combobox', { name: 'Strength' });
		const names = () => screen.getAllByRole('option').map(option => option.textContent!.match(/^\w+?(?=\+|$)/)?.[0]);
		const settle = () => act(async () => new Promise(resolve => setTimeout(resolve, 50)));
		await userEvent.click(strength());
		const before = names();
		await userEvent.click(screen.getByRole('option', { name: new RegExp(`^${ELIXIR_OF_GREATER_STRENGTH}\\b`) }));
		await waitFor(() => expect(player.getConsumes().elixirIds).toEqual([ELIXIR_OF_GREATER_STRENGTH]));
		// The options stay mounted once the field had focus, which is when the select can write a pick back.
		act(() => strength().focus());
		await settle();

		act(() => player.setConsumes(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_GREATER_STRENGTH, ELIXIR_OF_THE_GRIZZLY] })));
		await settle();
		expect(player.getConsumes().elixirIds).toEqual([ELIXIR_OF_GREATER_STRENGTH, ELIXIR_OF_THE_GRIZZLY]);
		await userEvent.click(strength());
		expect(names()).not.toEqual(before);
		expect(screen.getByRole('option', { selected: true }).textContent).toMatch(new RegExp(`^${ELIXIR_OF_GREATER_STRENGTH}`));
	});

	it('keeps the field of a stat a raid buff covers, and each option says what overwrites it', async () => {
		const { player } = await renderPicker(ConsumesSpec.create(), { ...STRENGTH_AND_AGILITY, epStats: [Stat.StatStamina] });
		const gives = async () => {
			await userEvent.click(screen.getByRole('combobox', { name: 'Stamina' }));
			const texts = screen.getAllByRole('option').map(option => option.textContent);
			await userEvent.keyboard('{Escape}');
			return texts.slice(1);
		};
		act(() => player.getRaid()!.setBuffs(RaidBuffs.create({ powerWordFortitude: true })));
		expect(screen.getByRole('combobox', { name: 'Stamina' }).textContent).toBe('Staminacovered by Power Word: Fortitude');
		const covered = await gives();
		expect(covered.length).toBeGreaterThan(0);
		for (const text of covered) expect(text).toContain('overwritten by Power Word: Fortitude');

		act(() => player.getRaid()!.setBuffs(RaidBuffs.create()));
		for (const text of await gives()) expect(text).not.toContain('overwritten');
	});
});
