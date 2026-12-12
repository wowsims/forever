import i18n from '@i18n/config';
import type { Meta, StoryObj } from '@storybook/react-vite';
import {
	BLACKROCK_SPIRE,
	DRAKKISATH,
	dropsQuickPicksFixture,
	dropsTreeFixture,
	MOLTEN_CORE,
	RAGNAROS,
	REND,
	RIVENDARE,
	STRATHOLME,
} from '@testing/storybook/fixtures/bulk-drops';
import { expect, fn, screen, userEvent, within } from 'storybook/test';

import { DropsSourcesView } from './DropsSources';

const meta = {
	title: 'Features/Bulk/DropsSources',
	component: DropsSourcesView,
	tags: ['autodocs'],
	args: {
		tree: dropsTreeFixture(),
		selectedKeys: new Set<string>(),
		onNodeSelectedChange: fn(),
		quickPicks: dropsQuickPicksFixture(),
		onQuickPick: fn(),
		onBrowse: fn(),
		items: 0,
		searchRef: { current: null },
	},
	argTypes: { tree: { control: false }, selectedKeys: { control: false }, searchRef: { control: false } },
	decorators: [
		Story => (
			<div className="w-full max-w-96">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof DropsSourcesView>;

export default meta;
type Story = StoryObj<typeof meta>;

// Nothing selected: the line under the search points at the ways to select.
export const Default: Story = {};

// Two of the three Blackrock Spire bosses, one of the two Stratholme bosses and the only raid boss: each dungeon as one
// chip with its count, and Raids as one chip. The header counts the six items they hold.
export const Selected: Story = {
	args: {
		selectedKeys: new Set([
			`drop:${BLACKROCK_SPIRE}:${REND}`,
			`drop:${BLACKROCK_SPIRE}:${DRAKKISATH}`,
			`drop:${STRATHOLME}:${RIVENDARE}`,
			`drop:${MOLTEN_CORE}:${RAGNAROS}`,
		]),
		items: 6,
	},
};

export const Empty: Story = { args: { tree: [], quickPicks: [] } };

// Two of the Spire's three bosses selected: Rend's hit reads selected, the Spire's partly selected and Rivendare's not.
export const Search: Story = {
	args: { selectedKeys: new Set([`drop:${BLACKROCK_SPIRE}:${REND}`, `drop:${BLACKROCK_SPIRE}:${DRAKKISATH}`]), items: 4 },
	play: async ({ canvasElement }) => {
		await userEvent.type(within(canvasElement).getByRole('combobox'), 're');
		const options = await screen.findAllByRole('option');
		const hit = (label: string) => options.find(option => option.textContent.startsWith(label))?.getAttribute('aria-selected');
		await expect(hit('Warchief Rend Blackhand')).toBe('true');
		await expect(hit('Blackrock Spire')).toBe('false');
		await expect(hit('Baron Rivendare')).toBe('false');
	},
};

export const SearchNoMatch: Story = {
	play: async ({ canvasElement }) => {
		await userEvent.type(within(canvasElement).getByRole('combobox'), 'zzz');
		await expect(await screen.findByText(i18n.t('bulk_tab.drops.setup.search_sources_empty'))).toBeTruthy();
	},
};
