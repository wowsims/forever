import { Stat } from '@generated/proto/common';
import i18n from '@i18n/config';
import { Database } from '@sim/proto/database';
import { type StatAmount, unitStatAmounts } from '@sim/proto/stats';

const RESISTANCES: ReadonlyArray<Stat> = [
	Stat.StatArcaneResistance,
	Stat.StatFireResistance,
	Stat.StatFrostResistance,
	Stat.StatNatureResistance,
	Stat.StatShadowResistance,
];

// The amounts as a list reads them: ranged attack power equal to the attack power beside it says nothing more, and five
// equal resistances read as one.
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
		rest.splice(at, 0, { key: 'all-resistances', name: i18n.t('settings_tab.rows.all_resistances'), amount: resistance });
		out = rest;
	}
	return out;
};

/**
 * What the consumable with this id gives, such as "+30 Stamina, +20 Spirit", for its name in a list. Undefined for an
 * id that is no consumable or one that gives no stat or percent, such as a proc or a weapon oil's damage.
 */
export const consumableStats = (value: unknown): string | undefined => {
	const consumable = typeof value === 'number' && value ? Database.getSync().getConsumable(value) : undefined;
	const amounts = folded(unitStatAmounts(consumable?.unitStats));
	return amounts.length ? amounts.map(({ amount, name }) => i18n.t('settings_tab.rows.stat', { amount, stat: name })).join(', ') : undefined;
};
