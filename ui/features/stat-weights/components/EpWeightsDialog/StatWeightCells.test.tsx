import { EpMetric } from '@generated/proto/api';
import { makeStatWeightsResult, STAT_WEIGHT_STATS } from '@testing/storybook/fixtures/stat-weights';
import { render } from '@testing-library/react';
import { Table, TableRow } from '@ui-kit/Table';
import { describe, expect, it } from 'vitest';

import { epValueOf } from '../../model/ep_result';
import { StatWeightCells, type StatWeightCellsProps } from './StatWeightCells';

const [, AGILITY, , CRIT] = STAT_WEIGHT_STATS;
const valueOf = (stat = AGILITY) => epValueOf(makeStatWeightsResult(), EpMetric.EpMetricDps, stat);

const cells = (props: Partial<StatWeightCellsProps>) => (
	<Table>
		<tbody>
			<TableRow>
				<StatWeightCells stat={AGILITY} value={valueOf()} epRatio={1} epDelta={0} cellClassName="" {...props} />
			</TableRow>
		</tbody>
	</Table>
);

const cell = (container: HTMLElement, type: 'weight' | 'ep') => container.querySelector(`[data-column-type="${type}"]`)!;
const epValue = (container: HTMLElement) => cell(container, 'ep').querySelector('[data-testid="results-avg"]')!;

describe('StatWeightCells', () => {
	it('shows the weight and the EP, signing the EP against the current weight', () => {
		const { container, rerender } = render(cells({ epDelta: 0.3 }));
		expect(cell(container, 'weight').querySelector('[data-testid="results-avg"]')!.textContent).toBe('1.90');
		expect(epValue(container).getAttribute('data-sign')).toBe('positive');

		rerender(cells({ epDelta: 0.001 }));
		expect(epValue(container).hasAttribute('data-sign')).toBe(false);
	});

	it('shows the ± the sim computed, per 1% for a rating with a percent', () => {
		const { container, rerender } = render(cells({ value: { weight: 2, weightCi: 0.12, ep: 1, epCi: 0.06 } }));
		expect([cell(container, 'weight').textContent, cell(container, 'ep').textContent]).toEqual(['2.00 (0.12)', '1.00 (0.06)']);

		rerender(cells({ stat: CRIT, value: { weight: 2, weightCi: 0.12, ep: 1, epCi: 0.06 } }));
		expect([cell(container, 'weight').textContent, cell(container, 'ep').textContent]).toEqual(['28.00 (1.68)', '14.00 (0.84)']);
	});

	it('marks both cells unused when the metric has no EP ratio, and leaves them unsigned', () => {
		const { container } = render(cells({ epRatio: 0, epDelta: 1 }));
		expect([cell(container, 'weight'), cell(container, 'ep')].map(entry => entry.hasAttribute('data-unused'))).toEqual([true, true]);
		expect(epValue(container).hasAttribute('data-sign')).toBe(false);
	});
});
