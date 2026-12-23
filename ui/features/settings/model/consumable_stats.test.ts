import { MobType, MobTypeStats, Stat, ZoneStats } from '@generated/proto/common';
import { Consumable, SimEnchant } from '@generated/proto/db';
import { UIDatabase } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { Database } from '@sim/proto/database';
import { Stats } from '@sim/proto/stats';
import { serveDatabase } from '@testing/sim/individual_sim';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';

import english from '../../../../assets/locales/en/translation.json';
import { consumableStats } from './consumable_stats';

// The on-use spells' descriptions in the game files, at their base points.
const GIFT_OF_ARTHAS_SPELL = 11371;
const ELEMENTAL_SHARPENING_STONE_SPELL = 22756;
const SHADOW_OIL_SPELL = 3594;
const TEXTS: Record<number, string> = {
	[GIFT_OF_ARTHAS_SPELL]:
		'Increases resistance to shadow by 10. If an enemy strikes the imbiber, the attacker has a 30% chance of being inflicted with disease that increases their damage taken by 8 for 3 min. Lasts for 1 hour.',
	[ELEMENTAL_SHARPENING_STONE_SPELL]: 'Increase critical chance on a melee weapon by 2% for 30 minutes.',
	[SHADOW_OIL_SPELL]: 'When applied to a melee weapon it gives a 15% chance of casting Shadowbolt III at the opponent when it hits. Lasts 30 minutes.',
};
vi.mock('@sim/proto/tooltips', async original => ({
	...(await original<object>()),
	loadedSpellTooltip: (id: number) => (TEXTS[id] ? { d: [TEXTS[id]] } : undefined),
}));

const AGILITY = 1;
const ATTACK_POWER = 2;
const TWO_RESISTANCES = 3;
const ALL_RESISTANCES = 4;
const ZONE_CRIT = 5;
const AGAINST_DEMONS = 6;
const UNSCALED_ARMOR = 7;
const GIFT_OF_ARTHAS = 8;
const MANA_OIL = 9;
const SHARPENING_STONE = 10;
const ELEMENTAL_SHARPENING_STONE = 11;
const SHADOW_OIL = 12;
const MOUNT_HYJAL = 616;
const ELDERWILD = 16848;
const NOWHERE = { mobType: undefined, zoneId: 0 };

const stats = (amounts: Partial<Record<Stat, number>>) => Stats.fromMap(amounts).toProto();
const onDemons = (amounts: Partial<Record<Stat, number>>) => MobTypeStats.create({ mobTypes: [MobType.MobTypeDemon], unitStats: stats(amounts) });

const CONSUMABLES = [
	Consumable.create({ id: AGILITY, unitStats: stats({ [Stat.StatAgility]: 20 }) }),
	Consumable.create({ id: UNSCALED_ARMOR, unitStats: stats({ [Stat.StatArmorNoMods]: 450 }) }),
	Consumable.create({ id: ATTACK_POWER, unitStats: stats({ [Stat.StatAttackPower]: 40, [Stat.StatRangedAttackPower]: 40 }) }),
	Consumable.create({ id: TWO_RESISTANCES, unitStats: stats({ [Stat.StatFrostResistance]: 10, [Stat.StatShadowResistance]: 10 }) }),
	Consumable.create({
		id: ALL_RESISTANCES,
		unitStats: stats({
			[Stat.StatArcaneResistance]: 15,
			[Stat.StatFireResistance]: 15,
			[Stat.StatFrostResistance]: 15,
			[Stat.StatNatureResistance]: 15,
			[Stat.StatShadowResistance]: 15,
		}),
	}),
	Consumable.create({
		id: ZONE_CRIT,
		unitStats: stats({ [Stat.StatStamina]: 30 }),
		zoneStats: [ZoneStats.create({ zoneIds: [MOUNT_HYJAL, ELDERWILD], unitStats: stats({ [Stat.StatCritRating]: 28 }) })],
	}),
	Consumable.create({
		id: AGAINST_DEMONS,
		mobTypeStats: [onDemons({ [Stat.StatAttackPower]: 180 }), onDemons({ [Stat.StatRangedAttackPower]: 180 })],
	}),
	Consumable.create({
		id: GIFT_OF_ARTHAS,
		unitStats: stats({ [Stat.StatShadowResistance]: 10 }),
		itemEffects: [{ buffId: GIFT_OF_ARTHAS_SPELL }],
	}),
	Consumable.create({
		id: MANA_OIL,
		temporaryEnchant: SimEnchant.create({ unitStats: stats({ [Stat.StatHealingPower]: 20, [Stat.StatMP5]: 10 }) }),
	}),
	Consumable.create({ id: SHARPENING_STONE, temporaryEnchant: SimEnchant.create({ weaponDamage: 8 }) }),
	Consumable.create({ id: ELEMENTAL_SHARPENING_STONE, itemEffects: [{ buffId: ELEMENTAL_SHARPENING_STONE_SPELL }] }),
	Consumable.create({ id: SHADOW_OIL, itemEffects: [{ buffId: SHADOW_OIL_SPELL }] }),
];

