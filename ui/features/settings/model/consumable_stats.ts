import { Stat, type UnitStats } from '@generated/proto/common';
import type { Consumable } from '@generated/proto/db';
import i18n from '@i18n/config';
import { Database } from '@sim/proto/database';
import { type StatAmount, unitStatAmounts } from '@sim/proto/stats';
import type { ConsumableOrder } from '@sim/settings/consumables';

import { consumableRestores, onUseTexts, restoreText } from './consumable_restores';

// Each resistance by the key of its short name, "Frost Res", which keeps a list's line short.
const RESISTANCE_KEYS = new Map<Stat, string>([
	[Stat.StatArcaneResistance, 'arcane'],
	[Stat.StatFireResistance, 'fire'],
	[Stat.StatFrostResistance, 'frost'],
	[Stat.StatNatureResistance, 'nature'],
	[Stat.StatShadowResistance, 'shadow'],
]);
const RESISTANCES = [...RESISTANCE_KEYS.keys()];
const resistanceName = (key: string) => i18n.t(`settings_tab.rows.resistances.${key}`);

// The amounts as a list reads them: ranged attack power equal to the attack power beside it says nothing more, five
// equal resistances read as one, and a resistance goes by its short name.
const folded = (amounts: Array<StatAmount>): Array<StatAmount> => {
	const of = (stat: Stat) => amounts.find(entry => entry.stat === stat)?.amount;
	let out = amounts;
	if (of(Stat.StatAttackPower) !== undefined && of(Stat.StatAttackPower) === of(Stat.StatRangedAttackPower)) {
		out = out.filter(entry => entry.stat !== Stat.StatRangedAttackPower);
	}
	const resistance = of(RESISTANCES[0]);
	if (resistance !== undefined && RESISTANCES.every(stat => of(stat) === resistance)) {
		const at = out.findIndex(entry => entry.stat !== undefined && RESISTANCES.includes(entry.stat));
		const rest = out.filter(entry => entry.stat === undefined || !RESISTANCES.includes(entry.stat));
		rest.splice(at, 0, { key: 'all-resistances', name: resistanceName('all'), amount: resistance });
		out = rest;
	}
	return out.map(entry => {
		const key = entry.stat === undefined ? undefined : RESISTANCE_KEYS.get(entry.stat);
		return key ? { ...entry, name: resistanceName(key) } : entry;
	});
};

/** One stat a consumable gives, such as "+2% Crit", and whether it applies against the encounter's target and in its zone. */
interface StatPart {
	text: string;
	active: boolean;
}

const partsOf = (amounts: Array<StatAmount>, active: boolean): Array<StatPart> =>
	folded(amounts).map(({ amount, name }) => ({ text: i18n.t('settings_tab.rows.stat', { amount, stat: name }), active }));

// The amounts of the entries that name the same mob types or zones, together, so a potion's attack power and ranged
// attack power against demons read as one.
const byCondition = <E extends { unitStats?: UnitStats }>(entries: ReadonlyArray<E>, keyOf: (entry: E) => ReadonlyArray<number>) => {
	const groups = new Map<string, { entry: E; amounts: Array<StatAmount> }>();
	for (const entry of entries) {
		const key = keyOf(entry).join();
		const group = groups.get(key) ?? { entry, amounts: [] };
		group.amounts.push(...unitStatAmounts(entry.unitStats));
		groups.set(key, group);
	}
	return [...groups.values()];
};

// Gift of Arthas: "the attacker has a 30% chance of being inflicted with disease that increases their damage taken by 8",
// which the debuff's own text limits to physical damage.
const ATTACKERS_TAKE = /\battacker has a .*\bdamage taken by (\d+)/i;
const attackersTake = (consumable: Consumable): Array<string> =>
	onUseTexts(consumable).flatMap(text => {
		const amount = text.match(ATTACKERS_TAKE)?.[1];
		return amount ? [i18n.t('settings_tab.rows.attackers_take', { amount })] : [];
	});

/**
 * What the consumable with this id gives, for its name in a list: the damage it makes attackers take, which is what Gift
 * of Arthas is drunk for, then its stats, then those it gives only against some mob types or in some zones, such as a
 * Hyjal flask's rating, each inactive unless the encounter's first target is of those mob types or the encounter is in
 * those zones, as the pickers rank them, then what it restores, such as a healthstone's health. Undefined for an id that
 * is no consumable or one that gives nothing a list can name, such as a weapon oil's damage.
 */
export const consumableStats = (value: unknown, { mobType, zoneId }: Pick<ConsumableOrder, 'mobType' | 'zoneId'>): Array<StatPart> | undefined => {
	const consumable = typeof value === 'number' && value ? Database.getSync().getConsumable(value) : undefined;
	if (!consumable) return undefined;
	const parts = [
		...attackersTake(consumable).map(text => ({ text, active: true })),
		...partsOf(unitStatAmounts(consumable.unitStats), true),
		...byCondition(consumable.mobTypeStats, entry => entry.mobTypes).flatMap(({ entry, amounts }) =>
			partsOf(amounts, mobType !== undefined && entry.mobTypes.includes(mobType)),
		),
		...byCondition(consumable.zoneStats, entry => entry.zoneIds).flatMap(({ entry, amounts }) => partsOf(amounts, entry.zoneIds.includes(zoneId))),
		...consumableRestores(consumable).map(restore => ({ text: restoreText(restore), active: true })),
	];
	return parts.length ? parts : undefined;
};
