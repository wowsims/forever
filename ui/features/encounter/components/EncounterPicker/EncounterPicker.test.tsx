import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { EncounterPickerView, type EncounterPickerViewProps } from './EncounterPicker';

const renderView = (props: Partial<EncounterPickerViewProps> = {}) =>
	render(
		<EncounterPickerView
			duration={<span>duration</span>}
			zone={<span>zone</span>}
			areaTypes={<span>area types</span>}
			targetInputs={<span>target inputs</span>}
			onAdvancedClick={() => {}}
			{...props}
		/>,
	);

describe('EncounterPickerView', () => {
	const parts = (element: Element) => [...element.children].map(child => child.getAttribute('data-testid') ?? child.textContent);
	const cells = (testId: string) => parts(screen.getByTestId(testId).lastElementChild!);

	it('heads the Timing and Targets & zone groups, puts the target inputs after them and Advanced last', () => {
		renderView();
		expect(parts(screen.getByTestId('encounter-picker-root'))).toEqual(['encounter-timing', 'encounter-targets-zone', 'target inputs', 'advanced-button']);
		expect(screen.getByRole('heading', { name: 'settings_tab.encounter.groups.timing' })).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'settings_tab.encounter.groups.targets_zone' })).toBeTruthy();
	});

	it('lays out each group in order, the preset above the grid, and leaves out the fields not given', () => {
		renderView({ execute: <span>execute</span>, preset: <span>preset</span>, allies: <span>allies</span> });
		expect(cells('encounter-timing')).toEqual(['duration', 'execute']);
		expect(parts(screen.getByTestId('encounter-targets-zone'))[1]).toBe('preset');
		expect(cells('encounter-targets-zone')).toEqual(['zone', 'area types', 'allies']);
	});

	it('reports the Advanced press', () => {
		const onAdvancedClick = vi.fn();
		const { getByTestId } = renderView({ onAdvancedClick });
		fireEvent.click(getByTestId('advanced-button'));
		expect(onAdvancedClick).toHaveBeenCalledTimes(1);
	});
});
