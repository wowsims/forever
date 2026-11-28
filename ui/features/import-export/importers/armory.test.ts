import { Class, Profession, Race } from '@generated/proto/common';
import type { IndividualSimHost } from '@sim/sim_host';
import { mageTalentsConfig } from '@sim/talents/mage';
import { fakeHost } from '@testing/sim/fake_host';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { importArmoryCharacter, importArmoryFromLink, parseCharacterName } from './armory';
import type { IndividualImport } from './finish_individual_import';

const finishIndividualImport = vi.hoisted(() => vi.fn().mockResolvedValue(undefined));
vi.mock('./finish_individual_import', () => ({ finishIndividualImport }));

const toasts = vi.hoisted(() => [] as Array<{ variant: string; body: unknown }>);
vi.mock('@ui-kit/Toast', async importOriginal => ({
	...(await importOriginal<typeof import('@ui-kit/Toast')>()),
	toastManager: {
		add: (options: { variant: string; body: unknown }) => {
			toasts.push(options);
			return '';
		},
		close: () => {},
	},
}));

const [arcane, fire] = mageTalentsConfig;
const [wandSpecialization, arcaneFocus] = arcane.talents;
const firstFire = fire.talents[0];

// Items 404 and 405 are missing; enchant 2588 fits only item 1, the way the gear lookup reads it.
const db = {
	getItemById: (id: number) => (id == 404 || id == 405 ? undefined : { id }),
	lookupItemSpec: ({ id, enchant }: { id: number; enchant: number }) => ({ enchant: id == 1 && enchant == 2588 ? { effectId: enchant } : null }),
};
const hostAt = (search = '') => fakeHost({ sim: { db, env: { location: { search } } } });

const character = {
	name: 'Erlyn',
	surname: 'Farthing',
	ruleset: 'Normal',
	level: 60,
	classId: Class.ClassMage,
	raceName: 'Human',
	items: [
		{ slot: 'TRINKET_2', id: 13 },
		{ slot: 'HEAD', id: 1, enchant: 2588 },
		{ slot: 'TABARD', id: 6948 },
		{ slot: 'CHEST', id: 404 },
		{ slot: 'LEGS', id: 8, enchant: 2588 },
		{ slot: 'TRINKET_1', id: 12 },
	],
	talents: [
		{ spellId: wandSpecialization.spellId, talentId: 0, rank: 9 },
		{ spellId: 0, talentId: arcaneFocus.definitionId!, rank: 3 },
		{ spellId: firstFire.spellId, talentId: 0, rank: 1 },
		{ spellId: 424242, talentId: 0, rank: 1 },
		{ spellId: 0, talentId: 7, rank: 1 },
	],
	professions: ['Engineering', 'Basket Weaving'],
};

const stubWorker = (body: unknown, status = 200) => {
	const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(body), { status }));
	vi.stubGlobal('fetch', fetchMock);
	return fetchMock;
};

const lookup = { region: 'us', name: 'Erlyn-Farthing' } as const;

const imported = async (overrides: Partial<typeof character> = {}, host: IndividualSimHost<any> = hostAt()): Promise<IndividualImport> => {
	stubWorker({ ...character, ...overrides });
	await importArmoryCharacter(host, lookup);
	return finishIndividualImport.mock.lastCall![1];
};

beforeEach(() => {
	finishIndividualImport.mockClear();
	toasts.length = 0;
});
afterEach(() => vi.unstubAllGlobals());

