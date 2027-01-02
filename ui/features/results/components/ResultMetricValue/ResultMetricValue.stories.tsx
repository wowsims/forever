import type { Meta, StoryObj } from '@storybook/react-vite';
import { Tooltip } from '@ui-kit/Tooltip';

import { ResultMetricValue } from './ResultMetricValue';

const TOOLTIP_ID = 'story-metric-error';

const meta = {
	title: 'Features/Results/ResultMetricValue',
	component: ResultMetricValue,
	tags: ['autodocs'],
	args: { average: '788.23', unit: 'DPS', error: { margin: '0.28', spread: '23', tooltipId: TOOLTIP_ID } },
	decorators: [
		Story => (
			<div className="font-bold">
				<Story />
				<Tooltip id={TOOLTIP_ID} />
			</div>
		),
	],
} satisfies Meta<typeof ResultMetricValue>;

export default meta;
type Story = StoryObj<typeof meta>;

/** The ± and the σ each say what they mean on hover. */
export const WithError: Story = {};

/** An average whose fights have no spread of their own, such as a Score. */
export const MarginAlone: Story = { args: { error: { margin: '1.6', tooltipId: TOOLTIP_ID } } };

export const NoError: Story = { args: { error: undefined } };

export const Small: Story = { args: { size: 'sm', average: '12.40', unit: 'TPS' } };
