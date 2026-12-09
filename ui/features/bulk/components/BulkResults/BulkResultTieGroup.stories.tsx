import type { Meta, StoryObj } from '@storybook/react-vite';
import { bulkResultItemCell } from '@testing/storybook/fixtures/bulk-result-cells';
import { fn } from 'storybook/test';

import { BulkResultRowView } from './BulkResultRow';
import { BulkResultTieGroup } from './BulkResultTieGroup';

const meta = {
	title: 'Features/Bulk/BulkResults/Components/BulkResultTieGroup',
	component: BulkResultTieGroup,
	tags: ['autodocs'],
	args: {
		children: [
			<BulkResultRowView
				key="sword"
				showValue
				unit="DPS"
				avg={1412.37}
				plusMinus={11.8}
				isBase={false}
				delta={{ text: '+42.10 (3.07%)', tone: 'positive' }}
				significance="Difference is not significant (Z = 0.412)."
				onEquip={fn()}>
				{bulkResultItemCell('inv_sword_39', 'Thunderfury, Blessed Blade of the Windseeker', 80, 'Main Hand')}
			</BulkResultRowView>,
			<BulkResultRowView
				key="ring"
				showValue
				unit="DPS"
				avg={1409.91}
				plusMinus={11.6}
				isBase={false}
				delta={{ text: '+39.64 (2.89%)', tone: 'positive' }}
				significance="Difference is not significant (Z = 0.412)."
				onEquip={fn()}>
				{bulkResultItemCell('inv_jewelry_ring_36', 'Band of Accuria', 78, 'Ring 1')}
			</BulkResultRowView>,
		],
	},
	argTypes: { children: { control: false } },
} satisfies Meta<typeof BulkResultTieGroup>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

const listRow = (key: string, avg: number, beforeGroup = false) => (
	<BulkResultRowView
		key={key}
		showValue
		unit="DPS"
		avg={avg}
		plusMinus={11.8}
		isBase={false}
		delta={{ text: '+42.10 (3.07%)', tone: 'positive' }}
		significance="Difference is not significant (Z = 0.412)."
		beforeGroup={beforeGroup}
		onEquip={fn()}>
		{bulkResultItemCell('inv_sword_39', 'Thunderfury, Blessed Blade of the Windseeker', 80, 'Main Hand')}
	</BulkResultRowView>
);

/** A row before a group draws no separator of its own, and two groups in a row each keep their box. */
export const InList: Story = {
	render: () => (
		<div>
			{listRow('first', 1500)}
			{listRow('before', 1450, true)}
			<BulkResultTieGroup>
				{listRow('a1', 1412)}
				{listRow('a2', 1410)}
			</BulkResultTieGroup>
			<BulkResultTieGroup>
				{listRow('b1', 1380)}
				{listRow('b2', 1378)}
			</BulkResultTieGroup>
			{listRow('after', 1300)}
			{listRow('last', 1250)}
		</div>
	),
};
