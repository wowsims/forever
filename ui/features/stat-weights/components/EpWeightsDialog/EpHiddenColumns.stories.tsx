import type { Meta, StoryObj } from '@storybook/react-vite';
import { fn } from 'storybook/test';

import { EpHiddenColumns } from './EpHiddenColumns';

const meta = {
	title: 'Features/StatWeights/EpWeightsDialog/Components/EpHiddenColumns',
	component: EpHiddenColumns,
	tags: ['autodocs'],
	args: {
		zeroRatioMetricNames: ['DPS', 'TMI', 'Chance of Death'],
		columnsShown: false,
		onColumnsShownChange: fn(),
	},
} satisfies Meta<typeof EpHiddenColumns>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const ColumnsShown: Story = { args: { columnsShown: true } };
