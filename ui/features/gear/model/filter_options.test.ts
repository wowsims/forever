import { ItemRandomSuffix, Stat, UnitStats } from '@generated/proto/common';
import { UIItem } from '@generated/proto/ui';
import { describe, expect, it } from 'vitest';

import { filterOptionsOf } from './filter_options';

const SUFFIX = ItemRandomSuffix.create({
	id: 100,
	unitStats: UnitStats.create({ stats: Object.assign(new Array<number>(Stat.StatAgility + 1).fill(0), { [Stat.StatAgility]: 10 }) }),
});

describe('filterOptionsOf', () => {
	it('offers each stat an item, one of its effects or a suffix it can roll carries, once and sorted', () => {
		const items = [
			UIItem.create({ id: 1, scalingOptions: { 0: { stats: { [Stat.StatStamina]: 8, [Stat.StatStrength]: 0 } } }, effectStats: [Stat.StatSpellDamage] }),
			UIItem.create({ id: 2, effectStats: [Stat.StatStamina], randomSuffixOptions: [100] }),
		];
		expect(filterOptionsOf(items, id => (id === 100 ? SUFFIX : undefined)).itemStats).toEqual([Stat.StatAgility, Stat.StatStamina, Stat.StatSpellDamage]);
	});

	it('offers Armor (No Mods) from an effect or a suffix as Armor alone', () => {
		const suffix = ItemRandomSuffix.create({
			id: 101,
			unitStats: UnitStats.create({ stats: Object.assign(new Array<number>(Stat.StatArmorNoMods + 1).fill(0), { [Stat.StatArmorNoMods]: 30 }) }),
		});
		const items = [UIItem.create({ id: 1, effectStats: [Stat.StatArmorNoMods] }), UIItem.create({ id: 2, randomSuffixOptions: [101] })];
		expect(filterOptionsOf(items, id => (id === 101 ? suffix : undefined)).itemStats).toEqual([Stat.StatArmor]);
	});
});
