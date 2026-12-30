import {
	BattleShout,
	BUFFS_CONFIG,
	DEBUFFS_CONFIG,
	FaerieFire,
	GraceOfAirTotem,
	GreaterBlessingOfWisdom,
	JudgementOfTheCrusader,
	ManaTideTotem,
	PARTY_BUFFS_CONFIG,
	RetributionAura,
	SunderArmor,
	Thorns,
	Vindication,
} from '@features/settings/model/buffs_debuffs';
import { RetributionAuraSpellPower, ThornsSpellPower } from '@features/settings/model/other_inputs';
import { applyOwnerClassLabels, isMultiIconOption, relevantStatOptions } from '@features/settings/model/stat_options';
import { SpellTooltipHost } from '@features/tooltips';
import { APLRotation } from '@generated/proto/apl';
import { Debuffs, PartyBuffs, RaidBuffs } from '@generated/proto/buffs';
import { Spec, Stat } from '@generated/proto/common';
import { UnitStat } from '@sim/proto/stats';
import { renderWithHost } from '@testing/react';
import { fillNames } from '@testing/sim/hooks';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { hoverUntil } from '@testing/tooltip';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';

import { StatOptionRows } from './StatOptionRows';
import { ToggleRow } from './ToggleRow';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const pointer = vi.hoisted(() => ({ hover: true }));
vi.mock('../../../../shared/pointer', async original => ({ ...(await original<object>()), hasHover: () => pointer.hover }));
afterEach(() => {
	pointer.hover = true;
});

const SPEC = {
	autoRotation: () => APLRotation.create(),
	epStats: [Stat.StatAttackPower],
	displayStats: [UnitStat.fromStat(Stat.StatAttackPower)],
	presets: { epWeights: [] },
};

// A Mana Tide Totem row that is on, with the site's spell tooltip.
const renderManaTideTotem = async (config = ManaTideTotem) => {
	const { player, host } = await makeIndividualSim({ config: SPEC });
	player.getParty()!.setBuffs(PartyBuffs.create({ manaTideTotems: 1 }));
	fillNames();
	const spells = { [ManaTideTotem.actionId!.spellId]: { n: 'Mana Tide Totem', d: ['Restores mana.'] } };
	vi.stubGlobal('fetch', async (url: string) => ({
		ok: true,
		json: async () => (url.endsWith('/tooltips.json') ? { spells, items: {}, sets: {} } : {}),
	}));
	renderWithHost(
		<>
			<ToggleRow player={player} config={config} />
			<SpellTooltipHost />
		</>,
		host,
	);
	return { icon: await screen.findByLabelText(/^Spell /), totems: () => player.getParty()!.getBuffs().manaTideTotems };
};
// The tooltip mounts first and is marked as shown 10 ms later. One left in between can stay mounted, though never shown.
const spellTooltipShown = () => !!screen.queryByTestId('spell-tooltip')?.closest('.react-tooltip__show');
const pause = (ms: number) => act(async () => new Promise(resolve => setTimeout(resolve, ms)));

const optionOf = (config: object) => [...BUFFS_CONFIG, ...DEBUFFS_CONFIG].filter(option => option.config === config);
const optionNames = async () => (await screen.findAllByRole('option')).map(option => option.textContent);

beforeAll(() => serveDatabase());

