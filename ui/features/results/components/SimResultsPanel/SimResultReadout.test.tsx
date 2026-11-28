import { PrecisionMetric, Raid as RaidProto } from '@generated/proto/api';
import { Encounter as EncounterProto } from '@generated/proto/common';
import i18n from '@i18n/config';
import { SimResult } from '@sim/proto/sim_result';
import { createSimStore } from '@sim/state/sim_store';
import { renderWithHost } from '@testing/react';
import { makeSimRun } from '@testing/storybook/fixtures/results';
import { act, screen } from '@testing-library/react';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { SimResultsManager } from '../../model/results_manager';
import { ResultsPanelStore } from './results_panel_store';
import { SimResultReadout } from './SimResultReadout';

const finished = async (errorPct: number, targetErrorPct?: number) => {
	const store = createSimStore();
	const sim = {
		store,
		raid: { toProto: () => RaidProto.create() },
		encounter: { toProto: () => EncounterProto.create() },
		getShowDamageMetrics: () => true,
		getShowThreatMetrics: () => false,
		getShowHealingMetrics: () => false,
	};
	const { request, result } = makeSimRun();
	if (targetErrorPct !== undefined) request.simOptions!.precision = { targetErrorPct, metric: PrecisionMetric.PrecisionMetricDps };
	result.errorPct = errorPct;
	result.iterationsDone = 8400;
	const results = new SimResultsManager(sim as never);
	results.setSimResult(await SimResult.makeNew(request, result));
	const panel = new ResultsPanelStore();
	renderWithHost(<SimResultReadout panel={panel} results={results} />, { sim });
	act(() => panel.showResult());
};

describe('SimResultReadout', () => {
	beforeAll(() => i18n.addResourceBundle('en', 'translation', english, true, true));
	afterAll(() => i18n.removeResourceBundle('en', 'translation'));

	it('reads out the iterations and the ± a Target ± run reached', async () => {
		await finished(0.1987, 0.2);

		expect(screen.getByTestId('sim-result-readout-precision').textContent).toBe('±0.20% · 8,400 iterations');
	});

	it('marks a Target ± run the cap ended above its target', async () => {
		await finished(0.35, 0.2);

		expect(screen.getByTestId('sim-result-readout-precision').textContent).toBe('±0.35% · cap reached · 8,400 iterations');
	});

	it('reads out a Target ± run with no spread', async () => {
		await finished(0, 0.2);

		expect(screen.getByTestId('sim-result-readout-precision').textContent).toBe('±0.00% · 8,400 iterations');
	});

	it('reads out neither for a fixed count', async () => {
		await finished(0);

		expect(screen.getByTestId('sim-result-readout-metric')).toBeTruthy();
		expect(screen.queryByTestId('sim-result-readout-precision')).toBeNull();
	});
});
