import {
	BattleShout,
	BUFFS_CONFIG,
	DEBUFFS_CONFIG,
	GreaterBlessingOfWisdom,
	ManaTideTotem,
	PARTY_BUFFS_CONFIG,
	RetributionAura,
	Thorns,
} from '@features/settings/model/buffs_debuffs';
import { RetributionAuraSpellPower, ThornsSpellPower } from '@features/settings/model/other_inputs';
import { isMultiIconOption } from '@features/settings/model/stat_options';
import { APLRotation } from '@generated/proto/apl';
import { Debuffs, RaidBuffs } from '@generated/proto/buffs';
import { Spec, Stat } from '@generated/proto/common';
import { ActionId } from '@sim/proto/action_id';
import { UnitStat } from '@sim/proto/stats';
import { renderWithHost } from '@testing/react';
import { filled } from '@testing/sim/hooks';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { StatOptionRows } from './StatOptionRows';
import { ToggleRow } from './ToggleRow';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const fillNames = () =>
	vi.spyOn(ActionId.prototype, 'fill').mockImplementation(function (this: ActionId) {
		return Promise.resolve(filled(this, this.itemId ? `Item ${this.itemId}` : `Spell ${this.spellId}`, 'icon.jpg'));
	});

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
