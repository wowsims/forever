import { Consumable } from '@generated/proto/db';
import i18n from '@i18n/config';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';

import english from '../../../../assets/locales/en/translation.json';
import { consumableRestores, restoreText } from './consumable_restores';

const spell = vi.hoisted(() => ({ text: '' }));
vi.mock('@sim/proto/tooltips', () => ({ loadedSpellTooltip: () => ({ d: [spell.text] }) }));

beforeAll(() => {
	i18n.addResourceBundle('en', 'translation', english, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
});

// The texts below are the on-use spells' descriptions in the game files, at their base points.
const read = (text: string) => {
	spell.text = text;
	return consumableRestores(Consumable.create({ itemEffects: [{ buffId: 1 }] })).map(restoreText);
};

describe('consumableRestores', () => {
	it('reads a healthstone\'s "life" as health', () => {
		expect(read('Instantly restores 1800 life.')).toEqual(['+1800 Health']);
	});

	it('reads a range', () => {
		expect(read('Restores 1350 to 2250 mana.')).toEqual(['+1350–2250 Mana']);
	});

	it('reads health and mana from one text, in order', () => {
		expect(read('Restores 1313 to 2188 health and 1050 to 1750 mana.')).toEqual(['+1313–2188 Health', '+1050–1750 Mana']);
	});

	it("reads a rune's health as a cost", () => {
		expect(read('Restores 900 to 1500 mana at the cost of 600 to 1000 life.')).toEqual(['+900–1500 Mana', '−600–1000 Health']);
	});

	it('reads one amount of two resources', () => {
		expect(read('Restores 1440 to 1760 mana and health.')).toEqual(['+1440–1760 Mana', '+1440–1760 Health']);
	});

	it('reads a share of a resource', () => {
		expect(read('Restores 30% health.')).toEqual(['+30% Health']);
	});

	it('reads rage named before its amount, and leaves out the other numbers', () => {
		expect(read('Increases Rage by 45 to 75 and increases Strength by 60 for 20 sec.')).toEqual(['+45–75 Rage']);
		expect(read('Instantly restores 100 energy.')).toEqual(['+100 Energy']);
	});

	it('leaves out what is restored over time, and what is taken from an enemy', () => {
		expect(read('Restores 0 health over 30 sec. Must remain seated while eating.')).toEqual([]);
		expect(read('Drink to regenerate 20 mana every 5 sec. Lasts for 1 hour.')).toEqual([]);
		expect(read('Steals 75 to 125 life from target enemy.')).toEqual([]);
	});
});
