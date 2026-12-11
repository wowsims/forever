import { saveEnchantPreset, setEnchantPresetChecked } from '@features/enchant-presets/model/enchant_presets';
import { BulkEnchantSlotOptions, PrecisionMetric } from '@generated/proto/api';
import { ArmorType, Class, Faction, ItemRandomSuffix, ItemSlot, ItemSpec, ItemType } from '@generated/proto/common';
import { ContentPhase, DatabaseFilters, DungeonDifficulty, UIEnchant, type UIItem } from '@generated/proto/ui';
import { Player } from '@sim/player/player';
import { Gear } from '@sim/proto/gear';
import { bulkState, loadStoredBulkDropsSettings } from '@sim/settings/bulk_settings';
import { ROUND_DEFAULT_TARGET_ERROR_PCT } from '@sim/wasm/rounds_constants_auto_gen';
import { makeBulkPlayer } from '@testing/sim/bulk_player';
import { dropSource } from '@testing/storybook/fixtures/bulk-drops';
import { makeEquippedItem } from '@testing/storybook/fixtures/gear';
import { makeUIItem } from '@testing/storybook/fixtures/protos';
import { beforeEach, describe, expect, it } from 'vitest';

import { dropsDefaultFilters, dropsHiddenIds } from './filters';
import {
	dropsRequestSettings,
	dropsSetupFor,
	setDropsCombinedGain,
	setDropsExcluded,
	setDropsFilters,
	setDropsItemOrder,
	setDropsItemsSelected,
	setDropsMetric,
	setDropsOrder,
	setDropsSources,
	setDropsTarget,
	setDropsView,
} from './settings';

const DRAKKISATH = 'drop:1583:10363';
const WYRMTHALAK = 'drop:1583:9568';
const CLOAK_AGILITY = 849;
const CLOAK_ARMOR = 884;

const drop = (npcId: number, zoneId = 1583) => dropSource(zoneId, npcId, DungeonDifficulty.DifficultyDungeon);

const item = (id: number, type: ItemType, npcId = 10363, fields: Partial<UIItem> = {}): UIItem =>
	makeUIItem({
		id,
		name: `Item ${id}`,
		type,
		armorType: ArmorType.ArmorTypePlate,
		phase: ContentPhase.ContentPhase1,
		sources: [drop(npcId)],
		ilvl: 60,
		...fields,
	});

const CLOAK = item(101, ItemType.ItemTypeBack);
const CHEST = item(205, ItemType.ItemTypeChest);
const WORN_HELM = item(150, ItemType.ItemTypeHead);
const BOOTS = item(310, ItemType.ItemTypeFeet, 9568, { ilvl: 25 });
const ITEMS = [CHEST, WORN_HELM, CLOAK, BOOTS];

let player: Player<any>;
let filters: DatabaseFilters;
let items: UIItem[];

beforeEach(() => {
	filters = DatabaseFilters.create();
	items = ITEMS;
	player = makeBulkPlayer({
		getGear: () => new Gear({ [ItemSlot.ItemSlotHead]: makeEquippedItem({ item: WORN_HELM }) }),
		getFaction: () => Faction.Alliance,
		getSpec: () => player.getPlayerSpec().specID,
		getClass: () => player.getPlayerSpec().classID,
		getEnchants: (slot: ItemSlot) =>
			slot === ItemSlot.ItemSlotBack ? [UIEnchant.create({ effectId: CLOAK_AGILITY }), UIEnchant.create({ effectId: CLOAK_ARMOR })] : [],
		sim: {
			getPhase: () => ContentPhase.ContentPhase1,
			getFilters: () => filters,
			db: { getAllItems: () => items, getZone: () => undefined, getNpc: () => undefined, getRepFaction: () => undefined },
		},
	});
	saveEnchantPreset(player, { name: 'Agility', slots: [{ slot: ItemSlot.ItemSlotBack, effectIds: [CLOAK_AGILITY] }] });
	saveEnchantPreset(player, { name: 'Armor', slots: [{ slot: ItemSlot.ItemSlotBack, effectIds: [CLOAK_ARMOR] }] });
});

const sentIds = () => dropsRequestSettings(player).items.map(spec => spec.id);
const settingsVersion = () => bulkState(player).v.settings;

