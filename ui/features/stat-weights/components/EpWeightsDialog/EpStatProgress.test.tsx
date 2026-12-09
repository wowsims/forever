import { EpMetric } from '@generated/proto/api';
import { act, render, screen } from '@testing-library/react';
import { createRef } from 'react';
import { describe, expect, it } from 'vitest';

import { type EpStatProgressHandle, HandleEpStatProgress } from './EpStatProgress';

const lines = () => screen.getAllByTestId('ep-stat-progress-line').map(line => line.querySelector('[role="progressbar"]')!.getAttribute('aria-valuenow'));
const dropped = () => screen.queryAllByTestId('ep-dropped-metric').map(line => line.textContent);

const renderProgress = () => {
	const ref = createRef<EpStatProgressHandle>();
	render(<HandleEpStatProgress ref={ref} nameOf={unitStat => `stat ${unitStat}`} droppedText={metric => `metric ${metric}`} />);
	return (progress: number, { done = false, droppedMetrics = [] as EpMetric[] } = {}) =>
		act(() => ref.current!.setProgress([{ unitStat: 4, progress, done }], droppedMetrics));
};

describe('HandleEpStatProgress', () => {
	it('fills a row to the progress the run reports for its stat, and holds it where that falls', () => {
		const report = renderProgress();

		report(0);
		expect(lines()).toEqual(['0']);
		report(0.25);
		expect(lines()).toEqual(['0.25']);
		report(0.2);
		expect(lines()).toEqual(['0.25']);
		report(1, { done: true });
		expect(lines()).toEqual(['1']);
	});

	it('lists the metrics that have left the target while the run goes on', () => {
		const report = renderProgress();

		report(0.1);
		expect(dropped()).toEqual([]);
		report(0.2, { droppedMetrics: [EpMetric.EpMetricHps, EpMetric.EpMetricDps] });
		expect(dropped()).toEqual(['metric 1', 'metric 0']);
	});
});
