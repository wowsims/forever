// The gear planner hash is Wowhead's own format. A link the gear planner made pins the reader to it, and the round
// trips check that every field the importer hands on comes back out of the link the exporter built.
import { Class, ItemSlot, ItemSpec, Race } from '@generated/proto/common';
import { WOWHEAD_DOMAIN } from '@sim/proto/wowhead';
import { fakeHost } from '@testing/sim/fake_host';
import { describe, expect, it, vi } from 'vitest';

import { WOWHEAD_GEAR_PLANNER_EXPORTER } from '../exporters/wowhead_gear_planner';
import type { IndividualImport } from './finish_individual_import';
import { WOWHEAD_GEAR_PLANNER_IMPORTER, WOWHEAD_SLOT_IDS } from './wowhead_gear_planner';

vi.mock('@i18n/config', () => ({ default: { t: (key: string) => key } }));

const imported = vi.hoisted(() => [] as Array<IndividualImport>);
vi.mock('./finish_individual_import', () => ({
	finishIndividualImport: async (_host: unknown, parsed: IndividualImport) => {
		imported.push(parsed);
	},
}));

interface Equipped {
	id: number;
	enchantSpellId?: number;
	applySpellIds?: number[];
	randomSuffix?: number;
}

interface Exported {
	className?: string;
	race?: Race;
	talents?: string;
	gear?: Partial<Record<ItemSlot, Equipped>>;
}

const exportLink = ({ className = 'Warrior', race = Race.RaceHuman, talents = '', gear = {} }: Exported) =>
	WOWHEAD_GEAR_PLANNER_EXPORTER.getData(
		fakeHost({
			player: {
				getPlayerClass: () => ({ friendlyName: className }),
				getRace: () => race,
				getTalentsString: () => talents,
				getGear: () => ({
					getItemSlots: () => Object.keys(gear).map(Number) as Array<ItemSlot>,
					getEquippedItem: (slot: ItemSlot) => {
						const item = gear[slot];
						if (!item) return null;
						return {
							id: item.id,
							_enchant: item.enchantSpellId ? { spellId: item.enchantSpellId, applySpellIds: item.applySpellIds ?? [] } : null,
							_randomSuffix: item.randomSuffix ? { id: item.randomSuffix } : null,
						};
					},
				}),
			},
		}),
		{} as never,
	);

// Every item is known, and an enchant spell maps to the effect id one above it.
const importHost = fakeHost({
	sim: { db: { getItemById: () => ({}), enchantSpellIdToEnchant: (spellId: number) => ({ effectId: spellId + 1 }) } },
});

const importLink = async (url: string): Promise<IndividualImport> => {
	imported.length = 0;
	await WOWHEAD_GEAR_PLANNER_IMPORTER.onImport(importHost, url);
	return imported[0];
};

const PLANNER_ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_';

// A number as the gear planner writes it: its leading bits say how many characters follow.
const plannerNumber = (value: number): number[] => {
	let lead = 0;
	for (let length = 1; ; length++) {
		if (value < 1 << (5 * length)) {
			const chars = Array.from({ length }, (_, n) => (value >> (6 * (length - 1 - n))) & 63);
			chars[0] |= lead;
			return chars;
		}
		value -= 1 << (5 * length);
		lead = (64 | lead) >> 1;
	}
};

const plannerHash = (chars: number[]) => chars.map(char => PLANNER_ALPHABET[char]).join('');

// An Elemental Shaman in the sim's default gear, from the Forever gear planner.
const ELEMENTAL_LINK = `https://www.wowhead.com/${WOWHEAD_DOMAIN}/gear-planner/shaman/windshaper-skyborne/FQBgcQ8Bfy54KvrgJI4kvgBDgLGvgakgdAQBB4vKa1UcBC1Nj8AosBAD4vKbBF48HZ8AqFSAG4vKgBH41Ym1UcBI4vKf8AqFSBJ4vKZ8AhvwBK4vKe8AollAL46P2AM1MjAN46QWAO0QHBP46P713cBQzJR8AhfcAS1Z_A`;

