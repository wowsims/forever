import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, fn, userEvent, within } from 'storybook/test';

import { DropsMetricFieldView } from './DropsMetricField';

const meta = {
	title: 'Features/Bulk/BulkSettings/DropsMetricField',
	component: DropsMetricFieldView,
	tags: ['autodocs'],
	args: { options: ['dps', 'tps', 'dtps', 'tmi'], value: 'dps', disabled: false, onChange: fn() },
} satisfies Meta<typeof DropsMetricFieldView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

/** A healing spec with healing and threat metrics shown is offered all five, and a press reports the metric. */
export const Healer: Story = {
	args: { options: ['dps', 'hps', 'tps', 'dtps', 'tmi'], value: 'tps' },
	play: async ({ canvasElement, args }) => {
		const buttons = within(within(canvasElement).getByTestId('drops-metric')).getAllByRole('button');
		await expect(buttons.map(button => button.getAttribute('aria-pressed'))).toEqual(['false', 'false', 'true', 'false', 'false']);
		await userEvent.click(buttons[3]);
		await expect(args.onChange).toHaveBeenCalledWith('dtps');
	},
};

export const Running: Story = { args: { disabled: true } };
