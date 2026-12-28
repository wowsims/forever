import { PseudoStat, Stat, type UnitStats } from '@generated/proto/common';
import type { Consumable } from '@generated/proto/db';
import i18n from '@i18n/config';
import { translatePseudoStat } from '@i18n/localization';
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

// What the database carries no amount for, read off the on-use spell's text.
const TEXT_PARTS: ReadonlyArray<[RegExp, (...amounts: Array<string>) => string]> = [
	// Gift of Arthas: "the attacker has a 30% chance of being inflicted with disease that increases their damage taken by 8",
	// which the debuff's own text limits to physical damage.
	[/\battacker has a .*\bdamage taken by (\d+)/i, amount => i18n.t('settings_tab.rows.attackers_take', { amount })],
	// Elemental Sharpening Stone.
	[
		/\bcritical chance on a melee weapon by (\d+)%/i,
		amount => i18n.t('settings_tab.rows.stat', { amount: `+${amount}%`, stat: translatePseudoStat(PseudoStat.PseudoStatMeleeCritPercent) }),
	],
	// Shadow Oil and Frost Oil: "it gives a 10% chance of casting Frostbolt at the opponent when it hits".
	[/\bgives a (\d+)% chance of casting (.+?) at the opponent/i, (chance, spell) => i18n.t('settings_tab.rows.casts', { chance, spell })],
];
const textParts = (consumable: Consumable): Array<StatPart> =>
	onUseTexts(consumable).flatMap(text =>
		TEXT_PARTS.flatMap(([pattern, part]) => {
			const match = text.match(pattern);
			return match ? [{ text: part(...match.slice(1)), active: true }] : [];
		}),
	);

// What a stone, an oil or an imbue gives through the enchant it puts on the weapon.
const enchantParts = ({ temporaryEnchant }: Consumable): Array<StatPart> => [
	...partsOf(unitStatAmounts(temporaryEnchant?.unitStats), true),
	...(temporaryEnchant?.weaponDamage ? [{ text: i18n.t('settings_tab.rows.weapon_damage', { amount: temporaryEnchant.weaponDamage }), active: true }] : []),
];

/**
 * What the consumable with this id gives, after its name: what only its text states (`TEXT_PARTS`), first as that is what
 * Gift of Arthas is drunk for, then its stats and its weapon enchant's, then those it gives only against some mob types or
 * in some zones, such as a Hyjal flask's rating, each inactive unless the encounter's first target is of those mob types or
 * the encounter is in those zones, as the pickers rank them, then what it restores, such as a healthstone's health.
 * Undefined for an id that is no consumable or one that gives nothing this can name, such as a poison's damage.
 */
export const consumableStats = (value: unknown, { mobType, zoneId }: Pick<ConsumableOrder, 'mobType' | 'zoneId'>): Array<StatPart> | undefined => {
	const consumable = typeof value === 'number' && value ? Database.getSync().getConsumable(value) : undefined;
	if (!consumable) return undefined;
	const parts = [
		...textParts(consumable),
		...partsOf(unitStatAmounts(consumable.unitStats), true),
		...enchantParts(consumable),
		...byCondition(consumable.mobTypeStats, entry => entry.mobTypes).flatMap(({ entry, amounts }) =>
			partsOf(amounts, mobType !== undefined && entry.mobTypes.includes(mobType)),
		),
		...byCondition(consumable.zoneStats, entry => entry.zoneIds).flatMap(({ entry, amounts }) => partsOf(amounts, entry.zoneIds.includes(zoneId))),
		...consumableRestores(consumable).map(restore => ({ text: restoreText(restore), active: true })),
	];
	return parts.length ? parts : undefined;
};
