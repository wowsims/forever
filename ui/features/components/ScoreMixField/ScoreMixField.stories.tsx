import { ScoreWeights } from '@generated/proto/api';
import { DEFAULT_SCORE_SLIDER, DEFAULT_SCORE_WEIGHTS } from '@sim/settings/score_weights';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { expect, fn, userEvent, within } from 'storybook/test';

import { ScoreMixFieldView } from './ScoreMixField';

const meta = {
	title: 'Features/Components/ScoreMixField',
	component: ScoreMixFieldView,
	tags: ['autodocs'],
	args: { idPrefix: 'story-score', value: DEFAULT_SCORE_SLIDER, custom: false, choice: false, onCustomChange: fn(), onChange: fn() },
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
			<ScoreMixFieldView
				{...args}
				value={value}
				onChange={weights => {
					setValue(weights);
					args.onChange(weights);
				}}
			/>
		);
	},
} satisfies Meta<typeof ScoreMixFieldView>;

export default meta;
type Story = StoryObj<typeof meta>;

/** Without power tools: fewer deaths on the left, more damage on the right. */
export const Default: Story = {
	play: async ({ canvasElement, args }) => {
		within(canvasElement).getByRole('slider').focus();
		await userEvent.keyboard('{ArrowLeft}');
		await expect(args.onChange).toHaveBeenLastCalledWith(ScoreWeights.create({ dps: 35, chanceOfDeath: 65 }));
	},
};

/** The switch opens a number per metric. */
export const PowerToolsSlider: Story = { args: { choice: true } };

/** The numbers need not add up to 100: each metric's share of their sum reads under it. */
export const PowerToolsCustom: Story = {
	args: { choice: true, custom: true, value: DEFAULT_SCORE_WEIGHTS },
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		const tps = canvasElement.querySelector('#story-score-tps')!;
		await userEvent.clear(tps);
		await userEvent.type(tps, '20');
		await userEvent.tab();
		await expect(args.onChange).toHaveBeenLastCalledWith({ dps: 10, tps: 20, dtps: 10, tmi: 5, chanceOfDeath: 5 });
		await expect(canvas.getAllByTestId('score-weight-share').map(share => share.textContent)).toEqual(['20%', '40%', '20%', '10%', '10%']);
	},
};

export const Running: Story = { args: { choice: true, disabled: true } };

/** Nothing counts, so no share adds up to anything and a run ends with an error. */
export const AllZero: Story = { args: { choice: true, custom: true, value: ScoreWeights.create() } };