// The stats as one line, each inactive one in brackets.
const text = (value: unknown, where: Parameters<typeof consumableStats>[1] = NOWHERE) =>
	consumableStats(value, where)
		?.map(part => (part.active ? part.text : `[${part.text}]`))
		.join(', ');

beforeAll(async () => {
	serveDatabase(UIDatabase.create({ consumables: CONSUMABLES }));
	await Database.get();
	i18n.addResourceBundle('en', 'translation', english, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
});

describe('consumableStats', () => {
	it('names what a consumable gives', () => {
		expect(text(AGILITY)).toBe('+20 Agility');
	});

	it('names armor no talent or form scales as Armor, as its tooltip does', () => {
		expect(text(UNSCALED_ARMOR)).toBe('+450 Armor');
	});

	it('reads ranged attack power equal to the attack power as the attack power alone', () => {
		expect(text(ATTACK_POWER)).toBe('+40 Attack Power');
	});

	it('names a resistance by its short name', () => {
		expect(text(TWO_RESISTANCES)).toBe('+10 Frost Res, +10 Shadow Res');
	});

	it('reads five equal resistances as one', () => {
		expect(text(ALL_RESISTANCES)).toBe('+15 All Res');
	});

	it('fades what it gives only in some zones while the encounter is elsewhere', () => {
		expect(text(ZONE_CRIT)).toBe('+30 Stamina, [+2% Crit]');
		expect(text(ZONE_CRIT, { mobType: undefined, zoneId: MOUNT_HYJAL })).toBe('+30 Stamina, +2% Crit');
		expect(text(ZONE_CRIT, { mobType: undefined, zoneId: ELDERWILD })).toBe('+30 Stamina, +2% Crit');
	});

	it('fades what it gives only against some mob types while the target is of another, its entries for the same ones together', () => {
		expect(text(AGAINST_DEMONS, { mobType: MobType.MobTypeUndead, zoneId: 0 })).toBe('[+180 Attack Power]');
		expect(text(AGAINST_DEMONS, { mobType: MobType.MobTypeDemon, zoneId: 0 })).toBe('+180 Attack Power');
	});

	it("names what Gift of Arthas' debuff adds to the damage attackers take", () => {
		expect(text(GIFT_OF_ARTHAS)).toBe('+8 physical damage taken by attackers, +10 Shadow Res');
	});

	it('names what a stone or an oil gives through the enchant it puts on the weapon', () => {
		expect(text(MANA_OIL)).toBe('+20 Healing Power, +10 MP5');
		expect(text(SHARPENING_STONE)).toBe('+8 Weapon Damage');
	});

	it('names what only the text of a stone or an oil states', () => {
		expect(text(ELEMENTAL_SHARPENING_STONE)).toBe('+2% Melee Crit');
		expect(text(SHADOW_OIL)).toBe('15% chance of Shadowbolt III');
	});

	it('names nothing for an id that is no consumable', () => {
		expect(text(0)).toBeUndefined();
	});
});
