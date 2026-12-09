import type { Meta, StoryObj } from '@storybook/react-vite';
import { DRACORIAN, dropsItemListFixture, UNTICKED_ITEM_ID } from '@testing/storybook/fixtures/bulk-drops';
import { fn } from 'storybook/test';

import { DropsItemsCardView } from './DropsItemsCard';

const meta = {
	title: 'Features/Bulk/DropsItemsCard',
	component: DropsItemsCardView,
	tags: ['autodocs'],
	args: { list: dropsItemListFixture(), hidden: new Set(), onChoose: fn(), onShowHidden: fn(), onClear: fn() },
	argTypes: { list: { control: false } },
	decorators: [
		Story => (
			<div className="w-full max-w-170">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof DropsItemsCardView>;

export default meta;
type Story = StoryObj<typeof meta>;

// The ticked count leaves out the worn item and the unticked one. Each slot the list reaches gets a tile with its ticked count.
export const Default: Story = {};

// Two gauntlets fail the dialog's filters, one of them ticked. The line counts both, and the Hands tile's tooltip adds the count.
export const HiddenByFilters: Story = { args: { hidden: new Set([DRACORIAN, UNTICKED_ITEM_ID]) } };

// No source ticked: the button waits for a first item.
export const Empty: Story = { args: { list: { items: [] } } };
