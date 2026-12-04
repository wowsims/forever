import { AreaType, MobType } from '@generated/proto/common';
import type { Meta, StoryObj } from '@storybook/react-vite';

import { VersusTags } from './VersusTags';

const meta = {
	title: 'Features/Gear/VersusTags',
	component: VersusTags,
	tags: ['autodocs'],
	args: {
		tags: [
			{ kind: 'mobType', value: MobType.MobTypeUndead, state: 'on', matched: 1, total: 1 },
			{ kind: 'mobType', value: MobType.MobTypeDemon, state: 'partial', matched: 1, total: 2 },
			{ kind: 'area', value: AreaType.AreaTypeSnowy, state: 'off', matched: 0, total: 1 },
		],
	},
	argTypes: { tags: { control: false } },
	decorators: [
		Story => (
			<div className="flex gap-1">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof VersusTags>;

export default meta;

type Story = StoryObj<typeof meta>;

export const MatchedAgainstTargets: Story = {};

export const WithoutAnEncounter: Story = {
	args: {
		tags: [
			{ kind: 'mobType', value: MobType.MobTypeUndead },
			{ kind: 'area', value: AreaType.AreaTypeSnowy },
		],
	},
};
