import { PrecisionMetric } from '@generated/proto/api';
import type { BulkRankedResult } from '@sim/bulk/types';
import { DEFAULT_SCORE_SLIDER } from '@sim/settings/score_weights';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { dropsMetrics, dropsOtherMetric } from '@testing/storybook/fixtures/bulk-drops';

import { BulkNobodyDiedNote, type BulkNobodyDiedNoteProps } from './BulkNobodyDiedNote';

const row = (deaths: number) => ({ dpsMetrics: dropsMetrics(deaths) }) as BulkRankedResult;
const scored = { dpsMetrics: dropsMetrics(1000), otherMetrics: [dropsOtherMetric(PrecisionMetric.PrecisionMetricChanceOfDeath, 0)] } as BulkRankedResult;

const ranked = (deaths: readonly number[]): BulkNobodyDiedNoteProps['results'] => ({
	metric: PrecisionMetric.PrecisionMetricChanceOfDeath,
	originalGearResults: row(0),
	chains: [deaths.map(row)],
});

const meta = {
	title: 'Features/Bulk/BulkNobodyDiedNote',
	component: BulkNobodyDiedNote,
	tags: ['autodocs'],
	args: { results: ranked([0, 0]) },
	argTypes: { results: { control: false } },
} satisfies Meta<typeof BulkNobodyDiedNote>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

/** On the slider's Score: survival adds nothing, so damage alone decides. */
export const Score: Story = {
	args: {
		results: {
			metric: PrecisionMetric.PrecisionMetricScore,
			score: { weights: DEFAULT_SCORE_SLIDER, targetErrorPct: 0 },
			originalGearResults: scored,
			chains: [[scored]],
		},
	},
};

/** Somebody died with one of the sets, so the order means something and nothing shows. */
export const SomeDeaths: Story = { args: { results: ranked([0, 0.3]) } };
