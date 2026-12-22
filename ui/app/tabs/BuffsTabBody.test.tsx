import * as OtherInputs from '@features/settings/model/other_inputs';
import type { RenderableStatOptions } from '@features/settings/model/stat_options';
import { withSelection } from '@features/stat-filters/model/stat_filters';
import { APLRotation } from '@generated/proto/apl';
import { PartyBuffs, RaidBuffs } from '@generated/proto/buffs';
import { Spec, Stat } from '@generated/proto/common';
import { UnitStat } from '@sim/proto/stats';
import { renderWithHost } from '@testing/react';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { act, fireEvent, screen, within } from '@testing-library/react';
import type { ReactNode } from 'react';
import { beforeAll, describe, expect, it, vi } from 'vitest';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

// Everything the tabs mount besides the buff and debuff sections, the Settings tab's custom sections and its other inputs.
// None of it is under test here.
vi.mock('@features/gear/components/SelectorModal', () => ({ SelectorModal: () => null }));
vi.mock('../PresetConfigurationPicker', () => ({ PresetConfigurationPicker: () => null }));
vi.mock('@sim/hooks/useSimReady', () => ({ useSimReady: () => true }));
vi.mock('@features/encounter', () => ({ EncounterPicker: () => null, SavedEncounter: () => null, TargetsPicker: () => null }));
vi.mock('@features/settings', async () => ({
	BuffSection: ({ section, empty, filter, children }: { section: string; empty: boolean; filter?: ReactNode; children: ReactNode }) => (
		<section data-section={section} data-empty={empty}>
			{filter}
			{children}
		</section>
	),
	RaidBuffs: ({ options, miscOptions }: { options: RenderableStatOptions[]; miscOptions: RenderableStatOptions[] }) => {
		rendered.push([...options, ...miscOptions]);
		return null;
	},
	ConsumesFilters: () => null,
	ConsumesPicker: () => null,
	CustomSection: ({ section }: { section: { id: string } }) => <section data-custom-section={section.id} />,
	OtherSettings: (await import('@features/settings/components/OtherSettings')).OtherSettings,
	PlayerSettings: () => null,
	SavedSettings: () => null,
}));

let rendered: RenderableStatOptions[][] = [];
const { BuffsTabBody } = await import('./BuffsTabBody');
const { SettingsTabBody } = await import('./SettingsTabBody');

const SPEC = {
	autoRotation: () => APLRotation.create(),
	presets: { epWeights: [] },
	displayStats: [UnitStat.fromStat(Stat.StatStrength)],
	// Stamina keeps Blood Pact on offer, so the Party Buffs section renders between the raid buffs and the debuffs.
	epStats: [Stat.StatAttackPower, Stat.StatStamina],
	includeBuffDebuffInputs: [] as unknown[],
	excludeBuffDebuffInputs: [] as unknown[],
	otherInputs: { inputs: [] as unknown[] },
	encounterPicker: { showExecuteProportion: false },
};

beforeAll(() => serveDatabase());

const setup = async (
	overrides: Partial<typeof SPEC> & { sections?: Array<{ id: string; title: string }> } = {},
	simDisabled = false,
	body = <BuffsTabBody />,
	spec = Spec.SpecDpsWarrior,
) => {
	const config = { ...SPEC, ...overrides };
	const { sim, player } = await makeIndividualSim({ config, spec });
	rendered = [];
	renderWithHost(body, { sim, player, individualConfig: config, simDisabled, getStorageKey: (keyPart: string) => `test${keyPart}` });
	return { sim, player };
};

const lastRaidPartyAndDebuffLists = () => rendered.slice(-3);
const unpickedOfferCounts = () => lastRaidPartyAndDebuffLists().map(rows => rows.filter(row => !row.config.keptBy).length);
const rowCounts = () => lastRaidPartyAndDebuffLists().map(rows => rows.length);
const section = (name: string) => document.querySelector(`[data-section="${name}"]`);

const showAll = async (slot: 'buffs' | 'debuffs') => {
	await act(async () => {
		fireEvent.click(screen.getByTestId(`${slot}-filter-button`));
	});
	act(() => {
		fireEvent.click(screen.getByTestId(`${slot}-filter-all`));
	});
};

describe('BuffsTabBody buff and debuff filters', () => {
	it('offers every buff once the buff filter shows every stat, and leaves the debuffs to their own filter', async () => {
		await setup();
		const [raidBuffs, , debuffs] = unpickedOfferCounts();
		const rows = rowCounts();
		expect(raidBuffs).toBeLessThan(rows[0]);

		await showAll('buffs');
		expect(unpickedOfferCounts()).toEqual([rows[0], rows[1], debuffs]);
		expect(rowCounts()).toEqual(rows);
	});

	it('offers every debuff once the debuff filter shows every stat, and leaves the buffs to their own filter', async () => {
		await setup();
		const [raidBuffs, partyBuffs, debuffs] = unpickedOfferCounts();
		const rows = rowCounts();
		expect(debuffs).toBeLessThan(rows[2]);

		await showAll('debuffs');
		expect(unpickedOfferCounts()).toEqual([raidBuffs, partyBuffs, rows[2]]);
		expect(rowCounts()).toEqual(rows);
	});
});

