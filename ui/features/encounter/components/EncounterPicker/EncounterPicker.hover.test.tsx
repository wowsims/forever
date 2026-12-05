import { Encounter as EncounterProto, PresetEncounter, PresetTarget, Target as TargetProto } from '@generated/proto/common';
import { renderWithHost } from '@testing/react';
import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { AdvancedEncounterModal } from '../AdvancedEncounterModal';
import { EncounterPicker } from './EncounterPicker';

const source = vi.hoisted(() => {
	const listeners = new Set<() => void>();
	return {
		listeners,
		subscribe: (onChange: () => void) => {
			listeners.add(onChange);
			return () => listeners.delete(onChange);
		},
	};
});
vi.mock('@sim/state/subscriptions', async () => (await import('@testing/sim/subscriptions')).mockSubscriptions(source.subscribe));
vi.mock('@i18n/config', () => ({ default: { t: (key: string) => key } }));
const trackEvent = vi.hoisted(() => vi.fn());
vi.mock('../../../../tracking/utils', () => ({ trackEvent }));
vi.mock('../TargetsPicker', () => ({ TargetsPicker: () => null, TargetInputsPicker: () => null }));
vi.mock('./AreaTypesPicker', () => ({ AreaTypesPicker: () => null }));

const PRESETS = [
	PresetEncounter.create({
		path: 'Raid/Council',
		targets: [PresetTarget.create({ target: TargetProto.create({ name: 'Illidari Council', level: 63, swingSpeed: 2 }) })],
	}),
];

class FakeEncounter {
	proto = EncounterProto.create({ duration: 240, targets: [TargetProto.create({ name: 'Dummy', level: 63 })] });
	readonly sim = {
		db: { getAllPresetEncounters: () => PRESETS, getAllZones: () => [], getNpc: () => undefined, getZone: () => undefined },
		getShowDamageMetrics: () => true,
		getShowThreatMetrics: () => false,
		getShowHealingMetrics: () => false,
		raid: { getPlayer: () => undefined },
	};
	toProto() {
		return this.proto;
	}
	getDuration() {
		return 240;
	}
	getDurationVariation() {
		return 0;
	}
	getExecuteProportion20() {
		return 0.2;
	}
	getExecuteProportion35() {
		return 0.35;
	}
	getZoneId() {
		return 0;
	}
	matchesPreset() {
		return false;
	}
	applyPreset = vi.fn();
}

let encounter: FakeEncounter;
const parts = () => ({
	sim: { ...encounter.sim, encounter },
	player: { getPlayerSpec: () => ({ isHealingSpec: false, isTankSpec: false }), canEnableTargetDummies: () => false, shouldEnableTargetDummies: () => false },
});

// react-tooltip binds an anchor's listeners a tick after it mounts, so an early hover can land unheard.
const hoverUntilShown = (anchor: HTMLElement) =>
	waitFor(() => {
		fireEvent.mouseEnter(anchor);
		expect(screen.getByTestId('encounter-card')).toBeTruthy();
	});

beforeEach(() => {
	source.listeners.clear();
	encounter = new FakeEncounter();
});

const openPresetField = async (testId: string) => {
	await userEvent.click(document.getElementById(testId)!);
	return screen.getAllByRole('option');
};

describe('encounter preset hover card', () => {
	it.each([
		['the Encounter panel', 'encounter-preset-encouter', () => <EncounterPicker showExecuteProportion={false} />],
		['the Advanced dialog', 'aem-encounter-picker', () => <AdvancedEncounterModal open onOpenChange={() => {}} />],
	])('shows the card for a hovered preset in %s, without touching the encounter', async (_, testId, ui) => {
		renderWithHost(ui(), parts());
		const before = EncounterProto.clone(encounter.toProto());
		const options = await openPresetField(testId);

		await hoverUntilShown(options[1]);

		const card = screen.getByTestId('encounter-card');
		expect(card.textContent).toContain('Raid/Council');
		expect(card.textContent).toContain('Illidari Council');
		expect(EncounterProto.equals(encounter.toProto(), before)).toBe(true);
		expect(encounter.applyPreset).not.toHaveBeenCalled();
	});

	it('shows no card for Custom', async () => {
		renderWithHost(<EncounterPicker showExecuteProportion={false} />, parts());
		const options = await openPresetField('encounter-preset-encouter');

		await act(async () => {
			fireEvent.mouseEnter(options[0]);
			await new Promise(resolve => setTimeout(resolve, 100));
		});

		expect(screen.queryByTestId('encounter-card')).toBeNull();
	});
});
