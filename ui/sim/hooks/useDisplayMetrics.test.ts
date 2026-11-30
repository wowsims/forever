import { Spec } from '@generated/proto/common';
import { act, renderHook } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import type { Raid } from '../raid/raid';
import type { Sim } from '../sim';
import { createSimStore, patchSlice, type SimStore } from '../state/sim_store';
import { useDisplayMetrics } from './useDisplayMetrics';

const fakeSim = (store: SimStore, specID: Spec) => {
	const ui = () => store.getState().ui;
	const isTankSpec = [Spec.SpecFeralBearDruid, Spec.SpecProtectionPaladin, Spec.SpecProtectionWarrior].includes(specID);
	const raid = { getPlayer: () => ({ playerSpec: { specID, isTankSpec } }) } as unknown as Raid;
	return {
		store,
		raid,
		getShowDamageMetrics: () => ui().showDamageMetrics,
		getShowThreatMetrics: () => ui().showThreatMetrics,
		getShowHealingMetrics: () => ui().showHealingMetrics,
	} as unknown as Sim;
};

describe('useDisplayMetrics', () => {
	it('follows showThreatMetrics on a tank spec, with no write to showHealingMetrics', () => {
		const store = createSimStore();
		const sim = fakeSim(store, Spec.SpecProtectionWarrior);
		const { result } = renderHook(() => useDisplayMetrics(sim));

		expect(result.current.healing).toBe(false);

		act(() => patchSlice(store, 'ui', { showThreatMetrics: true }));

		expect(result.current.healing).toBe(true);
		expect(store.getState().ui.showHealingMetrics).toBe(false);
	});

	it('keeps healing hidden with threat on a spec that does not tank', () => {
		const store = createSimStore();
		const sim = fakeSim(store, Spec.SpecDpsWarrior);
		const { result } = renderHook(() => useDisplayMetrics(sim));

		act(() => patchSlice(store, 'ui', { showThreatMetrics: true }));

		expect(result.current.threat).toBe(true);
		expect(result.current.healing).toBe(false);
	});
});
