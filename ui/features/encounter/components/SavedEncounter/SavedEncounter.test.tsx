import { Encounter as EncounterProto, HealingModel } from '@generated/proto/common';
import { SavedEncounter as SavedEncounterProto } from '@generated/proto/ui';
import { createSimStore } from '@sim/state/sim_store';
import { chipNamed, chips, nameInput, readStored, renderReady, saveButton, source } from '@testing/saved_panel';
import { displayMetricsSim } from '@testing/sim/fake_host';
import { hoverUntil } from '@testing/tooltip';
import { fireEvent, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { SavedEncounter } from './SavedEncounter';

vi.mock('@sim/state/subscriptions', async () =>
	(await import('@testing/sim/subscriptions')).mockSubscriptions((await import('@testing/saved_panel')).source.subscribe),
);

const STRINGS = vi.hoisted(
	() =>
		({
			'settings_tab.saved_encounters.encounter': 'Encounter',
			'settings_tab.saved_encounters.title': 'Saved Encounters',
			'settings_tab.saved_encounters.encounter_name': 'Encounter Name',
			'settings_tab.saved_encounters.save_encounter': 'Save Encounter',
			'common.name': 'Name',
		}) as Record<string, string>,
);
vi.mock('@i18n/config', () => ({ default: { t: (key: string) => STRINGS[key] ?? key } }));

const trackEvent = vi.hoisted(() => vi.fn());
vi.mock('../../../../tracking/utils', () => ({ trackEvent }));

const STORAGE_KEY = 'tbc-encounter-saved';

const encounterWith = (duration: number) => EncounterProto.create({ duration });
const storedJson = (duration: number) => SavedEncounterProto.toJson(SavedEncounterProto.create({ encounter: encounterWith(duration) }));

class FakeEncounter {
	proto = encounterWith(180);
	toProto() {
		return this.proto;
	}
	fromProto = vi.fn((proto: EncounterProto) => {
		this.proto = proto;
		source.notify();
	});
}

let encounter: FakeEncounter;
let host: any;
let presets: Array<any>;
let player: { playerSpec: { isTankSpec: boolean }; setHealingModel: ReturnType<typeof vi.fn> };

const setup = () => {
	source.listeners.clear();
	trackEvent.mockClear();
	window.localStorage.clear();
	encounter = new FakeEncounter();
	presets = [];
	player = { playerSpec: { isTankSpec: true }, setHealingModel: vi.fn() };
	host = {
		player,
		sim: {
			store: createSimStore(),
			waitForInit: () => Promise.resolve(),
			encounter,
			db: { getZone: () => undefined },
			...displayMetricsSim(),
		},
		get individualConfig() {
			return { presets: { encounters: presets } };
		},
		getSavedEncounterStorageKey: () => STORAGE_KEY,
	};
};

const renderPanel = () => renderReady(<SavedEncounter />, host);
const stored = () => readStored(STORAGE_KEY);

beforeEach(setup);

describe('SavedEncounter', () => {
	describe('hovering a chip', () => {
		it("shows the saved encounter's own card", async () => {
			window.localStorage.setItem(STORAGE_KEY, JSON.stringify({ Council: storedJson(240) }));
			await renderPanel();

			await hoverUntil(chipNamed('Council').querySelector('[data-testid="saved-data-set-name"]')!, () => screen.getByTestId('encounter-card'));

			expect(screen.getByTestId('encounter-card').textContent).toContain('4:00');
			expect(screen.getByTestId('encounter-card-source').textContent).toBe('settings_tab.encounter.card.saved');
		});

		it("shows a preset entry's card as a preset", async () => {
			presets = [{ name: 'Council', encounter: encounterWith(400) }];
			await renderPanel();

			await hoverUntil(chipNamed('Council').querySelector('[data-testid="saved-data-set-name"]')!, () => screen.getByTestId('encounter-card'));

			expect(screen.getByTestId('encounter-card-source').textContent).toBe('settings_tab.encounter.card.preset');
		});
	});

	it('leaves out a preset with no encounter and keeps one with no target', async () => {
		presets = [{ name: 'Empty' }, { name: 'Council', encounter: encounterWith(400) }];
		await renderPanel();

		expect(chips('presets').map(chip => chip.textContent)).toEqual(['Council']);
	});

	describe('saving', () => {
		it('writes the current encounter under the typed name and shows it as a chip', async () => {
			encounter.proto = encounterWith(500);
			await renderPanel();

			fireEvent.change(nameInput(), { target: { value: 'Council' } });
			fireEvent.click(saveButton());

			expect(chips('custom').map(chip => chip.textContent)).toEqual(['Council']);
			expect(stored()).toEqual({ Council: storedJson(500) });
			expect(trackEvent).toHaveBeenCalledWith({ action: 'settings', category: 'save', label: 'Encounter' });
		});
	});

	describe('loading', () => {
		it('restores a stored set and reports it', async () => {
			window.localStorage.setItem(STORAGE_KEY, JSON.stringify({ Council: storedJson(400) }));
			await renderPanel();

			fireEvent.click(chipNamed('Council').querySelector('[data-testid="saved-data-set-name"]')!);

			expect(encounter.fromProto).toHaveBeenCalledTimes(1);
			expect(encounter.fromProto.mock.calls[0]![0].duration).toBe(400);
			expect(trackEvent).toHaveBeenCalledWith({ action: 'settings', category: 'load', label: 'Encounter' });
		});

		it("gives a preset's healing model to a tank", async () => {
			const healingModel = HealingModel.create({ hps: 1337 });
			presets = [{ name: 'Onyxia', encounter: encounterWith(145), healingModel }];
			await renderPanel();

			fireEvent.click(chipNamed('Onyxia').querySelector('[data-testid="saved-data-set-name"]')!);

			expect(player.setHealingModel).toHaveBeenCalledWith(healingModel);
		});

		it('leaves a player who is not a tank on their own healing model', async () => {
			player.playerSpec.isTankSpec = false;
			presets = [{ name: 'Onyxia', encounter: encounterWith(145), healingModel: HealingModel.create({ hps: 1337 }) }];
			await renderPanel();

			fireEvent.click(chipNamed('Onyxia').querySelector('[data-testid="saved-data-set-name"]')!);

			expect(encounter.fromProto).toHaveBeenCalledTimes(1);
			expect(player.setHealingModel).not.toHaveBeenCalled();
		});
	});
});
