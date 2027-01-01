import { ScoreWeights } from '@generated/proto/api';
import { DEFAULT_SCORE_WEIGHTS } from '@sim/settings/score_weights';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { makeSimResult } from '@testing/storybook/fixtures/results';
import { fn } from 'storybook/test';

import { ReferenceScore, type ReferenceScoreProps } from './ReferenceScore';

const loadRuns = async () => ({ current: await makeSimResult({ dpsScale: 1.03 }), reference: await makeSimResult() });

const meta = {
	title: 'Features/Results/ReferenceScore',
	component: ReferenceScore,
	tags: ['autodocs'],
	loaders: [loadRuns],
	args: { weights: DEFAULT_SCORE_WEIGHTS, onWeightsChange: fn() } as unknown as ReferenceScoreProps,
	render: (args, { loaded }) => (
		<div className="w-64">
			<ReferenceScore {...args} {...(loaded as Pick<ReferenceScoreProps, 'current' | 'reference'>)} />
		</div>
	),
} satisfies Meta<typeof ReferenceScore>;

export default meta;
type Story = StoryObj<typeof meta>;

/** A run that deals more damage and threat than the reference. */
export const Default: Story = { args: { weights: ScoreWeights.create({ dps: 1, tps: 3 }) } };

/** A metric of the mix averages 0 in the reference, so there is no Score to show. The cog still opens the mix. */
export const Unscored: Story = { args: { weights: ScoreWeights.create({ tmi: 1 }) } };