// Item id and enchant spell, in slot id order.
const ELEMENTAL_ITEMS: Array<[number, number?]> = [
	[227002, 22844],
	[22403, 1249057],
	[227003],
	[280057, 1254770],
	[227008],
	[252486, 22844],
	[227007, 1254770],
	[227001, 1220624],
	[227006, 1248645],
	[272406],
	[22339],
	[272438],
	[18471],
	[272411, 25084],
	[13937, 1219580],
	[23199],
];

const roundTrip = async (exported: Exported) => importLink(await exportLink(exported));

describe('the Wowhead gear planner link', () => {
	it('carries class and race in the path', async () => {
		const parsed = await roundTrip({ className: 'Hunter', race: Race.RaceNightElf });
		expect(parsed.charClass).toBe(Class.ClassHunter);
		expect(parsed.race).toBe(Race.RaceNightElf);
	});

	it.each([Race.RaceHighOrderSkyborne, Race.RaceWindshaperSkyborne])('round-trips the multi-word race %s', async race => {
		expect((await roundTrip({ race })).race).toBe(race);
	});

	it('round-trips the three-tree talent string', async () => {
		const parsed = await roundTrip({ talents: '05002001-055000025-05032' });
		expect(parsed.talentsStr).toBe('05002001-055000025-05032');
	});

	// An empty talent string writes three separators and nothing else, and must not come back as '---'.
	it('reads an empty talent string back as empty', async () => {
		const parsed = await roundTrip({ talents: '' });
		expect(parsed.talentsStr).toBe('');
	});

	it('round-trips an item with an enchant and a random suffix', async () => {
		const parsed = await roundTrip({
			talents: '05002001',
			gear: { [ItemSlot.ItemSlotHead]: { id: 29011, enchantSpellId: 28909, randomSuffix: -5 } },
		});
		expect(parsed.equipmentSpec?.items).toEqual([ItemSpec.create({ id: 29011, enchant: 28910, randomSuffix: -5 })]);
	});

	it('writes the spell that puts an enchant on, where it differs from the one it grants', async () => {
		const parsed = await roundTrip({ gear: { [ItemSlot.ItemSlotHead]: { id: 227002, enchantSpellId: 22843, applySpellIds: [22844] } } });
		expect(parsed.equipmentSpec?.items).toEqual([ItemSpec.create({ id: 227002, enchant: 22845 })]);
	});

	it('reads the gear, talents and race of a link the Forever gear planner made', async () => {
		const parsed = await importLink(ELEMENTAL_LINK);
		expect(parsed.charClass).toBe(Class.ClassShaman);
		expect(parsed.race).toBe(Race.RaceWindshaperSkyborne);
		expect(parsed.level).toBe(60);
		expect(parsed.talentsStr).toBe('5500331023001351-05500001-053');
		expect(parsed.talentsMatchTrees).toBe(true);
		expect(parsed.equipmentSpec?.items.map(item => [item.id, item.enchant])).toEqual(ELEMENTAL_ITEMS.map(([id, spell]) => [id, spell ? spell + 1 : 0]));
		expect(parsed.missingEnchants).toEqual([]);
	});

	// Two gems and a second enchant, built as the gear planner writes them.
	it('skips the gems, upgrade and reforge an item holds', async () => {
		const flags = 128 | 64 | 32 | (2 << 2) | 2;
		const chars = [5, ...plannerNumber(16), 0, ...plannerNumber(60), 0, 0, 0, 0, 0, ...plannerNumber(2)];
		chars.push(...[flags, 1, 227002, (5 << 1) | 1, 3, 77, 24027, 24061, 22844, 1219580].flatMap(plannerNumber));
		chars.push(...[0, 16, 13937].flatMap(plannerNumber));

		const parsed = await importLink(`https://www.wowhead.com/${WOWHEAD_DOMAIN}/gear-planner/shaman/windshaper-skyborne/${plannerHash(chars)}`);

		expect(parsed.equipmentSpec?.items).toEqual([ItemSpec.create({ id: 227002, enchant: 22845, randomSuffix: -5 }), ItemSpec.create({ id: 13937 })]);
	});

	// The byte form, which a link made before version 5 holds, at version 4 with three-byte ids.
	it('reads a link in the byte form', async () => {
		const id3 = (id: number) => [id >> 16, (id >> 8) & 255, id & 255];
		const bytes = [4, 60, 2, 0x05, 0xff, 0, WOWHEAD_SLOT_IDS[ItemSlot.ItemSlotHead] | 128, ...id3(227002), ...id3(22844), 16, ...id3(13937)];
		const hash = btoa(String.fromCharCode(...bytes))
			.replace(/\+/g, '-')
			.replace(/\//g, '_')
			.replace(/=+$/, '');

		const parsed = await importLink(`https://www.wowhead.com/${WOWHEAD_DOMAIN}/gear-planner/warrior/human/${hash}`);

		expect(parsed.talentsStr).toBe('05');
		expect(parsed.talentsMatchTrees).toBe(false);
		expect(parsed.equipmentSpec?.items).toEqual([ItemSpec.create({ id: 227002, enchant: 22845 }), ItemSpec.create({ id: 13937 })]);
	});

	// The largest count five characters hold; reading that many empty items takes seconds.
	it('stops reading items where the link ends, whatever count it states', { timeout: 1000 }, async () => {
		const chars = [5, ...plannerNumber(16), 0, ...plannerNumber(60), 0, 0, 0, 0, 0, ...plannerNumber(34636830)];
		chars.push(...[0, 16, 13937].flatMap(plannerNumber));

		const parsed = await importLink(`https://www.wowhead.com/${WOWHEAD_DOMAIN}/gear-planner/shaman/windshaper-skyborne/${plannerHash(chars)}`);

		expect(parsed.equipmentSpec?.items).toEqual([ItemSpec.create({ id: 13937 })]);
	});

	it('rejects a link in a format newer than version 5', async () => {
		await expect(importLink(`https://www.wowhead.com/${WOWHEAD_DOMAIN}/gear-planner/warrior/human/GAAA`)).rejects.toThrow(
			'import.wowhead.error_unknown_version',
		);
	});

	it('round-trips a bare item, leaving the optional fields off', async () => {
		const parsed = await roundTrip({ talents: '05002001', gear: { [ItemSlot.ItemSlotMainHand]: { id: 28773 } } });
		expect(parsed.equipmentSpec?.items).toEqual([ItemSpec.create({ id: 28773 })]);
	});

	// The ranged slot is slot id 18, and the last one the picker offers.
	it('round-trips a full seventeen-slot set, ranged included, in slot id order', async () => {
		const slots = (Object.keys(WOWHEAD_SLOT_IDS).map(Number) as Array<ItemSlot>).sort((a, b) => WOWHEAD_SLOT_IDS[a] - WOWHEAD_SLOT_IDS[b]);
		const gear = Object.fromEntries(slots.map((slot, index) => [slot, { id: 28000 + index * 37 }]));
		const parsed = await roundTrip({ talents: '05002001', gear });
		expect(slots).toHaveLength(17);
		expect(parsed.equipmentSpec?.items.map(item => item.id)).toEqual(slots.map((_, index) => 28000 + index * 37));
	});

	it('rejects a link that is not a gear planner link', async () => {
		await expect(importLink('https://www.wowhead.com/item=29011')).rejects.toThrow('import.wowhead.error_invalid_url');
	});

	it('rejects a gear planner link with no hash', async () => {
		await expect(importLink(`https://www.wowhead.com/${WOWHEAD_DOMAIN}/gear-planner/warrior/human`)).rejects.toThrow('import.wowhead.error_invalid_url');
	});
});