describe('parseCharacterName', () => {
	it.each(['Erlyn Farthing', 'Erlyn-Farthing', '  Erlyn   Farthing '])('reads %j as a two-part name', input => {
		expect(parseCharacterName(input)).toEqual({ name: 'Erlyn-Farthing' });
	});

	it.each([
		['Erlyn-Farthing-Normal', 'pve'],
		['Erlyn-Farthing-PvP', 'pvp'],
		['Erlyn-Farthing-RoleplayPvP', 'rppvp'],
	])('reads the ruleset of the form the game writes in logs, %s', (input, ruleset) => {
		expect(parseCharacterName(input)).toEqual({ name: 'Erlyn-Farthing', ruleset });
	});

	it('drops a trailing part that names no ruleset', () => {
		expect(parseCharacterName('Erlyn-Farthing-Mankrik')).toEqual({ name: 'Erlyn-Farthing' });
	});

	it.each([
		['https://worldofwarcraft.blizzard.com/en-us/forever/us/armory/character/lucenia-stormsong', 'us'],
		['worldofwarcraft.blizzard.com/en-gb/forever/EU/armory/character/lucenia-stormsong/achievements', 'eu'],
	])('reads the region and name of the Armory page %s', (input, region) => {
		expect(parseCharacterName(input)).toEqual({ name: 'lucenia-stormsong', region });
	});

	it.each(['', '   ', 'Kayla', 'a-b-c-d', 'https://worldofwarcraft.blizzard.com/en-us/forever/xx/armory/character/lucenia-stormsong'])(
		'rejects %j',
		input => {
			expect(parseCharacterName(input)).toBeNull();
		},
	);
});

describe('importArmoryCharacter', () => {
	it('asks the Worker for the character by region and name', async () => {
		const fetchMock = stubWorker(character);
		await importArmoryCharacter(hostAt(), lookup);
		expect(fetchMock).toHaveBeenCalledWith('http://localhost:8787/character/us/Erlyn-Farthing');
	});

	it('says when the character does not exist', async () => {
		stubWorker({}, 404);
		await expect(importArmoryCharacter(hostAt(), lookup)).rejects.toThrow('import.armory.errors.not_found');
	});

	// The API calls PvE Normal.
	it('imports a character on the ruleset picked', async () => {
		stubWorker(character);
		await importArmoryCharacter(hostAt(), { ...lookup, ruleset: 'pve' });
		expect(finishIndividualImport).toHaveBeenCalled();
	});

	it('refuses a character of that name on another ruleset', async () => {
		stubWorker({ ...character, ruleset: 'Roleplay PvP' });
		await expect(importArmoryCharacter(hostAt(), { ...lookup, ruleset: 'pve' })).rejects.toThrow('import.armory.errors.wrong_ruleset');
		expect(finishIndividualImport).not.toHaveBeenCalled();
	});

	it('says when the Worker is not running', async () => {
		vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')));
		await expect(importArmoryCharacter(hostAt(), lookup)).rejects.toThrow('import.armory.errors.unreachable');
	});

	it('takes the class by id, the race by name and the level', async () => {
		const parsed = await imported();
		expect(parsed.charClass).toBe(Class.ClassMage);
		expect(parsed.race).toBe(Race.RaceHuman);
		expect(parsed.level).toBe(60);
	});

	it('equips known items in slot order, without the tabard', async () => {
		const parsed = await imported();
		expect(parsed.equipmentSpec!.items.map(item => item.id)).toEqual([1, 8, 12, 13]);
		expect(parsed.equipmentSpec!.items[0].enchant).toBe(2588);
		expect(parsed.missingItems).toEqual([404]);
	});

	// 2588 exists for the head, so the legs' copy is one the gear lookup would drop without a word.
	it('reports an enchant the item cannot take, and leaves it off', async () => {
		const parsed = await imported();
		expect(parsed.equipmentSpec!.items[1].enchant).toBe(0);
		expect(parsed.missingEnchants).toEqual([2588]);
	});

	// The gear lookup takes the first free slot an item fits, so the off hand would move into the main hand.
	it('leaves the off hand out with a missing main hand', async () => {
		const parsed = await imported({
			items: [
				{ slot: 'MAIN_HAND', id: 405 },
				{ slot: 'OFF_HAND', id: 20 },
			],
		});
		expect(parsed.equipmentSpec!.items).toEqual([]);
		expect(parsed.missingItems).toEqual([405, 20]);
	});

	it('places talents by spell id or definition id, with the rank clamped to the talent', async () => {
		const parsed = await imported();
		expect(parsed.talentsStr).toBe(`${wandSpecialization.maxPoints}3-1`);
		expect(parsed.talentsMatchTrees).toBe(true);
		expect(parsed.missingTalents).toEqual(['spell 424242', 'talent 7']);
	});

	// A spell id names one talent, so it wins over a talent id that points elsewhere.
	it('prefers a spell id match over an earlier talent with that definition id', async () => {
		const parsed = await imported({ talents: [{ spellId: firstFire.spellId, talentId: wandSpecialization.definitionId!, rank: 1 }] });
		expect(parsed.talentsStr).toBe('-1');
	});

	it('leaves the saved talents alone when the Armory gave none', async () => {
		const parsed = await imported({ talents: [] });
		expect(parsed.talentsMatchTrees).toBe(false);
	});

	it('keeps the professions the sim knows', async () => {
		const parsed = await imported();
		expect(parsed.professions).toEqual([Profession.Engineering]);
	});

	it('rejects a race the sim does not have', async () => {
		stubWorker({ ...character, raceName: 'Vulpera' });
		await expect(importArmoryCharacter(hostAt(), lookup)).rejects.toThrow('import.errors.cannot_parse_race');
	});

	it('rejects a class the sim does not have', async () => {
		stubWorker({ ...character, classId: 99 });
		await expect(importArmoryCharacter(hostAt(), lookup)).rejects.toThrow('import.errors.cannot_parse_class');
	});
});

