import { EpMetric } from '@generated/proto/api';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { makeEpColumns, makeStatWeightsResult, STAT_WEIGHTS_PLAN } from '@testing/storybook/fixtures/stat-weights';
import { Table } from '@ui-kit/Table';
import { Tooltip } from '@ui-kit/Tooltip';

import { EP_METRICS } from '../../model/ep_plan';
import { EpWeightsHeader } from './EpWeightsHeader';
import { StatsType } from './types';
import { EP_TOOLTIP_ID } from './utils';

const meta = {
	title: 'Features/StatWeights/EpWeightsDialog/Components/EpWeightsHeader',
	component: EpWeightsHeader,
	tags: ['autodocs'],
	args: {
		columns: makeEpColumns(),
		showThreatMetrics: false,
	},
	argTypes: { columns: { control: false } },
	decorators: [
		Story => (
			<>
				<Table data-stats-type={StatsType.Ep}>
					<thead>
						<Story />
					</thead>
				</Table>
				<Tooltip id={EP_TOOLTIP_ID} />
			</>
		),
	],
} satisfies Meta<typeof EpWeightsHeader>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const ThreatMetrics: Story = {
	args: { columns: makeEpColumns({ damage: true, healing: true, threat: true }), showThreatMetrics: true },
};

/** Nothing can be copied yet, so every copy button but Restore Default EP is disabled. */
export const BeforeACalculation: Story = { args: { columns: makeEpColumns(undefined, null) } };

/** HPS was dropped from the target, and the target never holds DTPS, TMI and the chance of death. */
export const Notices: Story = {
	args: {
		columns: makeEpColumns(
			{ damage: true, healing: true, threat: true },
			makeStatWeightsResult({
				plan: {
					...STAT_WEIGHTS_PLAN,
					metrics: STAT_WEIGHTS_PLAN.metrics.map(entry => ({ ...entry, targeted: EP_METRICS[entry.metric].targetable })),
					target: { epCi: 0.1, maxIterationMultiplier: 0 },
				},
				droppedMetrics: [EpMetric.EpMetricHps],
			}),
		),
		showThreatMetrics: true,
	},
};

export const GearPlanner: Story = {
	args: { columns: makeEpColumns({ damage: false, healing: false, threat: false }), showUpdateColumn: false },
};
