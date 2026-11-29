import { patchSlice } from '@sim/state/sim_store';
import { renderWithHost } from '@testing/react';
import { makePrecisionSim } from '@testing/sim/precision_sim';
import { act, fireEvent } from '@testing-library/react';
import { SidebarDisabledContext } from '@ui-kit/SidebarActionButton';
import { describe, expect, it, vi } from 'vitest';

import { SimulateAction } from './SimulateAction';

const tracked = vi.hoisted(() => vi.fn());
vi.mock('../../../tracking/utils', () => ({ trackEvent: tracked }));

const setup = ({ sidebarDisabled = false, powerTools = true } = {}) => {
	let finishRun = () => {};
	const runIndividualSim = vi.fn(() => new Promise<void>(resolve => (finishRun = resolve)));
	const abort = vi.fn(async () => {});
	const sim = makePrecisionSim({ precisionMode: 'target' });
	patchSlice(sim.store, 'ui', { showPowerTools: powerTools });
	const view = renderWithHost(
		<SidebarDisabledContext value={sidebarDisabled}>
			<SimulateAction />
		</SidebarDisabledContext>,
		{
			sim: Object.assign(sim, { runs: { isRunning: () => false, abort } }),
			resultsViewer: { addAbortButton: () => {}, removeAbortButton: () => {}, setProgress: () => {}, hideAll: () => {} },
			runIndividualSim,
		},
	);
	return { view, runIndividualSim, abort, finishRun: () => act(async () => finishRun()) };
};

const cog = (view: ReturnType<typeof renderWithHost>) => view.getByRole('button', { name: 'sidebar.precision.settings' }) as HTMLButtonElement;

describe('SimulateAction', () => {
	it('puts Simulate and the precision cog in one group, and the cog opens the precision settings', () => {
		const { view } = setup();

		const group = view.getByTestId('sim-simulate-group');
		expect(group.contains(view.getByTestId('dps-action'))).toBe(true);
		expect(group.contains(cog(view))).toBe(true);
		expect(view.queryByLabelText('sidebar.precision.target')).toBeNull();

		fireEvent.click(cog(view));

		expect(view.getByLabelText('sidebar.precision.target')).toBeTruthy();
	});

	it('has no cog without power tools, and still simulates', () => {
		const { view, runIndividualSim } = setup({ powerTools: false });

		expect(view.queryByRole('button', { name: 'sidebar.precision.settings' })).toBeNull();

		fireEvent.click(view.getByTestId('dps-action'));

		expect(runIndividualSim).toHaveBeenCalledTimes(1);
	});

	it('turns into Stop while its run is in flight, with the cog off, and back once the run settles', async () => {
		const { view, runIndividualSim, finishRun } = setup();

		fireEvent.click(view.getByTestId('dps-action'));

		expect(runIndividualSim).toHaveBeenCalledTimes(1);
		expect(view.queryByTestId('dps-action')).toBeNull();
		expect(view.getByTestId('sim-stop-action').textContent).toContain('sidebar.results.stop');
		expect(view.getByTestId('sim-stop-action').getAttribute('data-variant')).toBe('cancel');
		expect(view.getByTestId('sim-simulate-group').contains(view.getByTestId('sim-stop-action'))).toBe(true);
		expect(cog(view).disabled).toBe(true);

		await finishRun();
		expect(view.getByTestId('dps-action')).not.toBeNull();
		expect(cog(view).disabled).toBe(false);
	});

	it('turns the cog off with the sidebar', () => {
		const { view } = setup({ sidebarDisabled: true });

		expect(cog(view).disabled).toBe(true);
	});

	it('reports a Target ± run with its target', () => {
		const { view } = setup();

		fireEvent.click(view.getByTestId('dps-action'));

		expect(tracked).toHaveBeenLastCalledWith(expect.objectContaining({ label: 'simulate_target', value: 0.2 }));
	});

	it('disables and relabels Stop before it asks the run to abort', async () => {
		const { view, abort } = setup();
		fireEvent.click(view.getByTestId('dps-action'));
		const seen: Array<{ label: string; disabled: boolean }> = [];
		abort.mockImplementation(async () => {
			const button = view.getByTestId('sim-stop-action') as HTMLButtonElement;
			seen.push({ label: button.textContent!.trim(), disabled: button.disabled });
		});

		await act(async () => fireEvent.click(view.getByTestId('sim-stop-action')));

		expect(seen).toEqual([{ label: 'sidebar.results.stopping', disabled: true }]);
	});
});
