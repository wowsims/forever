import { PrecisionMetric } from '@generated/proto/api';
import type { Meta, StoryObj } from '@storybook/react-vite';

import type { BulkScoreRowMetrics } from '../../model/results/score';
import { BulkScoreMetrics } from './BulkScoreMetrics';

const metric = (values: Omit<BulkScoreRowMetrics, 'avg' | 'significance' | 'proven' | 'aboveTarget'> & { aboveTarget?: boolean }): BulkScoreRowMetrics => ({
	avg: values.baselineAvg + values.diff,
	significance: { z: 6.2, isDiff: true },
	proven: true,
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
				metric: PrecisionMetric.PrecisionMetricDps,
				baselineAvg: 551.3,
				diff: 7.6,
				plusMinus: 0.31,
				spread: 23,
				share: 0.1,
				points: 1.4,
			}),
			metric({
				metric: PrecisionMetric.PrecisionMetricTps,
				baselineAvg: 1717.2,
				diff: 22,
				plusMinus: 0.93,
				spread: 68,
				share: 0.75,
				points: 9.6,
			}),
			metric({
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
				metric: PrecisionMetric.PrecisionMetricCod,
				baselineAvg: 42.3,
				diff: 6,
				plusMinus: 0.97,
				spread: 0,
				share: 0.05,
				points: -3,
				aboveTarget: true,
			}),
		],
	},
	argTypes: { metrics: { control: 'object' } },
	decorators: [
		Story => (
			<div className="w-96">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof BulkScoreMetrics>;

export default meta;
type Story = StoryObj<typeof meta>;

/** More threat outweighs more damage taken. DTPS and CoD are looser than the run's target on their own, which the Score meets. */
export const Default: Story = {};

/** The change in CoD may be chance, so its points have no colour. */
export const Unproven: Story = {
	args: {
		metrics: meta.args.metrics.map(entry =>
			entry.metric === PrecisionMetric.PrecisionMetricCod ? { ...entry, significance: { z: 1.2, isDiff: false }, proven: false } : entry,
		),
	},
};

/** The current gear's row. */
export const CurrentGear: Story = { args: { isBase: true } };

/** Outdated results. */
export const NoColor: Story = { args: { noColor: true } };

/** CoD counts for nothing in the mix, so it has no points. */
export const Unweighted: Story = {
	args: {
		metrics: meta.args.metrics.map(entry =>
			entry.metric === PrecisionMetric.PrecisionMetricCod ? { ...entry, share: 0, points: 0, aboveTarget: false } : entry,
		),
	},
};
