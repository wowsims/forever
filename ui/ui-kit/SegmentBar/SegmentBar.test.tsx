import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { SegmentBar } from './SegmentBar';

describe('SegmentBar', () => {
	it('places each segment and tick at its percent of the bar', () => {
		render(
			<SegmentBar
				segments={[
					{ left: 65, width: 15, tone: 'warning' },
					{ left: 80, width: 20, tone: 'danger' },
				]}
				ticks={[
					{ left: 0, label: '0:00' },
					{ left: 100, label: '3:00' },
				]}
			/>,
		);

		const [bar, axis] = [...screen.getByTestId('segment-bar').children] as Array<HTMLElement>;
		expect([...bar.children].map(segment => [(segment as HTMLElement).style.left, (segment as HTMLElement).style.width])).toEqual([
			['65%', '15%'],
			['80%', '20%'],
		]);
		expect([...axis.children].map(tick => [tick.textContent, (tick as HTMLElement).style.left])).toEqual([
			['0:00', '0%'],
			['3:00', '100%'],
		]);
	});

	it('adds a row above the bar with the summary and a legend of the labelled segments only when given either', () => {
		const unlabelled = [{ left: 10, width: 5, tone: 'warning' as const }];
		const { rerender } = render(<SegmentBar segments={unlabelled} ticks={[]} />);
		const root = screen.getByTestId('segment-bar');
		expect(root.children).toHaveLength(2);

		rerender(<SegmentBar summary="3:00" segments={unlabelled} ticks={[]} />);
		expect(root.children).toHaveLength(3);
		expect(root.firstElementChild!.textContent).toBe('3:00');

		rerender(
			<SegmentBar
				summary="3:00"
				segments={[{ left: 65, width: 15, tone: 'warning', label: '35%' }, ...unlabelled, { left: 80, width: 20, tone: 'danger', label: '20%' }]}
				ticks={[]}
			/>,
		);
		const [summary, legend] = [...root.firstElementChild!.children];
		expect(summary.textContent).toBe('3:00');
		expect([...legend.children].map(entry => entry.textContent)).toEqual(['35%', '20%']);
	});
});
