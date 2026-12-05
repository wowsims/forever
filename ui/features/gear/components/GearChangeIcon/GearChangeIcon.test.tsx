import { ItemSlot } from '@generated/proto/common';
import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { getEmptySlotIconUrl } from '../../model/empty_slot_icons';
import { GearChangeIconView, type GearChangeIconViewProps } from './GearChangeIcon';
import { enchantChanged } from './utils';

const item = () =>
	({
		asActionId: () => ({}),
	}) as any;

describe('enchantChanged', () => {
	const withEnchant = (effectId?: number) => ({ ...item(), enchant: effectId ? { effectId, name: `Enchant ${effectId}` } : null }) as any;

	it.each([
		['the same enchant', withEnchant(7), withEnchant(7), false],
		['no enchant before or after', withEnchant(), withEnchant(), false],
		['an enchant that differs from the previous item', withEnchant(8), withEnchant(7), true],
		['an enchant the previous item did not have', withEnchant(8), withEnchant(), true],
		['a removed enchant', withEnchant(), withEnchant(7), false],
		['no previous item', withEnchant(8), undefined, false],
		['no item', undefined, withEnchant(7), false],
	])('answers %s', (_, after, before, expected) => {
		expect(enchantChanged(after, before)).toBe(expected);
	});
});

const renderView = (props: Partial<GearChangeIconViewProps> = {}) =>
	render(<GearChangeIconView slot={ItemSlot.ItemSlotHead} equipped iconUrl="helm.jpg" href="https://example.com/item" {...props} />);

const frame = () => screen.getByTestId('item-picker-icon-wrapper');
const link = () => screen.getByTestId('gear-change-icon-link');

describe('GearChangeIconView', () => {
	it('draws the empty frame with no link for an unfilled slot', () => {
		renderView({ equipped: false });
		expect(frame().style.backgroundImage).toContain(getEmptySlotIconUrl(ItemSlot.ItemSlotHead));
		expect(link().hasAttribute('href')).toBe(false);
		expect(link().hasAttribute('data-whtticon')).toBe(false);
	});
});
