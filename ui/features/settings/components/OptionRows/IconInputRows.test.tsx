import type { IconInputConfig } from '@features/inputs/icon_inputs';
import { SpellTooltipHost } from '@features/tooltips';
import { APLRotation } from '@generated/proto/apl';
import { Debuffs, RaidBuffs } from '@generated/proto/buffs';
import { Stat } from '@generated/proto/common';
import type { Player } from '@sim/player/player';
import { ActionId } from '@sim/proto/action_id';
import { UnitStat } from '@sim/proto/stats';
import { renderWithHost } from '@testing/react';
import { fillNames } from '@testing/sim/hooks';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { hoverUntil } from '@testing/tooltip';
import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { ChoiceRow } from './ChoiceRow';
import { IconInputRows } from './IconInputRows';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const SPEC = {
	autoRotation: () => APLRotation.create(),
	epStats: [Stat.StatAttackPower],
	displayStats: [UnitStat.fromStat(Stat.StatAttackPower)],
	presets: { epWeights: [] },
};

// A choice list with one choice besides none, as a spec writes a trained-or-not pet ability. It stores into the raid's
// Hunter's Mark here, a field the test can read back.
const markInput: IconInputConfig<Player<any>, number> = {
	type: 'iconEnum',
	id: 'test-mark',
	label: 'Mark',
	storeField: 'raid:debuffs',
	zeroValue: 0,
	equals: (a: number, b: number) => a === b,
	values: [{ value: 0 }, { value: 1, actionId: ActionId.fromSpellId(14325) }],
	getValue: (player: Player<any>) => (player.getRaid()!.getDebuffs().huntersMark ? 1 : 0),
	setValue: (player: Player<any>, value: number) => player.getRaid()!.setDebuffs({ ...player.getRaid()!.getDebuffs(), huntersMark: value > 0 }),
};

const helpedInput = { ...markInput, labelTooltip: 'Marks the target.' } as typeof markInput;
const HELP = 'settings_tab.rows.help';

// The tooltips load once for the whole file. A spell's own text is `d`, its buff's `a`.
const serveTooltips = () => {
	const spells = { 14325: { n: "Hunter's Mark", d: ['Marks the target for all attackers.'], a: ['Marked for all attackers.'] } };
	vi.stubGlobal('fetch', async (url: string) => ({
		ok: true,
		json: async () => (url.endsWith('/tooltips.json') ? { spells, items: {}, sets: {} } : {}),
	}));
};

beforeAll(() => serveDatabase());

