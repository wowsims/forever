import type { Meta, StoryObj } from '@storybook/react-vite';

import { MoreSourcesPopover } from './MoreSourcesPopover';

const meta = {
	title: 'Features/Gear/MoreSourcesPopover',
	component: MoreSourcesPopover,
	tags: ['autodocs'],
	args: {
		count: 2,
		children: (
			<ul className="m-0 flex list-none flex-col gap-1 p-0 text-sm">
				<li>Baron Rivendare</li>
				<li>Warchief Rend Blackhand</li>
			</ul>
		),
	},
	argTypes: { children: { control: false } },
} satisfies Meta<typeof MoreSourcesPopover>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
