import { Tabs } from '@base-ui/react/tabs';
import type { SettingsCardId } from '@features/settings/model/card_summaries';
import i18n from '@i18n/config';
import { settingsCardViews } from '@testing/storybook/fixtures/settings-cards';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { SettingsCards } from './SettingsCards';

beforeAll(() => void i18n.addResourceBundle('en', 'translation', english, true, true));
afterAll(() => void i18n.removeResourceBundle('en', 'translation'));

const TabbedCards = ({
	cards = settingsCardViews(),
	onValueChange,
	onOpen = () => {},
}: {
	cards?: ReturnType<typeof settingsCardViews>;
	onValueChange?: (id: SettingsCardId) => void;
	onOpen?: (id: SettingsCardId) => void;
}) => {
	const [open, setOpen] = useState<SettingsCardId | null>('character');
	return (
		<Tabs.Root
			value={open}
			onValueChange={next => {
				setOpen(next);
				onValueChange?.(next);
			}}>
			<SettingsCards cards={cards} open={open} onOpen={onOpen} stacked={false} />
		</Tabs.Root>
	);
};

const tab = (name: RegExp) => screen.getByRole('tab', { name });
const selected = () => screen.getByRole('tab', { selected: true }).dataset.card;

describe('SettingsCards', () => {
	it('is a tab list whose selected tab is the open card, moved by a click and the arrow keys', async () => {
		const onValueChange = vi.fn();
		const onOpen = vi.fn();
		render(<TabbedCards onValueChange={onValueChange} onOpen={onOpen} />);
		expect(screen.getByRole('tablist', { name: 'Settings sections' })).toBeDefined();
		expect(selected()).toBe('character');

		await userEvent.click(tab(/Consumables/));
		expect(selected()).toBe('consumables');
		expect(onValueChange).toHaveBeenCalledExactlyOnceWith('consumables');

		await userEvent.keyboard('{ArrowRight}');
		expect(selected()).toBe('buffs');
		expect(onValueChange).toHaveBeenLastCalledWith('buffs');
		expect(onOpen).not.toHaveBeenCalled();
	});

	it('is a group of plain buttons when stacked, and a click opens the card', async () => {
		const onOpen = vi.fn();
		render(<SettingsCards cards={settingsCardViews()} open={null} onOpen={onOpen} stacked />);
		expect(screen.queryByRole('tab')).toBeNull();

		await userEvent.click(within(screen.getByRole('group', { name: 'Settings sections' })).getByRole('button', { name: /Encounter/ }));
		expect(onOpen).toHaveBeenCalledExactlyOnceWith('encounter');
	});

	it('shows the save a card matches', () => {
		render(<TabbedCards cards={settingsCardViews({ consumables: { tag: 'Raid night' } })} />);

		expect(within(tab(/Consumables/)).getByText('Raid night')).toBeDefined();
	});

	it('counts the icons that do not fit the row', () => {
		// Room for five icons of 21px without a gap; the count takes one of the places.
		vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(110);
		vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(21);
		const [icon] = settingsCardViews()[0].icons;
		render(
			<TabbedCards
				cards={settingsCardViews({ character: { icons: Array(5).fill(icon) }, consumables: { icons: Array(6).fill(icon) }, buffs: { icons: [] } })}
			/>,
		);

		expect(within(tab(/Consumables/)).getByText('+2')).toBeDefined();
		expect(within(tab(/Character/)).queryByText(/^\+/)).toBeNull();
	});
});