describe('IconInputRows', () => {
	it('keeps a pick made in a choice list as an earlier choice of it hides', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const raid = player.getRaid()!;
		raid.setBuffs(RaidBuffs.create());
		// It stores into the raid's Grace of Air Totem rank, and Arcane Intellect stands in for the first choice's condition.
		const input: IconInputConfig<Player<any>, number> = {
			type: 'iconEnum',
			id: 'test-choices',
			label: 'Choices',
			storeField: 'raid:buffs',
			zeroValue: 0,
			equals: (a: number, b: number) => a === b,
			values: [
				{ value: 0 },
				{ value: 1, text: 'First', actionId: ActionId.fromSpellId(14323), showWhen: () => !raid.getBuffs().arcaneIntellect },
				{ value: 2, text: 'Second', actionId: ActionId.fromSpellId(14324) },
				{ value: 3, text: 'Third', actionId: ActionId.fromSpellId(14325) },
			],
			getValue: () => raid.getBuffs().graceOfAirTotem,
			setValue: (_player: Player<any>, value: number) => raid.setBuffs({ ...raid.getBuffs(), graceOfAirTotem: value }),
		};
		renderWithHost(<IconInputRows player={player} inputs={[input]} />, host);

		await userEvent.click(await screen.findByRole('combobox', { name: 'Choices' }));
		await userEvent.click(await screen.findByRole('option', { name: /14325|Third/ }));
		await waitFor(() => expect(raid.getBuffs().graceOfAirTotem).toBe(3));
		act(() => raid.setBuffs({ ...raid.getBuffs(), arcaneIntellect: true }));
		await act(async () => new Promise(resolve => setTimeout(resolve, 50)));
		expect(raid.getBuffs().graceOfAirTotem).toBe(3);
		expect(document.activeElement).toBe(screen.getByRole('combobox', { name: 'Choices' }));
		await userEvent.click(screen.getByRole('combobox', { name: 'Choices' }));
		expect(screen.getAllByRole('option')).toHaveLength(3);
		expect(screen.getByRole('option', { selected: true }).textContent).toMatch(/14325|Third/);
	});

	it('offers a choice list with one choice besides none as a row that turns it on and off', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create());
		fillNames();
		renderWithHost(<IconInputRows player={player} inputs={[markInput]} />, host);

		expect(screen.queryByRole('combobox')).toBeNull();
		expect(screen.queryByRole('button', { name: HELP })).toBeNull();
		await userEvent.click(screen.getByRole('switch', { name: 'Mark' }));
		expect(player.getRaid()!.getDebuffs().huntersMark).toBe(true);

		await userEvent.click(screen.getByRole('switch', { name: 'Mark' }));
		expect(player.getRaid()!.getDebuffs().huntersMark).toBe(false);
	});

	it('turns on from a press on the icon and off from one on the name, and stays as it is from one on the help mark', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create());
		fillNames();
		renderWithHost(<IconInputRows player={player} inputs={[helpedInput]} />, host);
		const row = screen.getByRole('switch', { name: 'Mark' });

		await userEvent.click(await screen.findByLabelText('Spell 14325'));
		expect([player.getRaid()!.getDebuffs().huntersMark, row.getAttribute('aria-checked')]).toEqual([true, 'true']);
		await userEvent.click(screen.getByRole('button', { name: HELP }));
		expect(player.getRaid()!.getDebuffs().huntersMark).toBe(true);
		await userEvent.click(screen.getByText('Mark'));
		expect([player.getRaid()!.getDebuffs().huntersMark, row.getAttribute('aria-checked')]).toEqual([false, 'false']);
	});

	it('says what a disabled input is for on its help mark', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create());
		fillNames();
		const disabled = { ...helpedInput, enableWhen: () => false } as typeof helpedInput;
		renderWithHost(<IconInputRows player={player} inputs={[disabled]} />, host);

		expect((screen.getByRole('switch', { name: 'Mark' }) as HTMLButtonElement).disabled).toBe(true);
		await hoverUntil(screen.getByRole('button', { name: HELP }), () => screen.getByText('Marks the target.'));
	});

	it("shows the help in place of the spell's tooltip while the pointer or the focus is on the help mark", async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create());
		fillNames();
		serveTooltips();
		renderWithHost(
			<>
				<IconInputRows player={player} inputs={[helpedInput]} />
				<SpellTooltipHost />
			</>,
			host,
		);
		const name = screen.getByRole('switch', { name: 'Mark' });
		const mark = screen.getByRole('button', { name: HELP });

		await hoverUntil(name, () => screen.getByTestId('spell-tooltip'));
		await hoverUntil(mark, () => {
			screen.getByText('Marks the target.');
			expect(screen.queryByTestId('spell-tooltip')).toBeNull();
		});

		await hoverUntil(name, () => screen.getByTestId('spell-tooltip'));
		act(() => name.focus());
		// react-tooltip drops an event within 50 ms of the one it last heard.
		await act(async () => new Promise(resolve => setTimeout(resolve, 60)));
		await userEvent.tab();
		expect(document.activeElement).toBe(mark);
		await waitFor(() => expect(screen.queryByTestId('spell-tooltip')).toBeNull());
		expect(screen.getByText('Marks the target.')).toBeDefined();
	});

	it('reads None while nothing is picked in a field with its name above it, and its name in one without', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create());
		const input = { ...markInput, values: [...(markInput.values as Array<object>), { value: 2, actionId: ActionId.fromSpellId(14324) }] } as Extract<
			typeof markInput,
			{ type: 'iconEnum' }
		>;
		renderWithHost(
			<>
				<IconInputRows player={player} inputs={[input]} />
				<ChoiceRow player={player} config={{ ...input, label: 'Unlabelled' }} />
			</>,
			host,
		);

		expect(screen.getByRole('combobox', { name: 'Mark' }).textContent).toBe('settings_tab.rows.none');
		expect(screen.getByRole('combobox', { name: 'Unlabelled' }).textContent).toBe('Unlabelled');
	});

	it("offers no None where the input has no choice for it, and reads the input's own name for it where it has one", async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create());
		fillNames();
		const [none, first] = markInput.values as Array<{ value: number }>;
		const second = { value: 2, actionId: ActionId.fromSpellId(14324) };
		const withValues = (label: string, values: Array<object>) => ({ ...markInput, label, values }) as typeof markInput;
		renderWithHost(
			<IconInputRows
				player={player}
				inputs={[withValues('Stance', [first, second]), withValues('Judgement', [{ ...none, tooltip: 'No judgement' }, first, second])]}
			/>,
			host,
		);
		const options = async (name: string) => {
			await userEvent.click(screen.getByRole('combobox', { name }));
			const texts = screen.getAllByRole('option').map(option => option.textContent);
			await userEvent.keyboard('{Escape}');
			return texts;
		};

		expect(screen.getByRole('combobox', { name: 'Stance' }).textContent).toBe('settings_tab.rows.none');
		expect(await options('Stance')).toEqual(['Spell 14325', 'Spell 14324']);
		expect(screen.getByRole('combobox', { name: 'Judgement' }).textContent).toBe('No judgement');
		expect(await options('Judgement')).toEqual(['No judgement', 'Spell 14325', 'Spell 14324']);
	});

	it('gives the choice back when the row shows again', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		const raid = player.getRaid()!;
		raid.setBuffs(RaidBuffs.create());
		raid.setDebuffs(Debuffs.create({ huntersMark: true }));
		const input = { ...markInput, storeField: ['raid:debuffs', 'raid:buffs'], showWhen: () => !raid.getBuffs().arcaneIntellect } as typeof markInput;
		renderWithHost(<IconInputRows player={player} inputs={[input]} />, host);

		act(() => raid.setBuffs(RaidBuffs.create({ arcaneIntellect: true })));
		expect(raid.getDebuffs().huntersMark).toBe(false);
		act(() => raid.setBuffs(RaidBuffs.create()));
		expect(raid.getDebuffs().huntersMark).toBe(true);
	});

	// A sacrificed demon shows under its summon's icon with what the sacrifice gives.
	it("opens a pick's buff from its icon, and says what the field is for on its label", async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create({ huntersMark: true }));
		fillNames();
		const demon = { ...markInput, labelTooltip: 'Which demon was sacrificed.' } as Extract<typeof markInput, { type: 'iconEnum' }>;
		demon.values = [
			{ value: 0 },
			{ value: 1, actionId: ActionId.fromSpellId(688), buffActionId: ActionId.fromSpellId(18789) },
			{ value: 2, actionId: ActionId.fromSpellId(697), buffActionId: ActionId.fromSpellId(18792) },
		];
		const { container } = renderWithHost(<IconInputRows player={player} inputs={[demon]} />, host);

		await waitFor(() => expect(container.querySelector('a')?.getAttribute('href')).toBe(ActionId.makeSpellUrl(18789)));
		await hoverUntil(screen.getByText('Mark'), () => screen.getByText('Which demon was sacrificed.'));
	});

	it('shows what the buff of the choice hovered in the open list does, and of the one picked on its icon', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create());
		fillNames();
		serveTooltips();
		const input = { ...markInput } as Extract<typeof markInput, { type: 'iconEnum' }>;
		input.values = [{ value: 0 }, { value: 1, text: 'Imp', actionId: ActionId.fromSpellId(688), buffActionId: ActionId.fromSpellId(14325) }];
		renderWithHost(
			<>
				<ChoiceRow player={player} config={input} />
				<SpellTooltipHost />
			</>,
			host,
		);
		await userEvent.click(await screen.findByRole('combobox'));
		const imp = (await screen.findAllByRole('option'))[1];

		await hoverUntil(imp, () => expect(screen.getByTestId('spell-tooltip').textContent).toContain('Marked for all attackers.'));

		await userEvent.click(imp);
		expect(player.getRaid()!.getDebuffs().huntersMark).toBe(true);
		await waitFor(() => expect(screen.queryByTestId('spell-tooltip')).toBeNull());
		await hoverUntil(document.querySelector('.ui-icon-picker-swatch')!, () =>
			expect(screen.getByTestId('spell-tooltip').textContent).toContain('Marked for all attackers.'),
		);
	});
});