describe('StatOptionRows', () => {
	// In grids of their own the two would stand further apart than their rows.
	it('lays the single buffs and the groups out in one grid', async () => {
		const { host } = await makeIndividualSim({ config: SPEC });
		const options = [
			{ stats: [], config: ManaTideTotem },
			...DEBUFFS_CONFIG.filter(option => isMultiIconOption(option) && option.config.inputs.includes(SunderArmor)),
		];
		renderWithHost(<StatOptionRows options={options} />, host);

		const grid = (await screen.findByRole('switch')).closest('.grid');
		expect(grid).not.toBeNull();
		expect(screen.getByRole('combobox').closest('.grid')).toBe(grid);
	});

	// Shadow Protection and Shadow Resistance Aura add up (EV-0350), so each is a buff of its own.
	it('lists the two shadow resistance buffs beside the other resistances, where both can be on', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const options = BUFFS_CONFIG.filter(option => option.stats.some(stat => [Stat.StatShadowResistance, Stat.StatFireResistance].includes(stat)));
		renderWithHost(<StatOptionRows options={[...options, { stats: [], config: ManaTideTotem }]} />, host);

		const protection = await screen.findByRole('switch', { name: 'Shadow Protection' });
		const aura = screen.getByRole('switch', { name: 'Shadow Resistance Aura' });
		const names = [...protection.closest('.grid')!.querySelectorAll('[role=switch], [role=combobox]')].map(
			control => control.getAttribute('aria-label') ?? control.textContent,
		);
		expect(names[0]).toBe('Mana Tide Totem');
		const first = names.indexOf('Shadow Protection');
		expect(names.slice(first, first + 3)).toEqual(['Shadow Protection', 'Shadow Resistance Aura', 'settings_tab.raid_buffs.fire_resistance']);

		await userEvent.click(protection);
		await userEvent.click(aura);
		const { shadowProtection, shadowResistanceAura } = player.getRaid()!.getBuffs();
		expect([shadowProtection, shadowResistanceAura]).toEqual([true, true]);
	});

	// The minor armor debuffs share one category in the sim, so only the strongest applies.
	it('offers a group whose debuffs do not stack as one list, and a pick turns the others off', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create({ faerieFire: true, curseOfRecklessness: true }));
		fillNames();
		const minorArmor = DEBUFFS_CONFIG.filter(
			option => isMultiIconOption(option) && option.config.inputs.some(input => input.label?.startsWith('Puncture Armor')),
		);
		renderWithHost(<StatOptionRows options={minorArmor} />, host);

		expect(screen.queryByRole('switch')).toBeNull();
		await userEvent.click(await screen.findByRole('combobox'));
		await userEvent.click(await screen.findByRole('option', { name: 'Puncture Armor (Rivenspike)' }));

		const debuffs = player.getRaid()!.getDebuffs();
		expect([debuffs.faerieFire, debuffs.curseOfRecklessness, debuffs.punctureArmor]).toEqual([false, false, 2]);
	});

	// Several spec defaults have both on, where the sim takes Expose Armor (EV-0256).
	it('names every debuff of a group that is on, and picking the first leaves it alone', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create({ sunderArmor: true, exposeArmor: true }));
		fillNames();
		const majorArmor = DEBUFFS_CONFIG.filter(option => isMultiIconOption(option) && option.config.inputs.includes(SunderArmor));
		renderWithHost(<StatOptionRows options={majorArmor} />, host);

		const list = await screen.findByRole('combobox');
		await waitFor(() => expect(list.textContent).toMatch(/^(.+), (.+)$/));
		const [first] = list.textContent!.split(', ');
		await userEvent.click(list);
		await userEvent.click(await screen.findByRole('option', { name: first }));
		const { sunderArmor, exposeArmor } = player.getRaid()!.getDebuffs();
		expect([sunderArmor, exposeArmor]).toEqual([true, false]);
		expect(screen.getByRole('combobox').textContent).toBe(first);
	});

	it("says under a group's options that only the strongest applies, where the group carries the note", async () => {
		const { host } = await makeIndividualSim({ config: SPEC });
		fillNames();
		const groups = [...BUFFS_CONFIG, ...DEBUFFS_CONFIG].filter(
			option => isMultiIconOption(option) && (option.config.inputs.includes(BattleShout) || option.config.inputs.includes(SunderArmor)),
		);
		renderWithHost(<StatOptionRows options={groups} />, host);
		const note = 'settings_tab.raid_buffs.stronger_applies';
		expect(screen.queryByText(note)).toBeNull();

		await userEvent.click(await screen.findByRole('combobox', { name: 'settings_tab.raid_buffs.attack_power_shout' }));
		expect(await screen.findByText(note)).toBeDefined();
		expect(await optionNames()).not.toContain(note);
		await userEvent.keyboard('{Escape}');
		await waitFor(() => expect(screen.queryByRole('option')).toBeNull());

		await userEvent.click(screen.getByRole('combobox', { name: 'settings_tab.debuffs.major_armor_reduction' }));
		await screen.findAllByRole('option');
		expect(within(screen.getByRole('listbox').parentElement!).queryByText(note)).toBeNull();
	});

	it('follows a loaded build that swaps one of several debuffs that are on', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const raid = player.getRaid()!;
		raid.setDebuffs(Debuffs.create({ faerieFire: true, curseOfRecklessness: true }));
		fillNames();
		const minorArmor = DEBUFFS_CONFIG.filter(option => isMultiIconOption(option) && option.config.inputs.includes(FaerieFire));
		renderWithHost(<StatOptionRows options={minorArmor} />, host);
		await waitFor(() => expect(screen.getByRole('combobox').textContent).toBe('Faerie Fire, Curse of Recklessness'));

		act(() => raid.setDebuffs(Debuffs.create({ faerieFire: true, punctureArmor: 2 })));
		expect(screen.getByRole('combobox').textContent).toBe('Faerie Fire, Puncture Armor (Rivenspike)');
	});

	it('shows a group the stat filters hide once a loaded build picks one of its debuffs', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create());
		fillNames();
		const majorArmor = DEBUFFS_CONFIG.filter(option => isMultiIconOption(option) && option.config.inputs.includes(SunderArmor));
		const hidden = relevantStatOptions(majorArmor, { includeBuffDebuffInputs: [], excludeBuffDebuffInputs: [] }, new Set());
		renderWithHost(<StatOptionRows options={hidden} />, host);
		expect(screen.queryByRole('combobox')).toBeNull();

		act(() => player.getRaid()!.setDebuffs(Debuffs.create({ sunderArmor: true })));
		await waitFor(() => expect(screen.getByRole('combobox').textContent).toBe('Sunder Armor'));
	});

	it('gives a group its pick back when its inputs show again', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const raid = player.getRaid()!;
		raid.setBuffs(RaidBuffs.create());
		raid.setDebuffs(Debuffs.create({ sunderArmor: true }));
		// Arcane Intellect stands in for a condition that hides the group's only input.
		const input = { ...SunderArmor, storeField: ['raid:debuffs', 'raid:buffs'] as const, showWhen: () => !raid.getBuffs().arcaneIntellect };
		renderWithHost(<StatOptionRows options={[{ stats: [], config: { label: 'Armor', inputs: [input] } }]} />, host);

		act(() => raid.setBuffs(RaidBuffs.create({ arcaneIntellect: true })));
		expect(raid.getDebuffs().sunderArmor).toBe(false);
		act(() => raid.setBuffs(RaidBuffs.create()));
		expect(raid.getDebuffs().sunderArmor).toBe(true);
	});

	// Battle Shout's ranks add the Manual of Battle Shout VII (item 21298) and then Enhanced Battle Shout (spell 23563).
	it("offers each talent rank of a grouped buff as an option, which sets the rank and turns the group's other buff off", async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setBuffs(RaidBuffs.create({ furiousHowl: true }));
		fillNames();
		const shouts = BUFFS_CONFIG.filter(option => isMultiIconOption(option) && option.config.inputs.includes(BattleShout));
		renderWithHost(<StatOptionRows options={shouts} />, host);

		await userEvent.click(await screen.findByRole('combobox'));
		await userEvent.click(await screen.findByRole('option', { name: /Item 21298.*Spell 23563/ }));
		expect([player.getRaid()!.getBuffs().battleShout, player.getRaid()!.getBuffs().furiousHowl]).toEqual([3, false]);

		await userEvent.click(screen.getByRole('combobox'));
		await userEvent.click(await screen.findByRole('option', { name: 'Battle Shout' }));
		expect(player.getRaid()!.getBuffs().battleShout).toBe(1);
	});

	// Greater Blessing of Wisdom's second level is its Rank 2 spell, whose icon is the buff's own, so the list names it.
	it('names a spell rank in the list and on the closed list', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		fillNames();
		const wisdom = BUFFS_CONFIG.filter(option => isMultiIconOption(option) && option.config.inputs.includes(GreaterBlessingOfWisdom));
		renderWithHost(<StatOptionRows options={wisdom} />, host);

		await userEvent.click(await screen.findByRole('combobox'));
		await userEvent.click(await screen.findByRole('option', { name: 'Greater Blessing of Wisdom Rank 2' }));

		expect(player.getBuffs().greaterBlessingOfWisdom).toBe(2);
		expect(screen.getByRole('combobox').textContent).toBe('Greater Blessing of WisdomRank 2');
	});

	// Mana Tide Totems counts the totems, up to 4, and has no improving talents.
	it('shows a capped count as one, which counts up to its cap', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		fillNames();
		renderWithHost(<ToggleRow player={player} config={ManaTideTotem} />, host);

		expect(screen.queryByRole('combobox')).toBeNull();
		await userEvent.click(await screen.findByRole('switch'));
		const more = screen.getByRole('button', { name: 'settings_tab.rows.more' });
		for (let count = 1; count < 4; count++) await userEvent.click(more);
		expect(player.getParty()!.getBuffs().manaTideTotems).toBe(4);
		expect((more as HTMLButtonElement).disabled).toBe(true);

		await userEvent.click(screen.getByRole('button', { name: 'settings_tab.rows.less' }));
		expect(player.getParty()!.getBuffs().manaTideTotems).toBe(3);
		await userEvent.click(screen.getByText('3'));
		expect(player.getParty()!.getBuffs().manaTideTotems).toBe(3);
	});

	// Grace of Air Totem's levels are its Rank 2 and Rank 3 spells.
	it('offers a buff with spell ranks as a list of them beside None', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const raid = player.getRaid()!;
		raid.setBuffs(RaidBuffs.create());
		fillNames();
		renderWithHost(<StatOptionRows options={optionOf(GraceOfAirTotem)} />, host);

		const list = await screen.findByRole('combobox', { name: 'Grace of Air Totem' });
		expect(await screen.findByLabelText('Spell 10627')).toBeDefined();
		await userEvent.click(list);
		expect((await optionNames()).slice(1)).toEqual(['Grace of Air TotemRank 2', 'Grace of Air TotemRank 3']);
		await userEvent.click(screen.getByRole('option', { name: 'Grace of Air Totem Rank 3' }));
		expect(raid.getBuffs().graceOfAirTotem).toBe(2);
		expect(list.textContent).toBe('Grace of Air TotemRank 3');

		act(() => raid.setBuffs(RaidBuffs.create({ graceOfAirTotem: 1 })));
		expect(list.textContent).toBe('Grace of Air TotemRank 2');
		await userEvent.click(list);
		await userEvent.click(await screen.findByRole('option', { name: 'settings_tab.rows.none' }));
		expect(raid.getBuffs().graceOfAirTotem).toBe(0);
	});

	it("names a rank after the label of the class's own buff", async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC, spec: Spec.SpecEnhancementShaman });
		player.getRaid()!.setBuffs(RaidBuffs.create({ graceOfAirTotem: 1 }));
		fillNames();
		renderWithHost(<StatOptionRows options={applyOwnerClassLabels(optionOf(GraceOfAirTotem), player)} />, host);

		const list = await screen.findByRole('combobox', { name: 'settings_tab.external_label' });
		await waitFor(() => expect(list.textContent).toBe('settings_tab.external_labelRank 2'));
	});

	// Judgement of the Crusader's second level adds the Libram of Fervor (item 23203).
	it('offers a debuff that an item improves as a list, with the item named after the debuff', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const raid = player.getRaid()!;
		raid.setDebuffs(Debuffs.create());
		fillNames();
		renderWithHost(<StatOptionRows options={optionOf(JudgementOfTheCrusader)} />, host);

		const list = await screen.findByRole('combobox', { name: 'Judgement of the Crusader' });
		await userEvent.click(list);
		await waitFor(async () => expect((await optionNames()).slice(1)).toEqual(['Judgement of the Crusader', 'Judgement of the Crusader+Item 23203']));
		await userEvent.click(screen.getByRole('option', { name: /Item 23203/ }));
		expect(raid.getDebuffs().judgementOfTheCrusader).toBe(2);
		await waitFor(() => expect(within(list).getAllByTestId('unit-picker-item-icon')).toHaveLength(1));

		await userEvent.click(list);
		await userEvent.click(await screen.findByRole('option', { name: 'Judgement of the Crusader' }));
		expect(raid.getDebuffs().judgementOfTheCrusader).toBe(1);
		expect(within(list).queryAllByTestId('unit-picker-item-icon')).toHaveLength(0);
	});

	it('gives a buff with levels its level back when it shows again', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const raid = player.getRaid()!;
		raid.setDebuffs(Debuffs.create());
		raid.setBuffs(RaidBuffs.create({ graceOfAirTotem: 2 }));
		// Hunter's Mark stands in for a condition that hides the input.
		const input = { ...GraceOfAirTotem, storeField: ['raid:buffs', 'raid:debuffs'] as const, showWhen: () => !raid.getDebuffs().huntersMark };
		renderWithHost(<StatOptionRows options={[{ stats: [], config: input }]} />, host);

		act(() => raid.setDebuffs(Debuffs.create({ huntersMark: true })));
		expect(raid.getBuffs().graceOfAirTotem).toBe(0);
		expect(screen.queryByRole('combobox')).toBeNull();
		act(() => raid.setDebuffs(Debuffs.create()));
		expect(raid.getBuffs().graceOfAirTotem).toBe(2);
		expect(screen.getByRole('combobox').textContent).toBe('Grace of Air TotemRank 3');
	});

	it('hides or disables a buff with levels that is off as its condition says', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const raid = player.getRaid()!;
		raid.setBuffs(RaidBuffs.create());
		raid.setDebuffs(Debuffs.create());
		// Hunter's Mark stands in for the condition.
		const allowed = () => !raid.getDebuffs().huntersMark;
		const input = { ...GraceOfAirTotem, storeField: ['raid:buffs', 'raid:debuffs'] as const };
		const options = [
			{ stats: [], config: { ...input, label: 'Hidden', showWhen: allowed } },
			{ stats: [], config: { ...input, label: 'Disabled', enableWhen: allowed } },
		];
		renderWithHost(<StatOptionRows options={options} />, host);
		await screen.findByRole('combobox', { name: 'Hidden' });

		act(() => raid.setDebuffs(Debuffs.create({ huntersMark: true })));
		expect(screen.queryByRole('combobox', { name: 'Hidden' })).toBeNull();
		expect((screen.getByRole('combobox', { name: 'Disabled' }) as HTMLButtonElement).disabled).toBe(true);
	});

	it('shows no icon for a group left with one on/off debuff while none is picked', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create());
		fillNames();
		const group = DEBUFFS_CONFIG.filter(option => isMultiIconOption(option) && option.config.inputs.includes(Vindication));
		const others = group.flatMap(option => (isMultiIconOption(option) ? option.config.inputs.filter(input => input !== Vindication) : []));
		const left = relevantStatOptions(
			group,
			{ includeBuffDebuffInputs: [], excludeBuffDebuffInputs: others },
			new Set(group.flatMap(option => option.stats)),
		);
		renderWithHost(<StatOptionRows options={left} />, host);

		await screen.findByRole('combobox', { name: 'settings_tab.debuffs.attack_power_reduction' });
		await act(async () => new Promise(resolve => setTimeout(resolve, 50)));
		expect(screen.queryByLabelText(/^Spell /)).toBeNull();
	});

	it("leaves a row on when its icon's badge is pressed, which says why the buff is kept", async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getParty()!.setBuffs(PartyBuffs.create({ manaTideTotems: 1 }));
		fillNames();
		renderWithHost(<ToggleRow player={player} config={{ ...ManaTideTotem, keptBy: () => true }} />, host);

		await userEvent.click(await screen.findByTestId('icon-swatch-kept'));
		expect(player.getParty()!.getBuffs().manaTideTotems).toBe(1);
	});

	it("shows the spell's tooltip over the icon alone and only the badge's note over its badge, and a press on the icon toggles the row", async () => {
		const { icon, totems } = await renderManaTideTotem({
			...ManaTideTotem,
			keptBy: () => true,
			overwritten: () => ({ tooltip: 'Mana overwritten.', partly: false }),
		});

		for (const [badge, note] of [
			['icon-swatch-overwritten', 'Mana overwritten.'],
			['icon-swatch-kept', 'stat_filters.kept_tooltip'],
		]) {
			await hoverUntil(icon, () => expect(spellTooltipShown()).toBe(true));
			fireEvent.mouseLeave(icon);
			await hoverUntil(screen.getByTestId(badge), () => {
				screen.getByText(note);
				expect(spellTooltipShown()).toBe(false);
			});
		}

		// A hover right after the last one goes unheard (`hoverUntil`).
		await pause(100);
		await userEvent.hover(screen.getByRole('switch'));
		await pause(100);
		expect(spellTooltipShown()).toBe(false);

		await userEvent.click(icon);
		expect(totems()).toBe(0);
	});

	it("toggles a row on a tap on its icon where there is no hover, and opens the spell's tooltip on a held press in its place", async () => {
		pointer.hover = false;
		const { icon, totems } = await renderManaTideTotem();
		const press = async (ms: number) => {
			fireEvent.pointerDown(icon, { pointerType: 'touch' });
			await pause(ms);
			fireEvent.pointerUp(icon, { pointerType: 'touch' });
			fireEvent.click(icon);
			await pause(100);
		};
		await press(0);
		expect([totems(), screen.queryByTestId('spell-tooltip')]).toEqual([0, null]);

		await press(500);
		expect(totems()).toBe(0);
		screen.getByTestId('spell-tooltip');
	});

	it("shows a tank the caster's spell power beside Thorns and Retribution Aura while each is on", async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC, spec: Spec.SpecProtectionWarrior });
		fillNames();
		const damageShields = [...BUFFS_CONFIG, ...PARTY_BUFFS_CONFIG].filter(option => option.config === Thorns || option.config === RetributionAura);
		renderWithHost(<StatOptionRows options={damageShields} />, host);
		const thorns = await screen.findByRole('switch', { name: 'Thorns' });
		expect(screen.queryByRole('textbox')).toBeNull();

		await userEvent.click(thorns);
		expect(screen.queryByLabelText(RetributionAuraSpellPower.label)).toBeNull();
		await userEvent.type(screen.getByLabelText(ThornsSpellPower.label), '100');
		await userEvent.click(screen.getByRole('switch', { name: 'Retribution Aura' }));
		await userEvent.type(screen.getByLabelText(RetributionAuraSpellPower.label), '200');
		await userEvent.tab();

		expect([player.getBuffs().thornsSpellPower, player.getParty()!.getBuffs().retributionAuraSpellPower]).toEqual([100, 200]);
	});

	it('keeps a pick made in the list as the stat filter hides the rest of its group', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const raid = player.getRaid()!;
		raid.setDebuffs(Debuffs.create());
		const group = DEBUFFS_CONFIG.filter(option => isMultiIconOption(option) && option.config.inputs.includes(Vindication));
		const lists = { includeBuffDebuffInputs: [], excludeBuffDebuffInputs: [] };
		const { rerender } = renderWithHost(<StatOptionRows options={group} />, host);

		await userEvent.click(screen.getByRole('combobox'));
		await userEvent.click(await screen.findByRole('option', { name: 'Vindication' }));
		rerender(<StatOptionRows options={relevantStatOptions(group, lists, new Set())} />);
		await act(async () => new Promise(resolve => setTimeout(resolve, 50)));
		expect(raid.getDebuffs().vindication).toBe(true);
		expect(screen.getByRole('combobox').textContent).toBe('Vindication');
	});

	it('keeps a pick made in the list as another buff of its group hides', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const raid = player.getRaid()!;
		raid.setBuffs(RaidBuffs.create());
		raid.setDebuffs(Debuffs.create());
		const storeField = ['raid:buffs', 'raid:debuffs'] as const;
		// Arcane Intellect stands in for the condition.
		const inputs = [
			{ ...FaerieFire, storeField, showWhen: () => !raid.getBuffs().arcaneIntellect },
			{ ...Vindication, storeField },
		];
		renderWithHost(<StatOptionRows options={[{ stats: [], config: { label: 'Group', inputs } }]} />, host);

		await userEvent.click(screen.getByRole('combobox'));
		await userEvent.click(await screen.findByRole('option', { name: 'Vindication' }));
		act(() => raid.setBuffs(RaidBuffs.create({ arcaneIntellect: true })));
		await act(async () => new Promise(resolve => setTimeout(resolve, 50)));
		expect(raid.getDebuffs().vindication).toBe(true);
	});
});
