import { Tabs } from '@base-ui/react/tabs';
import type { SettingsCardId } from '@features/settings/model/card_summaries';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { settingsCardViews } from '@testing/storybook/fixtures/settings-cards';
import { useState } from 'react';
import { expect, fn, userEvent, within } from 'storybook/test';

import { SettingsCards, type SettingsCardsProps } from './SettingsCards';

const Tabbed = ({ open: initial, onOpen, ...props }: SettingsCardsProps) => {
	const [open, setOpen] = useState(initial);
	return (
		<Tabs.Root
			value={open}
			onValueChange={(next: SettingsCardId) => {
				setOpen(next);
				onOpen(next);
			}}>
			<SettingsCards {...props} open={open} onOpen={onOpen} />
		</Tabs.Root>
	);
};

const meta = {
	title: 'Features/Settings/SettingsCards',
	component: SettingsCards,
	tags: ['autodocs'],
	args: { cards: settingsCardViews(), open: null, onOpen: fn(), stacked: false },
	argTypes: { cards: { control: false } },
	render: args => (args.stacked ? <SettingsCards {...args} /> : <Tabbed {...args} />),
} satisfies Meta<typeof SettingsCards>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Closed: Story = {};

export const Open: Story = {
	args: {
		cards: settingsCardViews({ character: { tag: 'Raid night' }, encounter: { tag: 'Hyjal, 3 min' }, consumables: { tag: 'Solo farm' } }),
		open: 'consumables',
	},
	play: async ({ args, canvasElement }) => {
		await userEvent.click(within(canvasElement).getByRole('tab', { name: /Encounter/ }));
		await expect(args.onOpen).toHaveBeenCalledWith('encounter');
	},
};

export const NothingSet: Story = {
	args: {
		cards: settingsCardViews({
			consumables: { lines: ['None selected'], empty: true, icons: [] },
			buffs: { lines: ['0 buffs · 0 debuffs'], empty: true, icons: [] },
		}),
	},
};

const [, , consumables, buffs] = settingsCardViews();

export const ManyIcons: Story = {
	args: {
		cards: settingsCardViews({
			buffs: { lines: ['31 buffs · 9 debuffs'], icons: Array.from({ length: 40 }, (_, index) => buffs.icons[index % buffs.icons.length]) },
			consumables: {
				lines: ['14 selected'],
				icons: Array.from({ length: 14 }, (_, index) => consumables.icons[index % consumables.icons.length]),
			},
		}),
	},
};

export const LongText: Story = {
	args: {
		cards: settingsCardViews({
			character: {
				tag: 'Onyxia with the fire resistance set',
				lines: ['Night Elf · Leatherworking, Engineering', 'Aspect of the Hawk · Trueshot Aura · Ancient Sinew Wrapped Lamina · Thorium Headed Arrow'],
			},
		}),
	},
};

export const NoIcons: Story = { args: { cards: settingsCardViews().map(card => ({ ...card, icons: [] })) } };

export const Stacked: Story = {
	args: { stacked: true },
	decorators: [
		Story => (
			<div className="w-96 max-w-full">
				<Story />
			</div>
		),
	],
};
