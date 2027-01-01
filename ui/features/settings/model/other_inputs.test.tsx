import { ConnectedNumberField } from '@features/inputs/components/ConnectedTextField';
import { SimHostProvider } from '@sim/context/SimHostContext';
import { fakeHost } from '@testing/sim/fake_host';
import { source } from '@testing/sim/source';
import { act, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import {
	AbsorbFrac,
	BurstWindow,
	ChannelClipDelay,
	DistanceFromTarget,
	HealingCadence,
	HealingCadenceVariation,
	HpPercentForDefensives,
	IncomingHps,
	InFrontOfTarget,
	InputDelay,
	InspirationUptime,
	RetributionAuraSpellPower,
	splitOtherInputs,
	TankAssignment,
	ThornsSpellPower,
} from './other_inputs';

vi.mock('@sim/state/subscriptions', async () => {
	const { mockSubscriptions } = await import('@testing/sim/subscriptions');
	return mockSubscriptions((await import('@testing/sim/source')).source.subscribe);
});
vi.mock('@i18n/config', () => ({ default: { t: (key: string) => key } }));

let distance = 0;

const mount = () => {
	const player = {
		getDistanceFromTarget: () => distance,
		setDistanceFromTarget: (value: number) => {
			distance = value;
			source.notify();
		},
	} as any;
	render(
		<SimHostProvider host={fakeHost({ player })}>
			<ConnectedNumberField modObject={player} config={DistanceFromTarget} />
		</SimHostProvider>,
	);
};

const input = () => screen.getByRole('textbox') as HTMLInputElement;

// A real `change` Event, not `fireEvent`, because the picker reads the native value the user
// typed, and going around `fireEvent` goes around act too. The commit notifies the source, which
// re-renders the picker, so the dispatch is wrapped rather than the assertions that follow it.
const commit = (text: string) => {
	input().value = text;
	act(() => void input().dispatchEvent(new Event('change', { bubbles: true })));
};

beforeEach(() => {
	source.listeners.clear();
	distance = 20;
});

describe('DistanceFromTarget', () => {
	// A negative distance is accepted by the sim and then persisted into saved settings and share
	// links, so the picker is what has to reject it.
	it('drops the sign on a negative distance', () => {
		mount();

		commit('-5');
		expect(distance).toBe(5);
	});
});

// The number only means something on a tank that has the aura ticked: a tank spec, or any spec while the Sim
// settings show threat and tank options.
describe('RetributionAuraSpellPower', () => {
	const fakePlayer = (isTankSpec: boolean, retributionAura: boolean, showThreatMetrics = false) =>
		({
			getPlayerSpec: () => ({ isTankSpec }),
			sim: { getShowThreatMetrics: () => showThreatMetrics },
			getParty: () => ({ getBuffs: () => ({ retributionAura }) }),
		}) as any;

	it('shows only for a tank with the aura selected', () => {
		expect(RetributionAuraSpellPower.showWhen(fakePlayer(true, true))).toBe(true);
		expect(RetributionAuraSpellPower.showWhen(fakePlayer(true, false))).toBe(false);
		expect(RetributionAuraSpellPower.showWhen(fakePlayer(false, true))).toBe(false);
		expect(RetributionAuraSpellPower.showWhen(fakePlayer(false, true, true))).toBe(true);
		expect(RetributionAuraSpellPower.showWhen(fakePlayer(false, false, true))).toBe(false);
	});

	it('stays off a healing spec with the aura selected and the threat and tank options shown', () => {
		const healer = { ...fakePlayer(false, true, true), getPlayerSpec: () => ({ isTankSpec: false, isHealingSpec: true }) };
		expect(RetributionAuraSpellPower.showWhen(healer)).toBe(false);
	});
});

// The same rule for Thorns, whose number lives on the player's own buffs next to the Thorns toggle.
describe('ThornsSpellPower', () => {
	const fakePlayer = (isTankSpec: boolean, thorns: boolean, showThreatMetrics = false) =>
		({ getPlayerSpec: () => ({ isTankSpec }), sim: { getShowThreatMetrics: () => showThreatMetrics }, getBuffs: () => ({ thorns }) }) as any;

	it('shows only for a tank with Thorns selected', () => {
		expect(ThornsSpellPower.showWhen(fakePlayer(true, true))).toBe(true);
		expect(ThornsSpellPower.showWhen(fakePlayer(true, false))).toBe(false);
		expect(ThornsSpellPower.showWhen(fakePlayer(false, true))).toBe(false);
		expect(ThornsSpellPower.showWhen(fakePlayer(false, true, true))).toBe(true);
	});
});

// A tank spec always shows its healing model. Any other spec shows it with the threat and tank options.
describe('IncomingHps', () => {
	const fakePlayer = (isTankSpec: boolean, showThreatMetrics: boolean) =>
		({ getPlayerSpec: () => ({ isTankSpec }), sim: { getShowThreatMetrics: () => showThreatMetrics } }) as any;

	it('shows on a tank spec, and on any other spec while the threat and tank options are shown', () => {
		expect(IncomingHps.showWhen(fakePlayer(true, false))).toBe(true);
		expect(IncomingHps.showWhen(fakePlayer(false, true))).toBe(true);
		expect(IncomingHps.showWhen(fakePlayer(false, false))).toBe(false);
	});
});

describe('splitOtherInputs', () => {
	const ownInput = { ...DistanceFromTarget, id: 'own-input' };

	it("gives the encounter a protection warrior's tank inputs and keeps the rest, each in the spec's order", () => {
		const tankInputs = [
			TankAssignment,
			InspirationUptime,
			IncomingHps,
			HealingCadence,
			HealingCadenceVariation,
			AbsorbFrac,
			BurstWindow,
			HpPercentForDefensives,
		];
		const { other, encounter } = splitOtherInputs([ownInput, InputDelay, ...tankInputs, InFrontOfTarget]);

		expect(other).toEqual([ownInput, InputDelay, InFrontOfTarget]);
		expect(encounter).toEqual(tankInputs);
	});

	it("gives the encounter a hunter's Tank Assignment alone", () => {
		const { other, encounter } = splitOtherInputs([InputDelay, ChannelClipDelay, DistanceFromTarget, ownInput, TankAssignment]);

		expect(other).toEqual([InputDelay, ChannelClipDelay, DistanceFromTarget, ownInput]);
		expect(encounter).toEqual([TankAssignment]);
	});
});