describe('dropsRequestSettings', () => {
	it('sends the selected items sorted, one change at a time, with the enchant pool of the presets Gear has ticked', () => {
		setDropsSources(player, [DRAKKISATH]);
		setEnchantPresetChecked(player, 'Agility', true);

		const settings = dropsRequestSettings(player);

		expect(settings.items.map(spec => spec.id)).toEqual([101, 205]);
		expect(settings.singleChange).toBe(true);
		expect(settings.enchants).toEqual([BulkEnchantSlotOptions.create({ slot: ItemSlot.ItemSlotBack, effectIds: [CLOAK_AGILITY] })]);
		expect(settings.freezeRingSlot).toBe(0);
	});

	it('sends nothing worn and nothing the user deselected', () => {
		setDropsSources(player, [DRAKKISATH, WYRMTHALAK]);
		setDropsItemsSelected(player, [205], false);

		expect(dropsSetupFor(player).list.items.map(entry => [entry.item.id, entry.worn, entry.excluded])).toEqual([
			[101, false, false],
			[150, true, false],
			[205, false, true],
			[310, false, false],
		]);
		expect(sentIds()).toEqual([101, 310]);
	});

	it('sends a random-suffix item with the suffix the EP weights rate highest, and follows a change of them', () => {
		const monkey = ItemRandomSuffix.create({ id: 1, name: 'of the Monkey' });
		const bear = ItemRandomSuffix.create({ id: 2, name: 'of the Bear' });
		const ring = item(400, ItemType.ItemTypeFinger, 10363, { armorType: ArmorType.ArmorTypeUnknown, randomSuffixOptions: [monkey.id, bear.id] });
		items = [...ITEMS, ring];
		const suffixEp = new Map([
			[monkey.id, 2],
			[bear.id, 1],
		]);
		Object.assign(player, {
			getRandomSuffixes: Player.prototype.getRandomSuffixes,
			getBestRandomSuffix: Player.prototype.getBestRandomSuffix,
			computeRandomSuffixEP: (suffix: ItemRandomSuffix) => suffixEp.get(suffix.id)!,
		});
		Object.assign(player.sim.db, { getRandomSuffixById: (id: number) => [monkey, bear].find(suffix => suffix.id === id) });
		setDropsSources(player, [DRAKKISATH]);
		const sentRing = () => dropsRequestSettings(player).items.find(spec => spec.id === ring.id);

		expect(sentRing()).toEqual(ItemSpec.create({ id: ring.id, randomSuffix: monkey.id }));
		suffixEp.set(bear.id, 3);
		expect(sentRing()).toEqual(ItemSpec.create({ id: ring.id, randomSuffix: bear.id }));
	});
});

describe('dropsSetupFor and the gear picker’s level filters', () => {
	it('lists and sends every item whatever Min ilvl, Max ilvl and Required level the gear picker sets', () => {
		filters.minIlvl = 30;
		filters.maxIlvl = 30;
		filters.maxRequiredLevel = 10;
		setDropsSources(player, [DRAKKISATH, WYRMTHALAK]);

		const { tree, list } = dropsSetupFor(player);

		expect([tree.flatMap(node => node.leafKeys), list.items.map(entry => entry.item.id), sentIds()]).toEqual([
			[DRAKKISATH, WYRMTHALAK],
			[101, 150, 205, 310],
			[101, 205, 310],
		]);
	});
});

describe('dropsSetupFor level 45 cutoff', () => {
	it('exposes the level of every dungeon the database holds, the cut ones too', () => {
		items = [...ITEMS, item(400, ItemType.ItemTypeLegs, 2748, { sources: [drop(2748, 1337)], reqLvl: 44 })];

		expect(dropsSetupFor(player).dungeonLevels.get(1337)).toBe(44);
	});

	const ULDAMAN = 1337;
	const ARCHAEDAS = 'drop:1337:2748';
	const MARAUDON = 2100;
	const PRINCESS = 'drop:2100:12201';
	const leafKeys = () => dropsSetupFor(player).tree.flatMap(node => node.leafKeys);

	it('leaves a dungeon whose loot needs at most level 44 out of the tree, and a stored selection of it sends nothing', () => {
		items = [
			...ITEMS,
			item(400, ItemType.ItemTypeLegs, 2748, { sources: [drop(2748, ULDAMAN)], reqLvl: 44 }),
			item(401, ItemType.ItemTypeWrist, 2748, { sources: [drop(2748, ULDAMAN), drop(9568)], reqLvl: 44 }),
		];
		setDropsSources(player, [DRAKKISATH, ARCHAEDAS]);

		expect(leafKeys()).toEqual([DRAKKISATH, WYRMTHALAK]);
		expect(sentIds()).toEqual([101, 205]);
		// The item Wyrmthalak drops too stays under him.
		setDropsSources(player, [WYRMTHALAK]);
		expect(sentIds()).toEqual([310, 401]);
	});

	it('reads a dungeon’s level from every item it drops, the ones the class leaves out included', () => {
		items = [
			...ITEMS,
			item(400, ItemType.ItemTypeLegs, 2748, { sources: [drop(2748, ULDAMAN)], reqLvl: 40 }),
			item(401, ItemType.ItemTypeChest, 2748, { sources: [drop(2748, ULDAMAN)], reqLvl: 50, classAllowlist: [Class.ClassMage] }),
			item(402, ItemType.ItemTypeLegs, 12201, { sources: [drop(12201, MARAUDON)], reqLvl: 40 }),
			item(403, ItemType.ItemTypeChest, 12201, { sources: [drop(12201, MARAUDON)], reqLvl: 50 }),
		];
		setDropsSources(player, [ARCHAEDAS, PRINCESS]);

		expect(leafKeys()).toEqual([ARCHAEDAS, DRAKKISATH, WYRMTHALAK, PRINCESS]);
		expect(sentIds()).toEqual([400, 402, 403]);
	});
});

