import {
	BattleShout,
	BUFFS_CONFIG,
	DEBUFFS_CONFIG,
	FaerieFire,
	GreaterBlessingOfWisdom,
	ManaTideTotem,
	PARTY_BUFFS_CONFIG,
	RetributionAura,
	SunderArmor,
	Thorns,
} from '@features/settings/model/buffs_debuffs';
import { RetributionAuraSpellPower, ThornsSpellPower } from '@features/settings/model/other_inputs';
import { isMultiIconOption, relevantStatOptions } from '@features/settings/model/stat_options';
import { APLRotation } from '@generated/proto/apl';
import { Debuffs, PartyBuffs, RaidBuffs } from '@generated/proto/buffs';
import { Spec, Stat } from '@generated/proto/common';
import { UnitStat } from '@sim/proto/stats';
import { renderWithHost } from '@testing/react';
import { fillNames } from '@testing/sim/hooks';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { StatOptionRows } from './StatOptionRows';
import { ToggleRow } from './ToggleRow';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const SPEC = {
	autoRotation: () => APLRotation.create(),
	epStats: [Stat.StatAttackPower],
	displayStats: [UnitStat.fromStat(Stat.StatAttackPower)],
	presets: { epWeights: [] },
};

beforeAll(() => serveDatabase());

describe('StatOptionRows', () => {
	// The minor armor debuffs share one category in the sim, so only the strongest applies.
	it('offers a group whose debuffs do not stack as one list, and a pick turns the others off', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create({ faerieFire: true, curseOfRecklessness: true }));
		fillNames();
		const minorArmor = DEBUFFS_CONFIG.filter(
			option => isMultiIconOption(option) && option.config.inputs.some(input => input.label?.startsWith('Puncture Armor')),
		);
		renderWithHost(<StatOptionRows options={minorArmor} />, host as unknown as Record<string, unknown>);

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
		renderWithHost(<StatOptionRows options={majorArmor} />, host as unknown as Record<string, unknown>);

		const list = await screen.findByRole('combobox');
		await waitFor(() => expect(list.textContent).toMatch(/^(.+), (.+)$/));
		const [first] = list.textContent!.split(', ');
		await userEvent.click(list);
		await userEvent.click(await screen.findByRole('option', { name: first }));
		const { sunderArmor, exposeArmor } = player.getRaid()!.getDebuffs();
		expect([sunderArmor, exposeArmor]).toEqual([true, false]);
		expect(screen.getByRole('combobox').textContent).toBe(first);
	});

	it('follows a loaded build that swaps one of several debuffs that are on', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const raid = player.getRaid()!;
		raid.setDebuffs(Debuffs.create({ faerieFire: true, curseOfRecklessness: true }));
		fillNames();
		const minorArmor = DEBUFFS_CONFIG.filter(option => isMultiIconOption(option) && option.config.inputs.includes(FaerieFire));
		renderWithHost(<StatOptionRows options={minorArmor} />, host as unknown as Record<string, unknown>);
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
		renderWithHost(<StatOptionRows options={hidden} />, host as unknown as Record<string, unknown>);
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
		renderWithHost(<StatOptionRows options={[{ stats: [], config: { label: 'Armor', inputs: [input] } }]} />, host as unknown as Record<string, unknown>);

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
		renderWithHost(<StatOptionRows options={shouts} />, host as unknown as Record<string, unknown>);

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
		renderWithHost(<StatOptionRows options={wisdom} />, host as unknown as Record<string, unknown>);

		await userEvent.click(await screen.findByRole('combobox'));
		await userEvent.click(await screen.findByRole('option', { name: 'Greater Blessing of Wisdom Rank 2' }));

		expect(player.getBuffs().greaterBlessingOfWisdom).toBe(2);
		expect(screen.getByRole('combobox').textContent).toBe('Greater Blessing of WisdomRank 2');
	});

	// Mana Tide Totems counts the totems, up to 4, and has no improving talents.
	it('shows a capped count as one, which counts up to its cap', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		fillNames();
		renderWithHost(<ToggleRow player={player} config={ManaTideTotem} />, host as unknown as Record<string, unknown>);

		await userEvent.click(await screen.findByRole('switch'));
		expect(screen.queryByRole('button', { name: 'Improved' })).toBeNull();
		const more = screen.getByRole('button', { name: 'settings_tab.rows.more' });
		for (let count = 1; count < 4; count++) await userEvent.click(more);
		expect(player.getParty()!.getBuffs().manaTideTotems).toBe(4);
		expect((more as HTMLButtonElement).disabled).toBe(true);
	});

	it("leaves a row on when its icon's badge is pressed, which says why the buff is kept", async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getParty()!.setBuffs(PartyBuffs.create({ manaTideTotems: 1 }));
		fillNames();
		renderWithHost(<ToggleRow player={player} config={{ ...ManaTideTotem, keptBy: () => true }} />, host as unknown as Record<string, unknown>);

		await userEvent.click(await screen.findByTestId('icon-swatch-kept'));
		expect(player.getParty()!.getBuffs().manaTideTotems).toBe(1);
	});

	it("shows a tank the caster's spell power beside Thorns and Retribution Aura while each is on", async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC, spec: Spec.SpecProtectionWarrior });
		fillNames();
		const damageShields = [...BUFFS_CONFIG, ...PARTY_BUFFS_CONFIG].filter(option => option.config === Thorns || option.config === RetributionAura);
		renderWithHost(<StatOptionRows options={damageShields} />, host as unknown as Record<string, unknown>);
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
});
