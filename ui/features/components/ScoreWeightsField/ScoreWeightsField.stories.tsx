import { ScoreWeights } from '@generated/proto/api';
import { DEFAULT_SCORE_WEIGHTS } from '@sim/settings/score_weights';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { expect, fn, userEvent, within } from 'storybook/test';

import { ScoreWeightsField } from './ScoreWeightsField';

const meta = {
	title: 'Features/Components/ScoreWeightsField',
	component: ScoreWeightsField,
	tags: ['autodocs'],
	args: { idPrefix: 'story-score', value: DEFAULT_SCORE_WEIGHTS, onChange: fn() },
	decorators: [
		Story => (
			<div className="w-64">
				<Story />
			</div>
		),
	],
	render: function Render(args) {
		const [value, setValue] = useState(args.value);
		return (
			<ScoreWeightsField
				{...args}
				value={value}
				onChange={weights => {
					setValue(weights);
					args.onChange(weights);
				}}
			/>
		);
	},
} satisfies Meta<typeof ScoreWeightsField>;

export default meta;
type Story = StoryObj<typeof meta>;

/** The numbers need not add up to 100: each metric's share of their sum reads under it. */
export const Default: Story = {
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		const tps = canvasElement.querySelector('#story-score-tps')!;
		await userEvent.clear(tps);
		await userEvent.type(tps, '25');
		await userEvent.tab();
		await expect(args.onChange).toHaveBeenLastCalledWith({ dps: 10, tps: 25, dtps: 10, tmi: 5 });
		await expect(canvas.getAllByTestId('score-weight-share').map(share => share.textContent)).toEqual(['20%', '50%', '20%', '10%']);
	},
};

export const Running: Story = { args: { disabled: true } };

/** Nothing counts, so no share adds up to anything and a run ends with an error. */
export const AllZero: Story = { args: { value: ScoreWeights.create() } };