describe('Drops setters', () => {
	const stored = () => loadStoredBulkDropsSettings(player);

	it('holds the defaults while nothing is stored', () => {
		expect(stored()).toBeNull();
		expect(bulkState(player)).toMatchObject({
			dropsSources: [],
			dropsExcluded: [],
			dropsView: 'sources',
			dropsOrder: 'recommended',
			dropsItemOrder: 'gain',
			dropsFilters: null,
			dropsCombinedGain: false,
			dropsTarget: ROUND_DEFAULT_TARGET_ERROR_PCT,
		});
	});

	it('stores every setting in one blob, so a later setter keeps the ones before', () => {
		setDropsSources(player, [DRAKKISATH]);
		setDropsExcluded(player, [205]);
		setDropsView(player, 'items');
		setDropsOrder(player, 'zone');
		setDropsItemOrder(player, 'slot');
		setDropsCombinedGain(player, true);
		setDropsTarget(player, 0.35);
		setDropsMetric(player, PrecisionMetric.PrecisionMetricTmi);
		const narrowed = DatabaseFilters.create({ ...dropsDefaultFilters(player.getPlayerClass()), minIlvl: 55 });
		setDropsFilters(player, narrowed);

		expect(stored()).toEqual({
			dropsSources: [DRAKKISATH],
			dropsExcluded: [205],
			dropsView: 'items',
			dropsOrder: 'zone',
			dropsItemOrder: 'slot',
			dropsFilters: narrowed,
			dropsCombinedGain: true,
			dropsTarget: 0.35,
			dropsMetric: PrecisionMetric.PrecisionMetricTmi,
		});
	});

	it('stores the sources, excluded ids and target, each bumping the count', () => {
		const steps: Array<[() => void, () => unknown, unknown]> = [
			[() => setDropsSources(player, [WYRMTHALAK, DRAKKISATH]), () => stored()?.dropsSources, [WYRMTHALAK, DRAKKISATH].sort()],
			[() => setDropsExcluded(player, [310, 101, 310]), () => stored()?.dropsExcluded, [101, 310]],
			[() => setDropsItemsSelected(player, [205, 101], false), () => stored()?.dropsExcluded, [101, 205, 310]],
			[() => setDropsItemsSelected(player, [101], true), () => stored()?.dropsExcluded, [205, 310]],
			[() => setDropsTarget(player, 0.5), () => stored()?.dropsTarget, 0.5],
		];
		for (const [step, stored, expected] of steps) {
			const before = settingsVersion();
			step();
			expect(stored()).toEqual(expected);
			expect(settingsVersion()).toBe(before + 1);
		}
		const { dropsSources, dropsExcluded } = bulkState(player);
		expect([dropsSources, dropsExcluded]).toEqual([[DRAKKISATH, WYRMTHALAK].sort(), [205, 310]]);
	});

	it('stores the view without recounting', () => {
		const before = settingsVersion();
		setDropsView(player, 'items');
		expect([bulkState(player).dropsView, stored()?.dropsView, settingsVersion()]).toEqual(['items', 'items', before]);
	});

	it('stores the Sources order without recounting', () => {
		const before = settingsVersion();
		setDropsOrder(player, 'upgrades');
		expect([bulkState(player).dropsOrder, stored()?.dropsOrder, settingsVersion()]).toEqual(['upgrades', 'upgrades', before]);
	});

	it('stores the Items order without recounting', () => {
		const before = settingsVersion();
		setDropsItemOrder(player, 'slot');
		expect([bulkState(player).dropsItemOrder, stored()?.dropsItemOrder, settingsVersion()]).toEqual(['slot', 'slot', before]);
	});

	it('stores the Combined gain tick without recounting', () => {
		const before = settingsVersion();
		setDropsCombinedGain(player, true);
		expect([bulkState(player).dropsCombinedGain, stored()?.dropsCombinedGain, settingsVersion()]).toEqual([true, true, before]);
	});

	it('stores no filters until they are set, then stores them without recounting', () => {
		expect(bulkState(player).dropsFilters).toBeNull();

		const before = settingsVersion();
		const narrowed = DatabaseFilters.create({ ...dropsDefaultFilters(player.getPlayerClass()), armorTypes: [ArmorType.ArmorTypeMail], minIlvl: 55 });
		setDropsFilters(player, narrowed);

		expect([bulkState(player).dropsFilters, stored()?.dropsFilters, settingsVersion()]).toEqual([narrowed, narrowed, before]);
	});
});

describe('Drops filters', () => {
	it('leave a selected item the filters hide in the request', () => {
		setDropsSources(player, [DRAKKISATH]);
		const sent = sentIds();
		expect(sent).toContain(CHEST.id);

		setDropsFilters(player, DatabaseFilters.create({ ...dropsDefaultFilters(player.getPlayerClass()), armorTypes: [ArmorType.ArmorTypeMail] }));

		expect(dropsHiddenIds(dropsSetupFor(player).list, bulkState(player).dropsFilters!).has(CHEST.id)).toBe(true);
		expect(sentIds()).toEqual(sent);
	});
});
