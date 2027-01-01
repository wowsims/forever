import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { Slider, type SliderProps } from './Slider';

const mount = (props: Partial<SliderProps> = {}) => {
	const onChange = vi.fn();
	render(<Slider value={40} step={5} onChange={onChange} aria-label="Balance" {...props} />);
	return { onChange, control: screen.getByRole('slider', { name: 'Balance' }) };
};

describe('Slider', () => {
	it('shows the value it is given and reports the next step on an arrow key', () => {
		const { onChange, control } = mount();

		expect(control.getAttribute('aria-valuenow')).toBe('40');
		fireEvent.keyDown(control, { key: 'ArrowRight' });
		expect(onChange).toHaveBeenCalledWith(45);
		expect(control.getAttribute('aria-valuenow')).toBe('40');
	});

	it('reads out the text it is given for its value', () => {
		expect(mount({ valueText: 'Survival 60%' }).control.getAttribute('aria-valuetext')).toBe('Survival 60%');
	});

	it('takes no input while disabled', () => {
		expect((mount({ disabled: true }).control as HTMLInputElement).disabled).toBe(true);
	});
});
