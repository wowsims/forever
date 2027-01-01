import { PrecisionMetric } from '@generated/proto/api';
import type { Meta, StoryObj } from '@storybook/react-vite';

import type { BulkScoreRowMetrics } from '../../model/results/score';
import { BulkScoreMetrics } from './BulkScoreMetrics';

const metric = (values: Omit<BulkScoreRowMetrics, 'avg' | 'significance' | 'aboveTarget'> & { aboveTarget?: boolean }): BulkScoreRowMetrics => ({
	avg: values.baselineAvg + values.diff,
	significance: { z: 6.2, isDiff: true },
	aboveTarget: false,
	...values,
});

const meta = {
	title: 'Features/Bulk/BulkScoreMetrics',
	component: BulkScoreMetrics,
	tags: ['autodocs'],
	args: {
		metrics: [
			metric({
				key: 'dps',
				metric: PrecisionMetric.PrecisionMetricDps,
				baselineAvg: 551.3,
				diff: 7.6,
				plusMinus: 0.31,
				spread: 23,
				share: 0.1,
				points: 1.4,
			}),
			metric({
				key: 'tps',
				metric: PrecisionMetric.PrecisionMetricTps,
				baselineAvg: 1717.2,
				diff: 22,
				plusMinus: 0.93,
				spread: 68,
				share: 0.75,
				points: 9.6,
			}),
			metric({
				key: 'dtps',
				metric: PrecisionMetric.PrecisionMetricDtps,
				baselineAvg: 538.4,
				diff: 12.5,
				plusMinus: 0.68,
				spread: 49,
				share: 0.1,
				points: -2.3,
				aboveTarget: true,
			}),
			metric({
				key: 'tmi',
				metric: PrecisionMetric.PrecisionMetricTmi,
				baselineAvg: 22,
				diff: 1.3,
				plusMinus: 0.045,
				spread: 3.24,
				share: 0.05,
				points: -3,
				aboveTarget: true,
			}),
		],
		significance: 'Difference is significantly different (Z = 17.100).',
	},
	argTypes: { metrics: { control: 'object' } },
	decorators: [
		Story => (
			<div className="w-80">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof BulkScoreMetrics>;

export default meta;
type Story = StoryObj<typeof meta>;

/** More threat outweighs more damage taken. DTPS and TMI are looser than the run's target on their own, which the Score meets. */
export const Default: Story = {};

/** The current gear's row. */
export const CurrentGear: Story = { args: { isBase: true } };

/** Outdated results. */
export const NoColor: Story = { args: { noColor: true } };

/** TMI counts for nothing in the mix, so it has no colour and no points. */
export const Unweighted: Story = {
	args: {
		metrics: meta.args.metrics.map(entry => (entry.key === 'tmi' ? { ...entry, share: 0, points: 0, aboveTarget: false } : entry)),
	},
};
