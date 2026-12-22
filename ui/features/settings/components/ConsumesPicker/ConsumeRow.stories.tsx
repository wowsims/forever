import type { Meta, StoryObj } from '@storybook/react-vite';
import { storyIcon, StoryIconEnum } from '@testing/storybook/fixtures/settings_reforge_bulk';
import { IconRow } from '@ui-kit/IconRow';

import { ConsumeRowView } from './ConsumeRow';

const STONES = [
	{ value: 0, tooltip: 'None' },
	{ value: 1, icon: storyIcon('inv_stone_sharpeningstone_05', 'Dense Sharpening Stone', 'item', 12404) },
	{ value: 2, icon: storyIcon('inv_stone_02', 'Elemental Sharpening Stone', 'item', 18262) },
];

const WEAPON_IMBUES = [
	{ value: 0, tooltip: 'None' },
	{ value: 1, icon: storyIcon('spell_nature_cyclone', 'Windfury Weapon', 'spell', 16362) },
	{ value: 2, icon: storyIcon('spell_fire_flametounge', 'Flametongue Weapon', 'spell', 16342) },
];

const meta = {
	title: 'Features/Settings/ConsumeRow',
	component: ConsumeRowView,
	tags: ['autodocs'],
	args: {
		label: 'Stones & Oils',
		hidden: false,
		children: (
			<IconRow className="justify-end">
				<StoryIconEnum options={STONES} initial={1} />
				<StoryIconEnum options={STONES} />
			</IconRow>
		),
	},
	argTypes: { children: { control: false } },
} satisfies Meta<typeof ConsumeRowView>;

export default meta;
type Story = StoryObj<typeof meta>;

/** The main hand and the off hand of an item swap. */
export const Default: Story = {};

export const WeaponImbues: Story = {
	args: {
		label: 'Weapon Imbues',
		children: (
			<IconRow className="justify-end">
				<StoryIconEnum options={WEAPON_IMBUES} initial={1} />
				<StoryIconEnum options={WEAPON_IMBUES} initial={2} />
			</IconRow>
		),
	},
};

/** A row whose pickers all hide stays mounted with the `hidden` utility, so the canvas is empty. */
export const Hidden: Story = { args: { hidden: true } };
