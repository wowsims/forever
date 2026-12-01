import i18n from '@i18n/config';
import { act, render, screen } from '@testing-library/react';
import { createRef } from 'react';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { EpStatProgress, type EpStatProgressHandle, HandleEpStatProgress } from './EpStatProgress';

const cells = () => screen.getAllByTestId('ep-stat-progress-row').map(row => [...row.querySelectorAll('td')].map(cell => cell.textContent));
const states = () => screen.getAllByTestId('ep-stat-progress-row').map(row => row.getAttribute('data-state'));

describe('EpStatProgress', () => {
	beforeAll(() => i18n.addResourceBundle('en', 'translation', english, true, true));
	afterAll(() => i18n.removeResourceBundle('en', 'translation'));

	it('shows a row per stat: its ± at one decimal more than the target while it runs, nothing before it has one, and a mark once it is done', () => {
		render(
			<EpStatProgress
				target={0.05}
				rows={[
					{ name: 'Strength', epCi: 0.0312, done: true },
					{ name: 'Hit', epCi: 0.0541, done: false },
					{ name: 'Crit', epCi: 0, done: false },
				]}
			/>,
		);
		expect(cells()).toEqual([
			['Strength', ''],
			['Hit', '±0.054'],
			['Crit', ''],
		]);
		expect(states()).toEqual(['done', 'running', 'running']);
		const [done, , pending] = screen.getAllByTestId('ep-stat-progress-row');
		expect(done.querySelector('[data-testid="ep-stat-progress-done"]')).not.toBeNull();
		expect(pending.querySelector('[data-testid="ep-stat-progress-pending"]')).not.toBeNull();
	});

	it('shows nothing for a run that names no stat', () => {
		const { container } = render(<EpStatProgress target={0} rows={[]} />);
		expect(container.querySelector('[data-testid="ep-stat-progress"]')).toBeNull();
	});
});

describe('HandleEpStatProgress', () => {
	it('names each stat the run reports and follows the reports through its handle', () => {
		const ref = createRef<EpStatProgressHandle>();
		render(<HandleEpStatProgress ref={ref} nameOf={unitStat => `stat ${unitStat}`} />);
		expect(screen.queryByTestId('ep-stat-progress')).toBeNull();

		act(() => ref.current!.setStats([{ unitStat: 4, epCi: 0, done: false }], 0.05));
		expect(cells()).toEqual([['stat 4', '']]);

		act(() => ref.current!.setStats([{ unitStat: 4, epCi: 0.04, done: true }], 0.05));
		expect(states()).toEqual(['done']);
	});
});
