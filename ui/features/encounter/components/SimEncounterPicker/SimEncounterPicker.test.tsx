import { APLRotation } from '@generated/proto/apl';
import { Encounter, HealingModel, PresetEncounter, Spec, Target } from '@generated/proto/common';
import { SavedEncounter, UIDatabase } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { MY_ENCOUNTERS_STORAGE_KEY } from '@sim/state/storage_keys';
import { renderWithHost } from '@testing/react';
import { chipNamed, nameInput, saveButton } from '@testing/saved_panel';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { act, fireEvent, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ReactElement } from 'react';
import { afterAll, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { SavedEncounter as SavedEncounterPanel } from '../SavedEncounter';
import { SimEncounterPicker } from './SimEncounterPicker';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const STORAGE_KEY = 'sim-encounter-saved';

const encounter = (duration: number, targets = 1) =>
	Encounter.create({ duration, durationVariation: 5, targets: Array.from({ length: targets }, () => Target.create({ level: 63 })) });

const BOSS = PresetEncounter.create({
	path: 'Raid/Boss',
	targets: [{ path: 'Raid/Boss', target: Target.create({ level: 63 }) }],
	healingModel: HealingModel.create({ hps: 828 }),
});

beforeAll(() => {
	serveDatabase(UIDatabase.create({ encounters: [BOSS] }));
	i18n.addResourceBundle('en', 'translation', english, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
});
beforeEach(() => window.localStorage.clear());

const COUNCIL = encounter(90, 3);

const renderPicker = async (
	ui: ReactElement = <SimEncounterPicker />,
	spec = Spec.SpecDpsWarrior,
	saved: Record<string, SavedEncounter> = { Council: SavedEncounter.create({ encounter: COUNCIL }) },
) => {
	window.localStorage.setItem(
		STORAGE_KEY,
		JSON.stringify(Object.fromEntries(Object.entries(saved).map(([name, data]) => [name, SavedEncounter.toJson(data)]))),
	);
	const config = {
		autoRotation: () => APLRotation.create(),
		epStats: [],
		presets: { epWeights: [], encounters: [{ name: 'Patchwerk', encounter: encounter(300), healingModel: HealingModel.create({ hps: 1337 }) }] },
	};
	const { sim, host } = await makeIndividualSim({ spec, config });
	renderWithHost(ui, {
		...host,
		getStorageKey: (key: string) => `test-${key}`,
		getSavedEncounterStorageKey: () => STORAGE_KEY,
	});
	return sim;
};

const trigger = () => screen.getByRole('combobox');
const summary = () => screen.getByTestId('sim-encounter').querySelector('#sim-encounter-summary')!.textContent;

const pick = async (name: string) => {
	await userEvent.click(trigger());
	await userEvent.click(screen.getByRole('option', { name }));
};

// The planner stores an entry under the encounter's name.
const storeMine = (entries: Record<string, Encounter>) =>
	window.localStorage.setItem(
		`test-${MY_ENCOUNTERS_STORAGE_KEY}`,
		JSON.stringify(Object.fromEntries(Object.entries(entries).map(([name, data]) => [name, Encounter.toJson({ ...data, name })]))),
	);

// The options under a heading of the open list.
const section = (name: string) =>
	within(screen.getByRole('group', { name }))
		.getAllByRole('option')
		.map(option => option.textContent);

describe('SimEncounterPicker', () => {
	it('offers the presets, then the saved encounters, and loads the one picked into the live encounter', async () => {
		const sim = await renderPicker();
		expect(trigger().textContent).toBe('Custom');

		await userEvent.click(trigger());
		expect(screen.getAllByRole('option').map(option => option.textContent)).toEqual(['Custom', 'Patchwerk', 'Council']);
		await userEvent.click(screen.getByRole('option', { name: 'Council' }));

		expect(sim.encounter.getDuration()).toBe(90);
		expect(sim.encounter.getTargets()).toHaveLength(3);
		expect(trigger().textContent).toBe('Council');
		expect(summary()).toBe('1:30 ±5s · 3 targets');
	});

	it('lists My encounters between the presets and the saved encounters, and loads one marked as an entry', async () => {
		storeMine({ 'Two adds': encounter(200, 2) });
		const sim = await renderPicker();

		await userEvent.click(trigger());
		expect(screen.getAllByRole('option').map(option => option.textContent)).toEqual(['Custom', 'Patchwerk', 'Two adds', 'Council']);
		await userEvent.click(screen.getByRole('option', { name: 'Two adds' }));

		expect(sim.encounter.getDuration()).toBe(200);
		expect(sim.encounter.isMyEncounter()).toBe(true);
		expect(trigger().textContent).toBe('Two adds');
	});

	it('files each encounter under its heading, so an entry of My encounters and a saved encounter of one name read apart', async () => {
		storeMine({ Council: encounter(200, 2) });
		await renderPicker();

		await userEvent.click(trigger());
		expect([section('Presets'), section('My encounters'), section('Saved')]).toEqual([['Patchwerk'], ['Council'], ['Council']]);
	});

	it('names the entry of My encounters a marked encounter is, over a preset it sims the same as', async () => {
		storeMine({ 'Long fight': encounter(300) });
		await renderPicker();

		await pick('Long fight');
		expect(trigger().textContent).toBe('Long fight');
		await pick('Patchwerk');
		expect(trigger().textContent).toBe('Patchwerk');
	});

	it('shows a loaded entry of My encounters as edited once it changes, and an encounter under its name but not marked as imported', async () => {
		storeMine({ 'Two adds': encounter(200, 2) });
		const sim = await renderPicker();
		await pick('Two adds');

		act(() => sim.encounter.setDuration(240));
		expect(trigger().textContent).toBe('Two adds (edited)');

		act(() => sim.encounter.fromProto(Encounter.create({ ...encounter(150, 2), name: 'Two adds' })));
		expect(trigger().textContent).toBe('Two adds (imported)');
		await userEvent.click(trigger());
		expect(screen.getAllByRole('option').map(option => option.textContent)).toEqual(['Patchwerk', 'Two adds', 'Council']);
	});

	it('shows Custom once the loaded encounter is edited', async () => {
		const sim = await renderPicker();
		await pick('Patchwerk');
		expect(trigger().textContent).toBe('Patchwerk');

		act(() => sim.encounter.setDuration(240));

		expect(trigger().textContent).toBe('Custom');
		expect(summary()).toBe('4:00 ±5s · 1 target');
	});

	it('names the encounter the Saved Encounters panel marks as loaded, by the same rule', async () => {
		const sim = await renderPicker(
			<>
				<SimEncounterPicker />
				<SavedEncounterPanel />
			</>,
		);
		await act(async () => {});
		const marked = () => ['Patchwerk', 'Council'].filter(name => chipNamed(name).hasAttribute('data-active'));
		expect([trigger().textContent, marked()]).toEqual(['Custom', []]);

		await pick('Council');
		expect([trigger().textContent, marked()]).toEqual(['Council', ['Council']]);

		// Other target names sim the same.
		act(() => sim.encounter.fromProto(Encounter.create({ ...COUNCIL, targets: COUNCIL.targets.map(target => ({ ...target, name: 'Renamed' })) })));
		expect([trigger().textContent, marked()]).toEqual(['Council', ['Council']]);

		// Another zone does not: a zone bonus counts inside its zone.
		act(() => sim.encounter.fromProto(Encounter.create({ ...COUNCIL, zoneId: 1 })));
		expect([trigger().textContent, marked()]).toEqual(['Custom', []]);
		act(() => sim.encounter.fromProto(COUNCIL));

		act(() => sim.encounter.setDuration(240));
		expect([trigger().textContent, marked()]).toEqual(['Custom', []]);
	});

	describe('with the Saved Encounters panel', () => {
		const withPanel = (
			<>
				<SimEncounterPicker />
				<SavedEncounterPanel />
			</>
		);

		it('saves the encounter without the My encounters mark while an entry of them is loaded', async () => {
			storeMine({ 'Two adds': encounter(200, 2) });
			await renderPicker(withPanel);
			await pick('Two adds');

			fireEvent.change(nameInput(), { target: { value: 'Copy' } });
			fireEvent.click(saveButton());

			const stored = SavedEncounter.fromJson(JSON.parse(window.localStorage.getItem(STORAGE_KEY)!).Copy);
			expect([stored.encounter!.name, stored.encounter!.myEncounter]).toEqual(['Two adds', false]);
		});

		it('loads an entry stored with the mark unmarked, under its own name', async () => {
			storeMine({ 'Two adds': encounter(200, 2) });
			const shared = SavedEncounter.create({ encounter: { ...encounter(150, 2), name: 'Two adds', myEncounter: true } });
			const sim = await renderPicker(withPanel, Spec.SpecDpsWarrior, { Shared: shared });

			fireEvent.click(chipNamed('Shared').querySelector('[data-testid="saved-data-set-name"]')!);

			expect(sim.encounter.getDuration()).toBe(150);
			expect(sim.encounter.isMyEncounter()).toBe(false);
			expect(trigger().textContent).toBe('Shared');
		});
	});

	it("unmarks a tank's saved encounter in the panel once the healing model is edited", async () => {
		const sim = await renderPicker(<SavedEncounterPanel />, Spec.SpecProtectionWarrior);
		await act(async () => {});
		const player = sim.raid.getPlayer(0)!;
		act(() => sim.encounter.fromProto(COUNCIL));
		await userEvent.clear(nameInput());
		await userEvent.type(nameInput(), 'Healed');
		await userEvent.click(saveButton());
		const marked = () => ['Council', 'Healed'].filter(name => chipNamed(name).hasAttribute('data-active'));
		expect(marked()).toEqual(['Council', 'Healed']);

		act(() => player.setHealingModel({ ...player.getHealingModel(), hps: 900 }));

		expect(marked()).toEqual(['Council']);
	});

	it("gives a picked preset's healing model to a tank", async () => {
		const sim = await renderPicker(<SimEncounterPicker />, Spec.SpecProtectionWarrior);

		await pick('Patchwerk');

		expect(sim.encounter.getDuration()).toBe(300);
		expect(sim.raid.getPlayer(0)!.getHealingModel().hps).toBe(1337);
	});

	it('leaves a player who is not a tank on their own healing model', async () => {
		const sim = await renderPicker();
		const before = sim.raid.getPlayer(0)!.getHealingModel();

		await pick('Patchwerk');

		expect(sim.encounter.getDuration()).toBe(300);
		expect(sim.raid.getPlayer(0)!.getHealingModel()).toEqual(before);
	});

	it('lists a database preset once the database has loaded, and loads its targets and healing model', async () => {
		const config = {
			autoRotation: () => APLRotation.create(),
			epStats: [],
			presets: { epWeights: [], encounters: [{ name: 'Boss', presetPath: BOSS.path, encounter: Encounter.create({ duration: 493 }) }] },
		};
		const { sim, host } = await makeIndividualSim({ spec: Spec.SpecProtectionWarrior, config });
		const { db } = sim;
		let finishLoad = () => {};
		vi.spyOn(sim, 'waitForInit').mockReturnValue(new Promise(resolve => (finishLoad = resolve)));
		const loadedDb = vi.spyOn(sim, 'db', 'get').mockReturnValue(null as never);
		renderWithHost(
			<>
				<SimEncounterPicker />
				<SavedEncounterPanel />
			</>,
			{ ...host, getStorageKey: (key: string) => `test-${key}`, getSavedEncounterStorageKey: () => STORAGE_KEY } as unknown as Record<string, unknown>,
		);
		expect(screen.queryByText('Boss')).toBeNull();

		loadedDb.mockReturnValue(db);
		await act(async () => finishLoad());
		await pick('Boss');

		expect(sim.encounter.getDuration()).toBe(493);
		expect(sim.encounter.getTargets()).toHaveLength(1);
		expect(sim.raid.getPlayer(0)!.getHealingModel().hps).toBe(828);
		expect(trigger().textContent).toBe('Boss');
		expect(chipNamed('Boss').hasAttribute('data-active')).toBe(true);
	});
});
