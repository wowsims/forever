import i18n from '@i18n/config';
import { Database } from '@sim/proto/database';
import { serveRealDatabase } from '@testing/sim/individual_sim';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { consumableStats } from './consumable_stats';

const SWIFTSTRIKE_STEAK = 250072;
const MIGHTFISH_STEAK = 13934;
const BLOODKELP_ELIXIR_OF_RESISTANCE = 22193;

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
		expect(consumableStats(SWIFTSTRIKE_STEAK)).toBe('+20 Agility');
	});

	it('reads ranged attack power equal to the attack power as the attack power alone', () => {
		expect(consumableStats(MIGHTFISH_STEAK)).toBe('+40 Attack Power');
	});

	it('reads five equal resistances as one', () => {
		expect(consumableStats(BLOODKELP_ELIXIR_OF_RESISTANCE)).toBe('+15 All Resistances');
	});

	it('names nothing for an id that is no consumable', () => {
		expect(consumableStats(0)).toBeUndefined();
	});
});