describe('importArmoryFromLink', () => {
	afterEach(() => window.history.replaceState(null, '', '/'));

	it('imports the linked character and drops the param from the address', async () => {
		window.history.replaceState(null, '', '/?i=rgt&armory=US/Erlyn%20Farthing');
		const fetchMock = stubWorker(character);

		importArmoryFromLink(hostAt(window.location.search));

		expect(window.location.search).toBe('?i=rgt');
		await vi.waitFor(() => expect(finishIndividualImport).toHaveBeenCalled());
		expect(fetchMock).toHaveBeenCalledWith('http://localhost:8787/character/us/Erlyn-Farthing');
	});

	it('still reads a link from before Forever dropped realms', async () => {
		const fetchMock = stubWorker(character);
		importArmoryFromLink(hostAt('?armory=us/ClassicBetaPvE2/Erlyn-Farthing'));
		await vi.waitFor(() => expect(finishIndividualImport).toHaveBeenCalled());
		expect(fetchMock).toHaveBeenCalledWith('http://localhost:8787/character/us/Erlyn-Farthing');
	});

	it('checks the ruleset a link names', async () => {
		const fetchMock = stubWorker(character);
		importArmoryFromLink(hostAt('?armory=us/pvp/Erlyn-Farthing'));
		await vi.waitFor(() => expect(toasts).toEqual([{ variant: 'error', body: 'import.error import.armory.errors.wrong_ruleset' }]));
		expect(fetchMock).toHaveBeenCalledWith('http://localhost:8787/character/us/Erlyn-Farthing');
		expect(finishIndividualImport).not.toHaveBeenCalled();
	});

	it('shows a failed import as an error', async () => {
		stubWorker({}, 404);
		importArmoryFromLink(hostAt('?armory=us/No-Body'));
		await vi.waitFor(() => expect(toasts).toEqual([{ variant: 'error', body: 'import.error import.armory.errors.not_found' }]));
	});

	it.each(['', '?armory=us', '?armory=us/Erlyn', '?armory=xx/Erlyn-Farthing', '?armory=us/a/b/Erlyn-Farthing'])('ignores %j', search => {
		const fetchMock = stubWorker(character);
		importArmoryFromLink(hostAt(search));
		expect(fetchMock).not.toHaveBeenCalled();
	});
});
