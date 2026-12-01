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

		act(() => ref.current!.setStats([{ unitStat: 4, epCi: 0, done: false }], 0.05));
		expect(names()).toEqual(['stat 4']);
		expect(marks()).toEqual(['spinner']);

		act(() => ref.current!.setStats([{ unitStat: 4, epCi: 0.04, done: true }], 0.05));
		expect(marks()).toEqual(['done']);
	});

	// A ± falls with the square root of the count, so at twice the target a stat has a quarter of its iterations.
	it('fills a row by the share of its iterations the stat has run, holds it where its ± rises, and fills it once done', () => {
		const ref = createRef<EpStatProgressHandle>();
		render(<HandleEpStatProgress ref={ref} nameOf={unitStat => `stat ${unitStat}`} />);
		const report = (epCi: number, done = false) => act(() => ref.current!.setStats([{ unitStat: 4, epCi, done }], 0.05));

		report(0);
		expect(lines()).toEqual(['0']);
		report(0.1);
		expect(lines()).toEqual(['0.25']);
		report(0.2);
		expect(lines()).toEqual(['0.25']);
		report(0.01);
		expect(lines()).toEqual(['1']);
		report(0.2, true);
		expect(lines()).toEqual(['1']);
	});
});
