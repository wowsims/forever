import { PrecisionMetric } from '@generated/proto/api';
import type { Meta, StoryObj } from '@storybook/react-vite';

import { DropsSummaryView } from './DropsSummary';

const meta = {
	title: 'Features/Bulk/DropsSummary',
	component: DropsSummaryView,
	tags: ['autodocs'],
	args: {
		current: { avg: 750, plusMinus: 2, spread: 31 },
		bestDrop: { name: 'Felstriker', value: 780, pct: 4 },
		farmFirst: { label: 'Warchief Rend Blackhand', detail: 'Blackrock Spire', upgrades: 2, total: 5 },
		metric: PrecisionMetric.PrecisionMetricDps,
		showSpread: true,
	},
	argTypes: { metric: { control: false }, current: { control: 'object' }, bestDrop: { control: 'object' }, farmFirst: { control: 'object' } },
} satisfies Meta<typeof DropsSummaryView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const NoUpgrade: Story = { args: { bestDrop: null, farmFirst: null } };

/** No card holds an upgrade, as when no selected source reaches the best drop. */
export const BestDropWithoutCard: Story = { args: { farmFirst: null } };
