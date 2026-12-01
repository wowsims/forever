import { act, render, screen } from '@testing-library/react';
import { createRef } from 'react';
import { describe, expect, it } from 'vitest';

import { EpStatProgress, type EpStatProgressHandle, HandleEpStatProgress } from './EpStatProgress';

const rows = () => screen.getAllByTestId('ep-stat-progress-row');
const names = () => rows().map(row => row.querySelector('td')!.textContent);
const states = () => rows().map(row => row.getAttribute('data-state'));
const marks = () =>
	rows().map(row =>
		row.querySelector('[data-testid="ep-stat-progress-done"]')
			? 'done'
			: row.querySelector('[data-testid="ep-stat-progress-spinner"]')
				? 'spinner'
				: 'none',
	);
const lines = () => screen.getAllByTestId('ep-stat-progress-line').map(line => line.querySelector('[role="progressbar"]')!.getAttribute('aria-valuenow'));

describe('EpStatProgress', () => {
	it('shows a row per stat as a Batch step reads: a spinner while it runs, a mark once it is done, and its progress as a line', () => {
		render(
			<EpStatProgress
				rows={[
					{ name: 'Strength', done: true, progress: 1 },
					{ name: 'Hit', done: false, progress: 0.25 },
					{ name: 'Crit', done: false, progress: 0 },
				]}
			/>,
		);
		expect(names()).toEqual(['Strength', 'Hit', 'Crit']);
		expect(states()).toEqual(['done', 'running', 'running']);
		expect(marks()).toEqual(['done', 'spinner', 'spinner']);
		expect(lines()).toEqual(['1', '0.25', '0']);
	});

	it('shows nothing for a run that names no stat', () => {
		const { container } = render(<EpStatProgress rows={[]} />);
		expect(container.querySelector('[data-testid="ep-stat-progress"]')).toBeNull();
	});
});

describe('HandleEpStatProgress', () => {
	it('names each stat the run reports and follows the reports through its handle', () => {
		const ref = createRef<EpStatProgressHandle>();
		render(<HandleEpStatProgress ref={ref} nameOf={unitStat => `stat ${unitStat}`} />);
		expect(screen.queryByTestId('ep-stat-progress')).toBeNull();

		act(() => ref.current!.setStats([{ unitStat: 4, progress: 0, done: false }]));
		expect(names()).toEqual(['stat 4']);
		expect(marks()).toEqual(['spinner']);

		act(() => ref.current!.setStats([{ unitStat: 4, progress: 1, done: true }]));
		expect(marks()).toEqual(['done']);
	});

	it('fills a row to the progress the run reports for its stat, and holds it where that falls', () => {
		const ref = createRef<EpStatProgressHandle>();
		render(<HandleEpStatProgress ref={ref} nameOf={unitStat => `stat ${unitStat}`} />);
		const report = (progress: number, done = false) => act(() => ref.current!.setStats([{ unitStat: 4, progress, done }]));

		report(0);
		expect(lines()).toEqual(['0']);
		report(0.25);
		expect(lines()).toEqual(['0.25']);
		report(0.2);
		expect(lines()).toEqual(['0.25']);
		report(1, true);
		expect(lines()).toEqual(['1']);
	});
});
