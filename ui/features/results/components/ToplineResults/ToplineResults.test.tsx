import { PlayerSpecs } from '@sim/player/specs/index';
import { createSimStore, patchSlice } from '@sim/state/sim_store';
import { renderWithHost } from '@testing/react';
import { mockSubscriptions } from '@testing/sim/subscriptions';
import { act } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import type { SimResultData } from '../../model/result_data';
import { ToplineResults } from './ToplineResults';

vi.mock('@sim/state/subscriptions', async () => mockSubscriptions());

let result: SimResultData | null = null;

vi.mock('../../hooks/useSimResult', () => ({ useSimResult: () => result }));

const dist = (avg: number, stdev = 0) => ({ avg, stdev });

const resultFor = (spec: unknown) =>
	({
		result: {
			iterations: 100,
			getRaidIndexedPlayers: () => [
				{
					spec,
					unitIndex: 0,
					getTargetIndex: () => null,
					dps: dist(1000, 10),
					tps: dist(500),
					dtps: dist(50),
					tmi: dist(2),
					hps: dist(20),
					tto: dist(30),
					chanceOfDeath: dist(1),
					secondsOomAvg: 4,
					actionsPerMinute: () => 42,
				},
			],
			getRaidIndexedActionMetrics: () => [],
			getTargets: () => [],
			result: { avgIterationDuration: 300 },
			encounterMetrics: { durationSeconds: 300 },
		},
		filter: {},
	}) as never;

const store = createSimStore();

const mount = () =>
	renderWithHost(<ToplineResults />, {
		sim: { store, getShowDamageMetrics: () => true, getShowThreatMetrics: () => true, getShowHealingMetrics: () => true } as never,
	});

describe('ToplineResults', () => {
	it('renders the topline metrics once a result arrives', () => {
		result = resultFor(PlayerSpecs.Mage);
		const { container } = mount();

		expect([...container.querySelectorAll('[data-testid="topline-metric"]')].map(unit => unit.getAttribute('data-metric'))).toEqual([
			'dps',
			'tps',
			'apm',
			'dtps',
			'tmi',
			'cod',
			'tto',
			'hps',
			'oom',
		]);
	});

	it('shows each metric’s σ with power tools alone', () => {
		result = resultFor(PlayerSpecs.Mage);
		const { container } = mount();
		const spreads = () => [...container.querySelectorAll('[data-testid="result-spread"]')].map(spread => spread.textContent);
		expect(spreads()).toEqual([]);

		act(() => patchSlice(store, 'ui', { showPowerTools: true }));
		expect(spreads()).toEqual(['σ 10']);
	});
});
