import { ItemSlot } from '@generated/proto/common';
import { Gear } from '@sim/proto/gear';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { makeEquippedItem } from '@testing/storybook/fixtures/gear';
import { expect, fireEvent, fn, within } from 'storybook/test';

import { BulkGearSetMenuView } from '../BulkGearSetMenu';
import { BulkGearStripView } from './BulkGearStrip';

const PARTIAL_GEAR = new Gear({
	[ItemSlot.ItemSlotMainHand]: makeEquippedItem(),
	[ItemSlot.ItemSlotHands]: makeEquippedItem({ item: { id: 16863, name: 'Gauntlets of Might', icon: 'inv_gauntlets_10' } }),
});

const GEAR_SETS = <BulkGearSetMenuView presets={[{ key: 'fury', label: 'Pre-BiS (Fury)', active: true, onSelect: fn() }]} saved={[]} />;

const meta = {
	title: 'Features/Bulk/BulkGearStrip',
	component: BulkGearStripView,
	tags: ['autodocs'],
	args: { gear: PARTIAL_GEAR, frozenSlots: [], onOpen: fn(), gearSets: GEAR_SETS },
	argTypes: { gear: { control: false }, gearSets: { control: false } },
} satisfies Meta<typeof BulkGearStripView>;

export default meta;
type Story = StoryObj<typeof meta>;

/** As wide as the sidebar on a laptop: six icons per row. */
export const Narrow: Story = {
	decorators: [
		Story => (
			<div className="w-62">
				<Story />
			</div>
		),
	],
	play: async ({ args, canvasElement }) => {
		// A click without the hover: the empty slot's tooltip opening on hover would land after the story ends.
		fireEvent.click(within(canvasElement).getAllByTestId('bulk-gear-strip-icon')[2]);
		await expect(args.onOpen).toHaveBeenCalledWith(ItemSlot.ItemSlotShoulder);
	},
};

/** The main hand is frozen: its icon carries the lock. */
export const FrozenSlot: Story = {
	args: { frozenSlots: [ItemSlot.ItemSlotMainHand] },
	decorators: Narrow.decorators,
};

/** As wide as the sidebar on a large screen: nine icons per row. */
export const Wide: Story = {
	decorators: [
		Story => (
			<div className="w-84">
				<Story />
			</div>
		),
	],
};
