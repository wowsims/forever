import { ItemQuality } from '@generated/proto/common';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { wowheadIconUrl } from '@testing/storybook/fixtures/gear';
import { fn } from 'storybook/test';

import { EnchantPresetTileView } from './EnchantPresetTile';

const meta = {
	title: 'Features/EnchantPresets/EnchantPresets/EnchantPresetTile',
	component: EnchantPresetTileView,
	tags: ['autodocs'],
	args: {
		name: 'Enchant Cloak - Greater Agility',
		quality: ItemQuality.ItemQualityUncommon,
		effect: 'Agility +3',
		iconUrl: wowheadIconUrl('inv_misc_note_01'),
		href: 'https://www.wowhead.com/classic/spell=20015',
		checked: false,
		onToggle: fn(),
	},
	decorators: [
		Story => (
			<div className="grid max-w-60">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof EnchantPresetTileView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Unchecked: Story = {};

export const Checked: Story = { args: { checked: true } };

/** An enchant only trainers teach has a common quality, so its name shows white. */
export const Common: Story = { args: { name: 'Enchant Bracer - Greater Strength', effect: 'Strength +7', quality: ItemQuality.ItemQualityCommon } };

/** An enchant with no effect text of its own shows its name alone. */
export const WithoutEffect: Story = { args: { effect: undefined } };

/** A long name and effect truncate on their own line rather than wrap. */
export const LongText: Story = {
	args: { name: 'Enchant Chest - Major Stats and More', effect: 'Healing and Spell Damage +18 / Spell Hit +1%' },
};
