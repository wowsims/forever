import { ConnectedNumberField } from '@features/inputs/components/ConnectedTextField';
import { SimHostProvider } from '@sim/context/SimHostContext';
import { fakeHost } from '@testing/sim/fake_host';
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

const source = vi.hoisted(() => {
	const listeners = new Set<() => void>();
	return {
		subscribe: (onChange: () => void) => {
			listeners.add(onChange);
			return () => listeners.delete(onChange);
		},
		notify: () => listeners.forEach(listener => listener()),
		clear: () => listeners.clear(),
	};
});

vi.mock('@sim/state/subscriptions', async () => (await import('@testing/sim/subscriptions')).mockSubscriptions(source.subscribe));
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
	source.clear();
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

// The number only means something on a tank that has the aura ticked.
describe('RetributionAuraSpellPower', () => {
	const fakePlayer = (isTankSpec: boolean, retributionAura: boolean) =>
		({ getPlayerSpec: () => ({ isTankSpec }), getParty: () => ({ getBuffs: () => ({ retributionAura }) }) }) as any;

	it('shows only for a tank with the aura selected', () => {
		expect(RetributionAuraSpellPower.showWhen(fakePlayer(true, true))).toBe(true);
		expect(RetributionAuraSpellPower.showWhen(fakePlayer(true, false))).toBe(false);
		expect(RetributionAuraSpellPower.showWhen(fakePlayer(false, true))).toBe(false);
	});
});

// The same rule for Thorns, whose number lives on the player's own buffs next to the Thorns toggle.
describe('ThornsSpellPower', () => {
	const fakePlayer = (isTankSpec: boolean, thorns: boolean) => ({ getPlayerSpec: () => ({ isTankSpec }), getBuffs: () => ({ thorns }) }) as any;

	it('shows only for a tank with Thorns selected', () => {
		expect(ThornsSpellPower.showWhen(fakePlayer(true, true))).toBe(true);
		expect(ThornsSpellPower.showWhen(fakePlayer(true, false))).toBe(false);
		expect(ThornsSpellPower.showWhen(fakePlayer(false, true))).toBe(false);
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
