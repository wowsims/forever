import type { Meta, StoryObj } from '@storybook/react-vite';
import { dropsCardsFixture, dropsRowsFixture } from '@testing/storybook/fixtures/bulk-drops';
import { dropsResultRow as row } from '@testing/storybook/fixtures/bulk-result-cells';
import { expect, fn, userEvent, within } from 'storybook/test';

import { DropsBossCardView } from '../DropsBossCard';
import { DropsSlotSection } from '../DropsSlotSection';
import { DropsSummaryView } from '../DropsSummary';
import { DropsResultsView } from './DropsResults';

const ORDERS = ['recommended', 'gain', 'upgrades', 'zone'] as const;

const cards = dropsCardsFixture();
const rows = dropsRowsFixture();

const summary = (
	<DropsSummaryView
		current={{ avg: 750, plusMinus: 2 }}
		bestDrop={{ name: 'Felstriker', dps: 780, pct: 4 }}
		farmFirst={{ label: 'Warchief Rend Blackhand', detail: 'Blackrock Spire', upgrades: 2, total: 5 }}
	/>
);

const meta = {
	title: 'Features/Bulk/DropsResults',
	component: DropsResultsView,
	tags: ['autodocs'],
	args: {
		summary,
		view: 'bosses',
		onViewChange: fn(),
		order: 'recommended',
		orders: ORDERS,
		onOrderChange: fn(),
		itemOrder: 'gain',
		onItemOrderChange: fn(),
		filter: null,
		cards: cards.map(card => <DropsBossCardView key={card.label.label} {...card} />),
		rows: rows.map(row),
		sections: null,
	},
	argTypes: {
		summary: { control: false },
		cards: { control: false },
		rows: { control: false },
		sections: { control: false },
		filter: { control: false },
	},
} satisfies Meta<typeof DropsResultsView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Bosses: Story = {
	play: async ({ args, canvasElement }) => {
		await userEvent.click(within(canvasElement).getByRole('button', { name: 'bulk_tab.drops.results.view.items' }));
		await expect(args.onViewChange).toHaveBeenCalledWith('items');
	},
};

/** A run with Combined gain offers that order too; an order other than Recommended hides the cards' rank. */
export const OrderedByCombinedGain: Story = {
	args: {
		order: 'combined',
		orders: [...ORDERS, 'combined'],
		cards: cards.map(card => <DropsBossCardView key={card.label.label} {...card} rank={null} />),
	},
};

export const Items: Story = { args: { view: 'items' } };

/** An item that upgrades in both ring slots lists a row for each. */
export const ItemsTwoUpgradeRows: Story = {
	args: {
		view: 'items',
		rows: [rows[0], rows[1], { ...rows[1], label: { ...rows[1].label!, slot: 'Finger 2' }, avg: 762.1 }, ...rows.slice(2)].map(row),
	},
};

/** By slot: the current gear's row on top, then a box per slot group, best gain first within it, two per row from `xl`. */
export const ItemsBySlot: Story = {
	args: {
		view: 'items',
		itemOrder: 'slot',
		rows: row(rows[3], 3),
		sections: [
			<DropsSlotSection key="hands" label="Hands" upgrades={1} chains={[[rows[2]], [rows[4]]]} renderRow={row} />,
			<DropsSlotSection
				key="rings"
				label="Rings"
				upgrades={1}
				chains={[[rows[1], { ...rows[1], label: { ...rows[1].label!, slot: 'Finger 2' }, avg: 764.2 }]]}
				renderRow={row}
			/>,
			<DropsSlotSection key="weapons" label="Weapons" upgrades={1} chains={[[rows[0]]]} renderRow={row} />,
		],
	},
};

export const FilteredBySource: Story = {
	args: {
		view: 'items',
		filter: { label: 'Warchief Rend Blackhand', onClear: fn() },
		rows: [rows[0], rows[2]].map(row),
	},
};

/** Every card dimmed: no item beat the current gear. */
export const NoUpgrade: Story = {
	args: {
		summary: <DropsSummaryView current={{ avg: 750, plusMinus: 2 }} bestDrop={null} farmFirst={null} />,
		cards: cards.slice(2).map(card => <DropsBossCardView key={card.label.label} {...card} />),
	},
};
