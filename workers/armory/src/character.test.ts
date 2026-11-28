import { describe, expect, it } from 'vitest';

import { BadRequestError, characterProfilePath, parseCharacterPath, trimCharacter } from './character';
import equipment from './test-fixtures/equipment.json';
import professions from './test-fixtures/professions.json';
import specializations from './test-fixtures/specializations.json';
import summary from './test-fixtures/summary.json';

// The fixtures are Lucenia Stormsong (US, Normal) as the WoW Forever Armory showed her on 2026-11-28, in the Profile
// API's shape.
describe('parseCharacterPath', () => {
	it('reads a region and a two-part name into the lowercase slug', () => {
		expect(parseCharacterPath('/character/US/Lucenia-Stormsong')).toEqual({ region: 'us', slug: 'lucenia-stormsong' });
	});

	it('takes a space between the name parts as well as a hyphen', () => {
		expect(parseCharacterPath('/character/eu/Lucenia%20Stormsong').slug).toBe('lucenia-stormsong');
	});

	it.each([
		['/character/xx/lucenia-stormsong', 'region'],
		['/character/us', 'path'],
		['/character/us/realm/lucenia-stormsong', 'realm'],
		['/character/us/lucenia', 'first name only'],
		['/character/us/a-b-c', 'three parts'],
		['/character/us/%E0', 'bad escape'],
	])('rejects %s (%s)', path => {
		expect(() => parseCharacterPath(path)).toThrow(BadRequestError);
	});
});

describe('characterProfilePath', () => {
	it('addresses the character by its slug, with no realm', () => {
		expect(characterProfilePath(parseCharacterPath('/character/us/Lucenia-Stormsong'))).toBe('/profile/wow/character/lucenia-stormsong');
	});
});

describe('trimCharacter', () => {
	const character = trimCharacter(summary, equipment, specializations, professions);

	it('keeps the identity fields', () => {
		expect(character).toMatchObject({ name: 'Lucenia', surname: 'Stormsong', ruleset: 'Normal', level: 60, classId: 7, raceName: 'Dwarf' });
	});

	it('keeps each item with its permanent enchant only', () => {
		expect(character.items).toHaveLength(19);
		// Enchant Weapon - Revelation sits in the permanent slot; Flametongue (slot 8) is a temporary enchant.
		expect(character.items.find(item => item.slot == 'MAIN_HAND')).toEqual({ slot: 'MAIN_HAND', id: 18321, enchant: 8217 });
		expect(character.items.find(item => item.slot == 'HEAD')).toEqual({ slot: 'HEAD', id: 17740 });
	});

	it('reads the talents of the active group across all trees', () => {
		expect(character.talents).toHaveLength(18);
		expect(character.talents[0]).toEqual({ spellId: 0, talentId: 134234, rank: 5 });
		expect(character.talents.reduce((sum, talent) => sum + talent.rank, 0)).toBe(51);
	});

	it('skips an inactive group and reads a spell id when one is given', () => {
		const dual = {
			specialization_groups: [
				{ is_active: false, specializations: [{ talents: [{ talent: { id: 1 }, talent_rank: 2 }] }] },
				{ is_active: true, specializations: [{ talents: [{ talent: { id: 134234 }, spell_tooltip: { spell: { id: 16039 } } }] }] },
			],
		};
		expect(trimCharacter(summary, equipment, dual, professions).talents).toEqual([{ spellId: 16039, talentId: 134234, rank: 1 }]);
	});

	it('names the primary professions', () => {
		expect(character.professions).toEqual(['Leatherworking', 'Skinning']);
	});

	it('copes with a character missing professions and talents', () => {
		const bare = trimCharacter(summary, {}, {}, null);
		expect(bare.items).toEqual([]);
		expect(bare.talents).toEqual([]);
		expect(bare.professions).toEqual([]);
	});
});
