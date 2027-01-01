import { PrecisionMetric } from '@generated/proto/api';
import type { Meta, StoryObj } from '@storybook/react-vite';

import { DropsGainText } from './DropsGainText';

const meta = {
	title: 'Features/Bulk/DropsGainText',
	component: DropsGainText,
	tags: ['autodocs'],
	args: { pct: 4, metric: PrecisionMetric.PrecisionMetricDps, value: 780 },
	argTypes: { metric: { control: false }, tone: { control: 'inline-radio', options: ['positive', 'muted'] } },
} satisfies Meta<typeof DropsGainText>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

/** A combined gain with its margin. */
export const WithMargin: Story = { args: { pct: 2.43, marginPct: 0.12, value: 768.2 } };

/** A gain within its margin. */
export const Unproven: Story = { args: { pct: 0.06, marginPct: 0.11, value: 752.1, tone: 'muted' } };

/** A chance of death falls by percentage points. */
export const ChanceOfDeath: Story = { args: { pct: -12.2, metric: PrecisionMetric.PrecisionMetricChanceOfDeath, value: 30.1 } };
