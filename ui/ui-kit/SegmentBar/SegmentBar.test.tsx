import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { SegmentBar } from './SegmentBar';

describe('SegmentBar', () => {
	it('places each segment and tick at its percent of the bar', () => {
		render(
			<SegmentBar
				label="All targets"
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

		const [label, bar, , axis] = [...screen.getByTestId('segment-bar').firstElementChild!.children] as Array<HTMLElement>;
		expect(label.textContent).toBe('All targets');
		expect([...bar.children].map(segment => [(segment as HTMLElement).style.left, (segment as HTMLElement).style.width])).toEqual([
			['65%', '15%'],
			['80%', '20%'],
		]);
		expect([...axis.children].map(tick => [tick.textContent, (tick as HTMLElement).style.left])).toEqual([
			['0:00', '0%'],
			['3:00', '100%'],
		]);
	});

	it('adds a legend below the bar only when given entries', () => {
		const { rerender } = render(<SegmentBar label="All targets" segments={[]} ticks={[]} />);
		const root = screen.getByTestId('segment-bar');
		expect(root.children).toHaveLength(1);

		rerender(
			<SegmentBar
				label="All targets"
				segments={[]}
				ticks={[]}
				legend={[
					{ tone: 'warning', label: 'Below 35%' },
					{ tone: 'danger', label: 'Below 20%' },
				]}
			/>,
		);
		expect(root.children).toHaveLength(2);
		expect([...root.children[1].children].map(entry => entry.textContent)).toEqual(['Below 35%', 'Below 20%']);
	});
});
