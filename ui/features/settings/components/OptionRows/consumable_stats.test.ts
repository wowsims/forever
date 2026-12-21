import { MobType } from '@generated/proto/common';
import i18n from '@i18n/config';
import { Database } from '@sim/proto/database';
import { serveRealDatabase } from '@testing/sim/individual_sim';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { consumableStats } from './consumable_stats';

const SWIFTSTRIKE_STEAK = 250072;
const MIGHTFISH_STEAK = 13934;
const BLOODKELP_ELIXIR_OF_RESISTANCE = 22193;
const FLASK_OF_NATURAL_AGGRESSION = 274274;
const POTION_OF_DEMON_SLAYING = 9224;
const CRYSTAL_BASILISK_SPINE = 1703;
const MOUNT_HYJAL = 616;
const ELDERWILD = 16848;
const NOWHERE = { mobType: undefined, zoneId: 0 };

// The stats as one line, each inactive one in brackets.
const text = (value: unknown, where: Parameters<typeof consumableStats>[1] = NOWHERE) =>
	consumableStats(value, where)
		?.map(part => (part.active ? part.text : `[${part.text}]`))
		.join(', ');

beforeAll(async () => {
	serveRealDatabase();
	await Database.get();
	i18n.addResourceBundle('en', 'translation', english, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
});

describe('consumableStats', () => {
	it('names what a consumable gives', () => {
		expect(text(SWIFTSTRIKE_STEAK)).toBe('+20 Agility');
	});

	it('reads ranged attack power equal to the attack power as the attack power alone', () => {
		expect(text(MIGHTFISH_STEAK)).toBe('+40 Attack Power');
	});

	it('names a resistance by its short name', () => {
		expect(text(CRYSTAL_BASILISK_SPINE)).toBe('+10 Frost Res, +10 Shadow Res');
	});

	it('reads five equal resistances as one', () => {
		expect(text(BLOODKELP_ELIXIR_OF_RESISTANCE)).toBe('+15 All Res');
	});

	it('fades what it gives only in some zones while the encounter is elsewhere', () => {
		expect(text(FLASK_OF_NATURAL_AGGRESSION)).toBe('+30 Stamina, [+2% Crit]');
		expect(text(FLASK_OF_NATURAL_AGGRESSION, { mobType: undefined, zoneId: MOUNT_HYJAL })).toBe('+30 Stamina, +2% Crit');
		expect(text(FLASK_OF_NATURAL_AGGRESSION, { mobType: undefined, zoneId: ELDERWILD })).toBe('+30 Stamina, +2% Crit');
	});

	it('fades what it gives only against some mob types while the target is of another, its entries for the same ones together', () => {
		expect(text(POTION_OF_DEMON_SLAYING, { mobType: MobType.MobTypeUndead, zoneId: 0 })).toBe('[+180 Attack Power]');
		expect(text(POTION_OF_DEMON_SLAYING, { mobType: MobType.MobTypeDemon, zoneId: 0 })).toBe('+180 Attack Power');
	});

	it('names nothing for an id that is no consumable', () => {
		expect(text(0)).toBeUndefined();
	});
});