describe('BuffsTabBody sections', () => {
	const noPartyBuffStats = { displayStats: [], epStats: [Stat.StatStrength] };

	it('shows Party Buffs while a party buff the filter hides is picked, and drops it once cleared', async () => {
		const { player } = await setup(noPartyBuffStats);
		const party = player.getParty()!;

		act(() => party.setBuffs(PartyBuffs.create({ bloodPact: true })));
		expect(section('party_buffs')).not.toBeNull();

		act(() => party.setBuffs(PartyBuffs.create()));
		expect(section('party_buffs')).toBeNull();
	});

	it('collapses the raid buffs body while the filter hides every stat and no raid buff is picked', async () => {
		const { sim, player } = await setup();
		expect(section('raid_buffs')?.getAttribute('data-empty')).toBe('false');

		act(() => sim.setFilters(withSelection(sim.getFilters(), 'buffs', [])));
		expect(section('raid_buffs')?.getAttribute('data-empty')).toBe('true');

		act(() => player.getRaid()!.setBuffs(RaidBuffs.create({ arcaneIntellect: true })));
		expect(section('raid_buffs')?.getAttribute('data-empty')).toBe('false');
	});
});

describe('SettingsTabBody custom sections', () => {
	const sections = [
		{ id: 'healing-settings', title: 'Healing Settings' },
		{ id: 'healing-inputs', title: 'Healing Inputs' },
	];
	const customSections = () => [...document.querySelectorAll('[data-custom-section]')].map(node => node.getAttribute('data-custom-section'));

	it('shows the sections in a sim', async () => {
		await setup({ sections }, false, <SettingsTabBody />);

		expect(customSections()).toEqual(['healing-settings', 'healing-inputs']);
	});

	it('leaves the sections out with simulation disabled', async () => {
		await setup({ sections }, true, <SettingsTabBody />);

		expect(customSections()).toEqual([]);
	});
});

describe('SettingsTabBody tank inputs', () => {
	const TANK_INPUTS = [
		OtherInputs.TankAssignment,
		OtherInputs.InspirationUptime,
		OtherInputs.IncomingHps,
		OtherInputs.HealingCadence,
		OtherInputs.HealingCadenceVariation,
		OtherInputs.AbsorbFrac,
		OtherInputs.BurstWindow,
		OtherInputs.HpPercentForDefensives,
	];
	const PROTECTION_WARRIOR = { otherInputs: { inputs: [OtherInputs.InputDelay, ...TANK_INPUTS, OtherInputs.InFrontOfTarget] } };
	const HUNTER = { otherInputs: { inputs: [OtherInputs.InputDelay, OtherInputs.TankAssignment] } };

	const block = (name: string) => document.querySelector<HTMLElement>(`[data-block="${name}"]`);
	const rowsOf = (name: string, inputs: ReadonlyArray<{ label: string }>) =>
		inputs.filter(input => within(block(name)!).queryAllByLabelText(input.label).length > 0).map(input => input.label);

	it('shows a protection warrior eight tank rows under Encounter and none under Other', async () => {
		const { sim } = await setup(PROTECTION_WARRIOR, false, <SettingsTabBody />, Spec.SpecProtectionWarrior);
		act(() => sim.applyDefaults(true, false));

		expect(rowsOf('tank-settings', TANK_INPUTS)).toEqual(TANK_INPUTS.map(input => input.label));
		expect(rowsOf('other-settings', TANK_INPUTS)).toEqual([]);
		expect(rowsOf('other-settings', [OtherInputs.InputDelay, OtherInputs.InFrontOfTarget])).toHaveLength(2);
	});

	it('shows a hunter no Tank block while threat metrics are off', async () => {
		await setup(HUNTER, false, <SettingsTabBody />, Spec.SpecHunter);

		expect(block('other-settings')).not.toBeNull();
		expect(block('tank-settings')).toBeNull();
	});

	it('shows a hunter the Tank Assignment row once threat metrics are on', async () => {
		const { sim } = await setup(HUNTER, false, <SettingsTabBody />, Spec.SpecHunter);
		act(() => sim.setShowThreatMetrics(true));

		expect(rowsOf('tank-settings', TANK_INPUTS)).toEqual([OtherInputs.TankAssignment.label]);
	});
});

describe('BuffsTabBody with simulation disabled', () => {
	it('leaves the debuffs out', async () => {
		await setup({}, true);

		expect(section('debuffs')).toBeNull();
	});
});
