import { dropsAllSourcesTreeFixture } from '@testing/storybook/fixtures/bulk-drops';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { dropsNodeSelection } from '../../model/drops/sources';
import { DropsSourcesDialogView } from './DropsSourcesDialog';

// Appends the values a string takes to its key, so a test reads the numbers in the text.
vi.mock('@i18n/config', () => ({
	default: {
		t: (key: string, values: Record<string, unknown> = {}) => {
			const shown = Object.entries(values).filter(([name]) => name !== 'ns');
			return shown.length ? `${key} ${shown.map(([name, value]) => `${name}=${value}`).join(' ')}` : key;
		},
	},
}));

const tree = dropsAllSourcesTreeFixture();
const dungeons = tree.find(category => category.key === 'drop_dungeon')!;
const SETUP = 'bulk_tab.drops.setup';

const renderDialog = (selectedKeys: readonly string[]) => {
	const onNodeSelectedChange = vi.fn();
	render(
		<DropsSourcesDialogView
			open
			onOpenChange={vi.fn()}
			tree={tree}
			selectedKeys={new Set(selectedKeys)}
			onNodeSelectedChange={onNodeSelectedChange}
			target="drop_dungeon"
		/>,
	);
	return onNodeSelectedChange;
};

describe('DropsSourcesDialog select all', () => {
	afterEach(cleanup);

	it('counts the open tab’s selected sources and items', () => {
		const selectedKeys = dungeons.leafKeys.slice(0, 1);
		renderDialog(selectedKeys);
		const { items, leaves } = dropsNodeSelection(dungeons, new Set(selectedKeys));
		expect(screen.getByText(new RegExp(`sources_selected_of selected=${leaves} total=${dungeons.leafKeys.length}`)).textContent).toContain(
			`${SETUP}.item_count count=${items}`,
		);
	});

	it('selects every source of the tab on a press with nothing selected', () => {
		const onNodeSelectedChange = renderDialog([]);
		const box = within(screen.getByTestId('drops-sources-select-all')).getByRole('checkbox');
		expect(box.getAttribute('aria-checked')).toBe('false');
		fireEvent.click(box);
		expect(onNodeSelectedChange).toHaveBeenCalledWith(dungeons, true);
	});

	it('reads mixed with some selected and a press selects the rest', () => {
		const onNodeSelectedChange = renderDialog(dungeons.leafKeys.slice(0, 1));
		const box = within(screen.getByTestId('drops-sources-select-all')).getByRole('checkbox');
		expect(box.getAttribute('aria-checked')).toBe('mixed');
		fireEvent.click(box);
		expect(onNodeSelectedChange).toHaveBeenCalledWith(dungeons, true);
	});

	it('unselects every source on a press with all selected', () => {
		const onNodeSelectedChange = renderDialog(dungeons.leafKeys);
		const box = within(screen.getByTestId('drops-sources-select-all')).getByRole('checkbox');
		expect(box.getAttribute('aria-checked')).toBe('true');
		fireEvent.click(box);
		expect(onNodeSelectedChange).toHaveBeenCalledWith(dungeons, false);
	});
});
