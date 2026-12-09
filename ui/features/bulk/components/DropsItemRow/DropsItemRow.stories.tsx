import type { Meta, StoryObj } from '@storybook/react-vite';
import { dropsItemListFixture, FELSTRIKER, REIVER, UNTICKED_ITEM_ID, WORN_ITEM_ID } from '@testing/storybook/fixtures/bulk-drops';
import { fn } from 'storybook/test';

import { DropsItemRow } from './DropsItemRow';

const list = dropsItemListFixture();
const entryOf = (id: number) => list.items.find(entry => entry.item.id === id)!;

const meta = {
	title: 'Features/Bulk/DropsItemsDialog/DropsItemRow',
	component: DropsItemRow,
	tags: ['autodocs'],
	args: {
		entry: entryOf(FELSTRIKER),
		sources: ['Rend Blackhand', 'Baron Rivendare'],
		onIncludedChange: fn(),
		medium: true,
	},
	argTypes: { entry: { control: false } },
	decorators: [
		Story => (
			<div className="h-10 w-[480px]">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof DropsItemRow>;

export default meta;
type Story = StoryObj<typeof meta>;

// A ticked one-hander from two sources, its slot tags at the end.
export const Ticked: Story = {};

// The user unticked it, so it does not run.
export const Unticked: Story = { args: { entry: entryOf(UNTICKED_ITEM_ID), sources: [] } };

// Already worn: the box, icon and name dim and the row ticks nothing.
export const Worn: Story = { args: { entry: entryOf(WORN_ITEM_ID), sources: [] } };

// Bind on equip, marked beside the name.
export const BindOnEquip: Story = { args: { entry: entryOf(REIVER), sources: [] } };

// Below md the sources sit under the name.
export const Phone: Story = {
	args: { medium: false },
	decorators: [
		Story => (
			<div className="w-80">
				<Story />
			</div>
		),
	],
};
