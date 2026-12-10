import type { Meta, StoryObj } from '@storybook/react-vite';
import { BLACKROCK_SPIRE, DRAKKISATH, dropsAllSourcesTreeFixture, REND, RIVENDARE, STRATHOLME, WYRMTHALAK } from '@testing/storybook/fixtures/bulk-drops';
import { expect, fn, userEvent, within } from 'storybook/test';

import { DropsSourcesDialogView } from './DropsSourcesDialog';

const meta = {
	title: 'Features/Bulk/DropsSourcesDialog',
	component: DropsSourcesDialogView,
	tags: ['autodocs'],
	args: {
		open: true,
		onOpenChange: fn(),
		tree: dropsAllSourcesTreeFixture(),
		selectedKeys: new Set([
			`drop:${BLACKROCK_SPIRE}:${REND}`,
			`drop:${BLACKROCK_SPIRE}:${DRAKKISATH}`,
			`drop:${STRATHOLME}:${RIVENDARE}`,
			'drop:0:other:World Drop',
		]),
		onNodeSelectedChange: fn(),
		dungeonLevels: new Map([
			[BLACKROCK_SPIRE, 58],
			[STRATHOLME, 60],
		]),
	},
	argTypes: { tree: { control: false }, selectedKeys: { control: false } },
} satisfies Meta<typeof DropsSourcesDialogView>;

export default meta;
type Story = StoryObj<typeof meta>;

// Dungeons open, with both dungeons partly selected.
export const Default: Story = {};

// Opened from Blackrock Spire's chip: its tile starts with its bosses folded out, and its box has focus.
export const FromChip: Story = { args: { target: `drop:${BLACKROCK_SPIRE}` } };

export const NothingSelected: Story = { args: { selectedKeys: new Set() } };

// Blackrock Spire wholly selected, Stratholme not at all: each tile's box in its two other states.
export const ZoneSelected: Story = {
	args: { selectedKeys: new Set([REND, DRAKKISATH, WYRMTHALAK].map(npc => `drop:${BLACKROCK_SPIRE}:${npc}`)) },
	play: async ({ args, canvasElement }) => {
		const dialog = within(canvasElement.ownerDocument.body);
		const spire = dialog.getByText('Blackrock Spire').closest<HTMLElement>('[data-testid="check-tile"]')!;
		await expect(within(spire).getByRole('checkbox').getAttribute('aria-checked')).toBe('true');
		await expect(within(spire).getByTestId('drops-source-level')).toBeVisible();
		await userEvent.click(dialog.getByText('Stratholme'));
		await expect(args.onNodeSelectedChange).toHaveBeenLastCalledWith(expect.objectContaining({ label: 'Stratholme' }), true);
	},
};

// A phone's width: the dialog fills the screen and the tiles stack in one column.
export const Phone: Story = { globals: { viewport: { value: 'mobile1', isRotated: false } } };

export const NoSources: Story = { args: { tree: [] } };
