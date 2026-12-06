import { describe, expect, it } from 'vitest';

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
