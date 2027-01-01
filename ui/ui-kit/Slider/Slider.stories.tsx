import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { expect, fn, userEvent, within } from 'storybook/test';

import { Slider, type SliderProps } from './Slider';

const StatefulSlider = ({ value: initial, onChange, ...props }: SliderProps) => {
	const [value, setValue] = useState(initial);
	return (
		<Slider
			{...props}
			value={value}
			onChange={next => {
				setValue(next);
				onChange(next);
			}}
		/>
	);
};

const meta = {
	title: 'Kit/Slider',
	component: Slider,
	tags: ['autodocs'],
	args: { value: 40, step: 5, onChange: fn(), 'aria-label': 'Balance' },
	decorators: [
		Story => (
			<div className="w-64">
				<Story />
			</div>
		),
	],
	render: args => <StatefulSlider {...args} />,
} satisfies Meta<typeof Slider>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
	play: async ({ args, canvasElement }) => {
		const control = within(canvasElement).getByRole('slider', { name: 'Balance' });
		control.focus();
		await userEvent.keyboard('{ArrowRight}');
		await expect(args.onChange).toHaveBeenCalledWith(45);
		await expect(control).toHaveAttribute('aria-valuenow', '45');
	},
};

export const Ends: Story = {
	render: args => (
		<div className="flex flex-col gap-2">
			<StatefulSlider {...args} value={0} />
			<StatefulSlider {...args} value={100} />
		</div>
	),
};

export const Disabled: Story = { args: { disabled: true } };
