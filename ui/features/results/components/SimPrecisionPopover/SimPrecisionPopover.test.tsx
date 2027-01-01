import { loadStoredBulkRankingMetrics } from '@sim/settings/bulk_settings';
import { Sim } from '@sim/sim';
import { renderWithHost } from '@testing/react';
import { makePrecisionPlayer, makePrecisionSim } from '@testing/sim/precision_sim';
import { fireEvent, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { SimPrecisionPopover } from './SimPrecisionPopover';

const tracked = vi.hoisted(() => vi.fn());
vi.mock('../../../../tracking/utils', () => ({ trackEvent: tracked }));

const mount = (settings: Parameters<typeof makePrecisionSim>[0], tank = false) => {
	const sim = makePrecisionSim(settings);
	const player = makePrecisionPlayer(sim, tank);
	renderWithHost(<SimPrecisionPopover />, { sim, player });
	return Object.assign(sim, { player });
};

const field = (label: string) => screen.getByLabelText<HTMLInputElement>(label);
const enter = (label: string, value: string) => fireEvent.change(field(label), { target: { value } });
const presets = () => screen.getAllByTestId('sim-precision-preset').map(button => [button.textContent, button.getAttribute('aria-pressed')]);

describe('SimPrecisionPopover', () => {
	it('in Target ± shows the target in percent and Max, and writes them', () => {
		const sim = mount({ precisionMode: 'target', target: 0.2, maxIterationMultiplier: 0 });

		expect(field('sidebar.precision.target').value).toBe('0.20');
		expect(screen.queryByTestId('sim-precision-preset')).toBeNull();
		enter('sidebar.precision.target', '0.5');
		enter('common.precision.max_multiplier', '4');

		expect([sim.getPrecisionTarget(), sim.getMaxIterationMultiplier()]).toEqual([0.5, 4]);
	});

	it('keeps the target when the field is cleared', () => {
		const sim = mount({ precisionMode: 'target', target: 0.3 });

		enter('sidebar.precision.target', '');

		expect(sim.getPrecisionTarget()).toBe(0.3);
	});

	it('in Iterations shows the count with the 12.5k and 25k presets, and writes the count', () => {
		const sim = mount({ precisionMode: 'iterations', iterations: Sim.DEFAULT_ITERATIONS });

		expect(field('common.precision.iterations').value).toBe(String(Sim.DEFAULT_ITERATIONS));
		expect(presets()).toEqual([
			['12.5K', 'true'],
			['25K', 'false'],
		]);
		fireEvent.click(screen.getAllByTestId('sim-precision-preset')[1]);
		expect(sim.getIterations()).toBe(2 * Sim.DEFAULT_ITERATIONS);
		expect(tracked).toHaveBeenLastCalledWith(expect.objectContaining({ category: 'iterations', value: 2 * Sim.DEFAULT_ITERATIONS }));

		enter('common.precision.iterations', '3000');
		expect(sim.getIterations()).toBe(3000);
		expect(presets().map(([, pressed]) => pressed)).toEqual(['false', 'false']);

		enter('common.precision.iterations', '');
		expect(sim.getIterations()).toBe(3000);
	});

	it('switches the mode', () => {
		const sim = mount({ precisionMode: 'target' });

		fireEvent.click(screen.getByRole('button', { name: 'common.precision.mode_iterations' }));

		expect(sim.getPrecisionMode()).toBe('iterations');
		expect(field('common.precision.iterations')).toBeTruthy();
	});

	it('offers a tank a Score, stores it with its default mix, and says what the target follows', () => {
		const { player } = mount({ precisionMode: 'target' }, true);
		const note = () => screen.getByTestId('single-score-setting').textContent;
		expect(screen.queryByTestId('score-mix-field')).toBeNull();
		expect(note()).toContain('sidebar.score_mix.note.off_target');

		fireEvent.click(screen.getByRole('checkbox'));
		expect(note()).toContain('sidebar.score_mix.note.on_target');
		fireEvent.click(screen.getByText('sidebar.score_mix.custom'));
		enter('sidebar.results.metrics.cod.label', '30');

		expect(loadStoredBulkRankingMetrics(player)).toMatchObject({
			singleScore: true,
			scoreCustom: true,
			scoreWeights: { dps: 10, tps: 70, dtps: 10, tmi: 5, chanceOfDeath: 30 },
		});
		expect(tracked).toHaveBeenLastCalledWith(expect.objectContaining({ category: 'single_score', value: 'true' }));
	});

	it('offers no Score to a spec that does not tank', () => {
		mount({ precisionMode: 'target' });

		expect(screen.queryByTestId('single-score-setting')).toBeNull();
	});
});
