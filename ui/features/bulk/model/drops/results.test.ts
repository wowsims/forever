import { Faction, HandType, ItemSlot, ItemType } from '@generated/proto/common';
import { type UIItem, UIItem_FactionRestriction, UIItemSource } from '@generated/proto/ui';
import type { BulkDropsCombined, BulkRankedResult, BulkResults, TopGearResult } from '@sim/bulk/types';
import { BulkSimItemSlot } from '@sim/bulk/utils';
import type { Database } from '@sim/proto/database';
import { Gear } from '@sim/proto/gear';
import { ROUND_Z95 } from '@sim/wasm/rounds_constants_auto_gen';
import { CURRENT_ROTATION_SETUP, CURRENT_TALENT_SETUP } from '@testing/storybook/fixtures/bulk-compare';
import {
	BARTHILAS,
	BLACKROCK_SPIRE,
	DRAKKISATH,
	DROPS_CURRENT_DPS,
	DROPS_ITERATIONS,
	dropsMetrics,
	dropsNamesFixture,
	dropSource,
	REND,
	RIVENDARE,
	STRATHOLME,
	wearingFrom,
	WYRMTHALAK,
} from '@testing/storybook/fixtures/bulk-drops';
import { makeUIItem } from '@testing/storybook/fixtures/protos';
import { describe, expect, it } from 'vitest';

import { rankEncounterResults } from '../results/results';
import { baselineSignificance } from '../results/tie_chains';
import { wornIdSet } from './items';
import {
	dropsCombinedView,
	dropsGap,
	dropsItemChains,
	dropsItemName,
	dropsNewItem,
	dropsOrderedGroups,
	dropsRowDetails,
	dropsRowDps,
	dropsRunGroups,
	dropsSlotSections,
	type DropsSourceGroup,
	dropsSourceText,
	dropsStale,
	dropsSummary,
} from './results';
import { dropsSourceLabel } from './sources';

const REND_KEY = `drop:${BLACKROCK_SPIRE}:${REND}`;
const RIVENDARE_KEY = `drop:${STRATHOLME}:${RIVENDARE}`;
const DRAKKISATH_KEY = `drop:${BLACKROCK_SPIRE}:${DRAKKISATH}`;
const WYRMTHALAK_KEY = `drop:${BLACKROCK_SPIRE}:${WYRMTHALAK}`;
const BARTHILAS_KEY = `drop:${STRATHOLME}:${BARTHILAS}`;
// Barthilas is ticked now but was not when the run started.
const RUN_SOURCES: ReadonlySet<string> = new Set([REND_KEY, RIVENDARE_KEY, DRAKKISATH_KEY, WYRMTHALAK_KEY]);

const item = (id: number, type: ItemType, sources: UIItemSource[] = [], handType = HandType.HandTypeUnknown) =>
	makeUIItem({ id, name: `Item ${id}`, type, handType, sources });

const WORN_MAIN_HAND = item(1, ItemType.ItemTypeWeapon, [], HandType.HandTypeOneHand);
const WORN_OFF_HAND = item(2, ItemType.ItemTypeWeapon, [], HandType.HandTypeOneHand);
const WORN_GLOVES = item(3, ItemType.ItemTypeHands, [dropSource(BLACKROCK_SPIRE, REND)]);
const WORN_RING_1 = item(4, ItemType.ItemTypeFinger);
const WORN_RING_2 = item(5, ItemType.ItemTypeFinger);
const FELSTRIKER = item(101, ItemType.ItemTypeWeapon, [dropSource(BLACKROCK_SPIRE, REND), dropSource(STRATHOLME, RIVENDARE)], HandType.HandTypeOneHand);
const GLOVES = item(102, ItemType.ItemTypeHands, [dropSource(BLACKROCK_SPIRE, REND)]);
const RING = item(103, ItemType.ItemTypeFinger, [dropSource(BLACKROCK_SPIRE, REND)]);
const TWO_HANDER = item(105, ItemType.ItemTypeWeapon, [dropSource(STRATHOLME, RIVENDARE)], HandType.HandTypeTwoHand);
const CHEST = item(106, ItemType.ItemTypeChest, [dropSource(BLACKROCK_SPIRE, DRAKKISATH)]);
const HELM = item(107, ItemType.ItemTypeHead, [dropSource(STRATHOLME, BARTHILAS)]);
const BELT = item(108, ItemType.ItemTypeWaist, [dropSource(BLACKROCK_SPIRE, WYRMTHALAK)]);
const CLOAK = item(109, ItemType.ItemTypeBack, [dropSource(BLACKROCK_SPIRE, WYRMTHALAK)]);

const ITEMS = new Map<number, UIItem>(
	[WORN_MAIN_HAND, WORN_OFF_HAND, WORN_GLOVES, WORN_RING_1, WORN_RING_2, FELSTRIKER, GLOVES, RING, TWO_HANDER, CHEST, HELM, BELT, CLOAK].map(entry => [
		entry.id,
		entry,
	]),
);
const itemById = (id: number) => ITEMS.get(id);
const names = dropsNamesFixture();

// A database of `items`, every one at level 60 so the level cutoff keeps their sources, naming zones and bosses as `names` does.
const dropsDb = (items: readonly UIItem[]) => {
	const all = items.map(entry => ({ ...entry, reqLvl: 60 }));
	return {
		getAllItems: () => all,
		getItemById: (id: number) => all.find(entry => entry.id === id),
		getZone: (id: number) => ({ name: names.zone(id) }),
		getNpc: (id: number) => ({ name: names.npc(id) }),
		getRepFaction: () => undefined,
	} as unknown as Database;
};
const DB = dropsDb([...ITEMS.values()]);

const CURRENT_GEAR = wearingFrom(new Gear({}))({
	[ItemSlot.ItemSlotMainHand]: WORN_MAIN_HAND,
	[ItemSlot.ItemSlotOffHand]: WORN_OFF_HAND,
	[ItemSlot.ItemSlotHands]: WORN_GLOVES,
	[ItemSlot.ItemSlotFinger1]: WORN_RING_1,
	[ItemSlot.ItemSlotFinger2]: WORN_RING_2,
});
const wearing = wearingFrom(CURRENT_GEAR);

// A dual wielder's single-change rows: Felstriker in the main hand moves the worn main hand to the off hand.
const FELSTRIKER_GEAR = wearing({ [ItemSlot.ItemSlotMainHand]: FELSTRIKER, [ItemSlot.ItemSlotOffHand]: WORN_MAIN_HAND });
const TWO_HANDER_GEAR = wearing({ [ItemSlot.ItemSlotMainHand]: TWO_HANDER, [ItemSlot.ItemSlotOffHand]: null });

// A row paired with the baseline at an error of `error`, its paired difference the gap to the current gear's DPS.
const paired = (gear: Gear, avg: number, extra: Partial<TopGearResult> = {}, error = 1): TopGearResult => ({
	gear,
	dpsMetrics: dropsMetrics(avg),
	pairedErrorToBaseline: error,
	pairedDpsDiffToBaseline: avg - DROPS_CURRENT_DPS,
	...extra,
});

const rank = (rows: TopGearResult[]) =>
	rankEncounterResults(
		[
			{
				reference: true,
				talents: CURRENT_TALENT_SETUP,
				rotation: CURRENT_ROTATION_SETUP,
				settings: null,
				setups: null,
				result: { referenceDpsMetrics: dropsMetrics(DROPS_CURRENT_DPS), topGearResults: rows, iterations: DROPS_ITERATIONS, metrics: {} },
			},
		],
		CURRENT_GEAR,
		0,
	);

// The gloves and the two-hander carry no tie group, as the cache's rows do, and the gloves sit above the current gear.
// Drakkisath's chest sits inside its paired error, and Barthilas' helm upgrades but its source was not ticked when the
// run started.
const RESULTS = rank([
	paired(wearing({ [ItemSlot.ItemSlotFinger1]: RING }), 767.5, { tieGroup: 1 }),
	paired(FELSTRIKER_GEAR, 765, { tieGroup: 2 }),
	paired(wearing({ [ItemSlot.ItemSlotFinger2]: RING }), 762.1, { tieGroup: 3 }),
	paired(wearing({ [ItemSlot.ItemSlotChest]: CHEST }), 758, { tieGroup: 4 }, 10),
	paired(wearing({ [ItemSlot.ItemSlotWaist]: BELT }), 756, { tieGroup: 5 }),
	paired(wearing({ [ItemSlot.ItemSlotHead]: HELM }), 755, { tieGroup: 6 }),
	paired(wearing({ [ItemSlot.ItemSlotHands]: GLOVES }), 760),
	paired(TWO_HANDER_GEAR, 740),
]);
const CURRENT = RESULTS.originalGearResults;
// The run's items and cards, from the sources ticked when it started.
const runOf = (results: BulkResults, runSources: ReadonlySet<string> = RUN_SOURCES) => dropsRunGroups(DB, results, [...runSources], Faction.Alliance);
const { items: ITEM_RESULTS, groups: GROUPS } = runOf(RESULTS);

const avgs = (chains: TopGearResult[][]) => chains.flat().map(row => row.dpsMetrics.avg);

const chainOptions = { groups: GROUPS };

describe('dropsNewItem', () => {
	it('finds the new item of a row that moved the worn main hand to the off hand', () => {
		expect(dropsNewItem(FELSTRIKER_GEAR, wornIdSet(CURRENT_GEAR))?.id).toBe(FELSTRIKER.id);
	});

	it('finds a two-hander that replaced a dual wielder’s pair', () => {
		expect(dropsNewItem(TWO_HANDER_GEAR, wornIdSet(CURRENT_GEAR))?.id).toBe(TWO_HANDER.id);
		expect(dropsNewItem(CURRENT_GEAR, wornIdSet(CURRENT_GEAR))).toBeNull();
	});
});

describe('dropsRunGroups items', () => {
	it('gathers an item’s rows into its best and its proven upgrade rows, best first', () => {
		const items = ITEM_RESULTS;
		expect(items[0].best.dpsMetrics.avg).toBe(767.5);
		expect(items[0].upgradeRows.map(row => row.dpsMetrics.avg)).toEqual([767.5, 762.1]);
		expect(items.find(entry => entry.itemId === GLOVES.id)!.upgradeRows.map(row => row.dpsMetrics.avg)).toEqual([760]);
		expect(items[0].gain).toBeCloseTo(17.5);
		expect(items.map(entry => entry.itemId)).toEqual([RING.id, FELSTRIKER.id, GLOVES.id, CHEST.id, BELT.id, HELM.id, TWO_HANDER.id]);
		expect(items.at(-1)!.gain).toBeCloseTo(-10);
		expect(items.filter(entry => entry.upgrade).every(entry => entry.gain > 0)).toBe(true);
	});

	it('keeps one row of two that show the same gear, as a trinket simmed in either empty slot reads', () => {
		const helm = () => paired(wearing({ [ItemSlot.ItemSlotHead]: HELM }), 760);
		const { items } = runOf(rank([helm(), helm()]));

		expect(items.map(entry => entry.itemId)).toEqual([HELM.id]);
		expect(items[0].upgradeRows).toHaveLength(1);
	});

	it('measures an item’s gain by its paired difference, so an upgrade never shows a loss', () => {
		const [belt] = runOf(rank([paired(wearing({ [ItemSlot.ItemSlotWaist]: BELT }), 748, { pairedDpsDiffToBaseline: 5 })])).items;
		expect([belt.upgrade, belt.gain]).toEqual([true, 5]);
	});

	it('counts an item inside the paired error of the current gear as no upgrade', () => {
		const beltAt = (avg: number) => runOf(rank([paired(wearing({ [ItemSlot.ItemSlotWaist]: BELT }), avg, {}, 1.5)])).items[0].upgrade;
		expect([beltAt(752), beltAt(756)]).toEqual([false, true]);
	});

	it('takes an item’s upgrade from the sign of its paired difference, not from the gap between the averages', () => {
		const [belt] = runOf(rank([paired(wearing({ [ItemSlot.ItemSlotWaist]: BELT }), 752, { pairedDpsDiffToBaseline: -5 })])).items;
		expect([belt.upgrade, belt.gain]).toEqual([false, -5]);
	});

	it('levels an item that sims as the current gear at no gain, whatever the averages over their own counts read', () => {
		// Its paired difference is 0 ± 0, and its average over 1,000 iterations sits 3 above the current gear's over 10,000.
		const results = rank([
			paired(wearing({ [ItemSlot.ItemSlotWaist]: BELT }), 753, { dpsMetrics: dropsMetrics(753, 1_000), pairedDpsDiffToBaseline: 0 }, 0),
		]);
		const current = results.originalGearResults;
		const [belt] = runOf(results).items;
		expect([belt.upgrade, belt.gain]).toEqual([false, 0]);
		expect(baselineSignificance(belt.best, current, DROPS_ITERATIONS)).toEqual({ z: 0, isDiff: false });
		expect(dropsRowDps(belt.best, current, DROPS_ITERATIONS)).toEqual({ avg: DROPS_CURRENT_DPS, plusMinus: 0 });
		expect(dropsItemChains(results, [belt], { source: null, groups: [] })).toHaveLength(1);
	});

	it('ranks the items, and an item’s rows, by gain, not by average', () => {
		const results = rank([
			paired(wearing({ [ItemSlot.ItemSlotFinger1]: RING }), 752, { pairedDpsDiffToBaseline: 1 }),
			paired(wearing({ [ItemSlot.ItemSlotFinger2]: RING }), 751, { pairedDpsDiffToBaseline: 6 }),
			paired(wearing({ [ItemSlot.ItemSlotWaist]: BELT }), 748, { pairedDpsDiffToBaseline: 4 }),
		]);
		const { items } = runOf(results);
		expect(items.map(entry => [entry.itemId, entry.gain])).toEqual([
			[RING.id, 6],
			[BELT.id, 4],
		]);
		expect(avgs(dropsItemChains(results, items, { source: null, groups: [] }))).toEqual([751, 748, DROPS_CURRENT_DPS]);
	});

	it('leads an item with its proven upgrade, a tied row above it no upgrade row', () => {
		const [ring] = runOf(
			rank([paired(wearing({ [ItemSlot.ItemSlotFinger1]: RING }), 770, {}, 15), paired(wearing({ [ItemSlot.ItemSlotFinger2]: RING }), 760)]),
		).items;
		expect([ring.upgrade, ring.best.dpsMetrics.avg, ring.gain]).toEqual([true, 760, 10]);
		expect(ring.upgradeRows.map(row => row.dpsMetrics.avg)).toEqual([760]);
	});
});

describe('dropsGap', () => {
	it('takes the paired difference, not the gap between the averages', () => {
		expect(dropsGap(paired(CURRENT_GEAR, 748, { pairedDpsDiffToBaseline: 5 }), CURRENT)).toBe(5);
	});

	it('measures a row with a paired error but no paired difference by the averages', () => {
		// A decoded response holds 0 for a difference the backend never set.
		expect(dropsGap(paired(CURRENT_GEAR, 760, { pairedDpsDiffToBaseline: 0 }), CURRENT)).toBe(10);
	});
});

describe('dropsRowDps', () => {
	it('shows a paired row at the current gear’s DPS plus its paired difference, ± its paired error at 95%', () => {
		expect(dropsRowDps(paired(CURRENT_GEAR, 749, { pairedDpsDiffToBaseline: 3 }, 2), CURRENT, DROPS_ITERATIONS)).toEqual({
			avg: 753,
			plusMinus: ROUND_Z95 * 2,
		});
	});

	it('shows the current gear and a row with no paired difference at their own mean and ±', () => {
		// 1.96 * 100 / sqrt(2,500), and / sqrt(10,000).
		const unpaired = dropsRowDps(
			paired(CURRENT_GEAR, 760, { dpsMetrics: dropsMetrics(760, 2_500), pairedDpsDiffToBaseline: 0 }),
			CURRENT,
			DROPS_ITERATIONS,
		);
		const current = dropsRowDps(CURRENT, CURRENT, DROPS_ITERATIONS);
		expect([unpaired.avg, current.avg]).toEqual([760, DROPS_CURRENT_DPS]);
		expect(unpaired.plusMinus).toBeCloseTo(ROUND_Z95 * 2);
		expect(current.plusMinus).toBeCloseTo(ROUND_Z95);
	});
});

describe('dropsRunGroups cards', () => {
	const group = (key: string) => GROUPS.find(entry => entry.key === key)!;

	it('puts an item with two ticked sources on both cards', () => {
		expect(group(REND_KEY).items.map(entry => entry.itemId)).toContain(FELSTRIKER.id);
		expect(group(RIVENDARE_KEY).items.map(entry => entry.itemId)).toEqual([FELSTRIKER.id, TWO_HANDER.id]);
		expect(group(RIVENDARE_KEY).label).toEqual({ label: 'Baron Rivendare', detail: 'Stratholme' });
	});

	it('groups by the sources the run started with', () => {
		expect(GROUPS.map(entry => entry.key)).not.toContain(BARTHILAS_KEY);
		const nowTicked = new Set([...RUN_SOURCES, BARTHILAS_KEY]);
		expect(runOf(RESULTS, nowTicked).groups.map(entry => entry.key)).toContain(BARTHILAS_KEY);
	});

	it('sorts the cards by best gain, the ones with no upgrade last', () => {
		// Drakkisath's chest gains more than Wyrmthalak's belt but sits inside its paired error.
		expect(GROUPS.map(entry => entry.key)).toEqual([REND_KEY, RIVENDARE_KEY, WYRMTHALAK_KEY, DRAKKISATH_KEY]);
		expect([group(DRAKKISATH_KEY).upgrades, group(DRAKKISATH_KEY).items.length, group(DRAKKISATH_KEY).wornIds]).toEqual([0, 1, []]);
	});

	it('ranks a card by its best upgrade, not by a tied row above it', () => {
		const results = rank([
			paired(wearing({ [ItemSlot.ItemSlotBack]: CLOAK }), 770, {}, 15),
			paired(wearing({ [ItemSlot.ItemSlotFinger1]: RING }), 760),
			paired(wearing({ [ItemSlot.ItemSlotWaist]: BELT }), 756),
		]);
		const { items, groups } = runOf(results);
		expect(groups.map(entry => entry.key)).toEqual([REND_KEY, WYRMTHALAK_KEY]);
		const summary = dropsSummary(results, items, groups);
		expect([summary.best?.itemId, summary.farmFirst?.key]).toEqual([RING.id, REND_KEY]);
	});

	it('counts a worn item of a ticked source in N of M without an upgrade', () => {
		const rend = group(REND_KEY);
		expect(rend.items.map(entry => entry.itemId)).toEqual([RING.id, FELSTRIKER.id, GLOVES.id]);
		expect(rend.wornIds).toEqual([WORN_GLOVES.id]);
		expect(rend.upgrades).toBe(3);
	});
});

describe('dropsItemChains', () => {
	it('lists every proven upgrade row of an item, the best row of one with none, and the current gear at its rank', () => {
		const chains = dropsItemChains(RESULTS, ITEM_RESULTS, { source: null, ...chainOptions });
		// The ring upgrades in both slots and lists both. The two-hander has one row and loses, so it lists that one.
		expect(avgs(chains)).toEqual([767.5, 765, 762.1, 760, 758, 756, 755, DROPS_CURRENT_DPS, 740]);
		expect(chains.flat()).toContain(CURRENT);
	});

	it('lists only the best row of an item none of whose rows upgrade', () => {
		const results = rank([
			paired(wearing({ [ItemSlot.ItemSlotFinger1]: RING }), 749, { pairedDpsDiffToBaseline: -1 }),
			paired(wearing({ [ItemSlot.ItemSlotFinger2]: RING }), 745, { pairedDpsDiffToBaseline: -5 }),
		]);
		const { items } = runOf(results);
		expect(avgs(dropsItemChains(results, items, { source: null, groups: [] }))).toEqual([DROPS_CURRENT_DPS, 749]);
	});

	it('narrows the chains to one source’s items, the current gear kept', () => {
		expect(avgs(dropsItemChains(RESULTS, ITEM_RESULTS, { source: RIVENDARE_KEY, ...chainOptions }))).toEqual([765, DROPS_CURRENT_DPS, 740]);
		expect(avgs(dropsItemChains(RESULTS, ITEM_RESULTS, { source: REND_KEY, ...chainOptions }))).toEqual([767.5, 765, 762.1, 760, DROPS_CURRENT_DPS]);
		// The chest's paired error ties it with the current gear once nothing ranks between them.
		const drakkisath = dropsItemChains(RESULTS, ITEM_RESULTS, { source: DRAKKISATH_KEY, ...chainOptions });
		expect(drakkisath.map(chain => chain.map(row => row.dpsMetrics.avg))).toEqual([[758, DROPS_CURRENT_DPS]]);
	});
});

describe('dropsSlotSections', () => {
	const sectionsOf = (results: BulkResults, options: { source?: string | null; canDualWield?: boolean } = {}) => {
		const { items, groups, runKeys } = runOf(results);
		return dropsSlotSections(results, items, {
			source: options.source ?? null,
			groups,
			rowDetails: dropsRowDetails(results, runKeys, names, itemById),
			canDualWield: options.canDualWield ?? true,
		});
	};
	const shape = (sections: ReturnType<typeof sectionsOf>) =>
		sections.map(({ slot, upgrades, chains }) => ({ slot, upgrades, avgs: chains.map(chain => chain.map(row => row.dpsMetrics.avg)) }));

	it('groups the shown rows by the slot group of their new item, in equipment order, best gain first, the current gear left out', () => {
		// The ring upgrades in both slots and counts once. The chest sits inside its paired error, and the two-hander loses.
		expect(shape(sectionsOf(RESULTS))).toEqual([
			{ slot: BulkSimItemSlot.ItemSlotHead, upgrades: 1, avgs: [[755]] },
			{ slot: BulkSimItemSlot.ItemSlotChest, upgrades: 0, avgs: [[758]] },
			{ slot: BulkSimItemSlot.ItemSlotHands, upgrades: 1, avgs: [[760]] },
			{ slot: BulkSimItemSlot.ItemSlotWaist, upgrades: 1, avgs: [[756]] },
			{ slot: BulkSimItemSlot.ItemSlotFinger, upgrades: 1, avgs: [[767.5], [762.1]] },
			{ slot: BulkSimItemSlot.ItemSlotHandWeapon, upgrades: 1, avgs: [[765], [740]] },
		]);
	});

	it('puts the hands apart for a class that does not dual wield', () => {
		expect(sectionsOf(RESULTS, { canDualWield: false }).map(section => section.slot)).toContain(BulkSimItemSlot.ItemSlotMainHand);
		expect(sectionsOf(RESULTS, { canDualWield: false }).map(section => section.slot)).not.toContain(BulkSimItemSlot.ItemSlotHandWeapon);
	});

	it('narrows the sections to one source’s items, and shows no section that holds none', () => {
		expect(shape(sectionsOf(RESULTS, { source: RIVENDARE_KEY }))).toEqual([
			{ slot: BulkSimItemSlot.ItemSlotHandWeapon, upgrades: 1, avgs: [[765], [740]] },
		]);
	});

	it('ties rows only within their section', () => {
		const results = rank([
			paired(wearing({ [ItemSlot.ItemSlotFinger1]: RING }), 767.5, { tieGroup: 1 }),
			paired(FELSTRIKER_GEAR, 765, { tieGroup: 1 }),
			paired(wearing({ [ItemSlot.ItemSlotFinger2]: RING }), 762.1, { tieGroup: 1 }),
		]);
		const { items } = runOf(results);
		expect(dropsItemChains(results, items, { source: null, groups: [] }).map(chain => chain.length)).toEqual([3, 1]);

		expect(shape(sectionsOf(results)).map(section => section.avgs)).toEqual([[[767.5, 762.1]], [[765]]]);
	});
});

describe('dropsSummary', () => {
	it('names the best drop and the card to farm first', () => {
		const summary = dropsSummary(RESULTS, ITEM_RESULTS, GROUPS);
		expect(summary.current).toBe(CURRENT);
		expect(summary.best?.itemId).toBe(RING.id);
		expect(summary.farmFirst?.key).toBe(REND_KEY);
		expect(summary.farmFirst?.items).toContain(summary.best);
	});

	it('names the upgrade with the largest gain as the best drop, on the best boss’s card', () => {
		// The ring ranks higher by its average, but its paired difference is the smaller one.
		const results = rank([
			paired(wearing({ [ItemSlot.ItemSlotFinger1]: RING }), 770, { pairedDpsDiffToBaseline: 4 }),
			paired(wearing({ [ItemSlot.ItemSlotWaist]: BELT }), 765),
		]);
		const { items, groups } = runOf(results);
		const summary = dropsSummary(results, items, groups);
		expect([summary.best?.itemId, summary.farmFirst?.key]).toEqual([BELT.id, WYRMTHALAK_KEY]);
		expect(summary.farmFirst?.items).toContain(summary.best);
		expect(groups.map(entry => entry.key)).toEqual([WYRMTHALAK_KEY, REND_KEY]);
	});

	it('names no best drop or card to farm first when nothing upgrades', () => {
		const results = rank([paired(wearing({ [ItemSlot.ItemSlotChest]: CHEST }), 752, {}, 1.5), paired(TWO_HANDER_GEAR, 740)]);
		const { items, groups } = runOf(results);
		expect(groups.map(entry => entry.upgrades)).toEqual([0, 0]);
		expect(dropsSummary(results, items, groups)).toEqual({ current: results.originalGearResults, best: null, farmFirst: null });
	});
});

describe('dropsRunGroups', () => {
	it('resolves items through the faction filter but not the phase filter', () => {
		const quest = (faction: Faction) =>
			UIItemSource.create({ source: { oneofKind: 'quest', quest: { id: 1, name: 'q', faction, zoneId: BLACKROCK_SPIRE } } });
		const hordeOnly = makeUIItem({ id: 201, factionRestriction: UIItem_FactionRestriction.HORDE_ONLY, sources: [dropSource(BLACKROCK_SPIRE, REND)] });
		const mixed = makeUIItem({ id: 202, sources: [quest(Faction.Horde), dropSource(BLACKROCK_SPIRE, REND)] });
		const later = makeUIItem({ id: 203, phase: 6, sources: [dropSource(BLACKROCK_SPIRE, REND)] });
		const db = dropsDb([...ITEMS.values(), hordeOnly, mixed, later]);

		const run = dropsRunGroups(db, RESULTS, [...RUN_SOURCES], Faction.Alliance);

		expect(run.itemById(hordeOnly.id)).toBeUndefined();
		expect(run.itemById(mixed.id)?.sources).toEqual([dropSource(BLACKROCK_SPIRE, REND)]);
		expect(run.itemById(later.id)).toBe(db.getItemById(later.id));
	});

	it('builds the run’s cards from the sources it started with and names them from the database', () => {
		const run = runOf(RESULTS);
		expect(run.groups.map(group => group.key)).toEqual([REND_KEY, RIVENDARE_KEY, WYRMTHALAK_KEY, DRAKKISATH_KEY]);
		expect(run.runKeys).toEqual(RUN_SOURCES);
		expect(run.names.npc(REND)).toBe(names.npc(REND));
	});
});

describe('dropsItemName', () => {
	it('names an item the lookup does not resolve by its id', () => {
		expect([dropsItemName(FELSTRIKER.id, itemById), dropsItemName(999, itemById)]).toEqual([FELSTRIKER.name, '#999']);
	});
});

describe('dropsSourceText', () => {
	it('names a drop by its boss, and any other source with its category', () => {
		const quest = `quest:${BLACKROCK_SPIRE}`;
		expect(dropsSourceText(REND_KEY, names)).toBe(names.npc(REND));
		expect(dropsSourceText(quest, names)).toBe(`${names.zone(BLACKROCK_SPIRE)} (${dropsSourceLabel(quest, names).detail})`);
	});
});

describe('dropsRowDetails', () => {
	it('finds a row’s new item, the slot it sits in, and the run’s sources of it', () => {
		const details = dropsRowDetails(RESULTS, RUN_SOURCES, names, itemById);
		const rowOf = (entry: UIItem) => RESULTS.chains.flat().find(row => dropsNewItem(row.gear, wornIdSet(CURRENT_GEAR))?.id === entry.id)!;
		const [felstriker, helm] = [rowOf(FELSTRIKER), rowOf(HELM)];

		expect(details.get(felstriker)).toEqual({
			newItem: FELSTRIKER_GEAR.getEquippedItem(ItemSlot.ItemSlotMainHand),
			slot: ItemSlot.ItemSlotMainHand,
			sources: [names.npc(REND), names.npc(RIVENDARE)],
		});
		expect(details.get(helm)!.sources).toEqual([]);
		expect(details.get(CURRENT)).toEqual({ newItem: null, slot: undefined, sources: [] });
	});
});

describe('dropsCombinedView', () => {
	it('shows a set’s DPS on the current gear’s and its gain and margin in % of its own baseline, naming its items', () => {
		const set: BulkDropsCombined = { itemIds: [FELSTRIKER.id, 999], leftOutIds: [RING.id], gain: 19, margin: 1.9, baselineDps: 760 };
		const view = dropsCombinedView(set, DROPS_CURRENT_DPS, itemById);

		expect(view).toMatchObject({ dps: DROPS_CURRENT_DPS + 19, proven: true, items: [FELSTRIKER.name, '#999'], leftOut: [RING.name] });
		expect(view.pct).toBeCloseTo(2.5);
		expect(view.marginPct).toBeCloseTo(0.25);
	});
});

describe('dropsOrderedGroups', () => {
	// A card in the zone `detail` whose items gain `gains` over the current gear and whose first `upgrades` items upgrade.
	// With no backend rank, two cards' best rows compare unpaired at ±1 DPS.
	const card = (key: string, detail: string, gains: number[], upgrades: number, extra: Partial<TopGearResult> = {}): DropsSourceGroup => ({
		key,
		label: { label: key, detail },
		items: gains.map((gain, index) => ({
			itemId: index,
			best: paired(CURRENT_GEAR, DROPS_CURRENT_DPS + gain, index === 0 ? extra : {}) as BulkRankedResult,
			upgradeRows: [],
			upgrade: index < upgrades,
			gain,
		})),
		wornIds: [],
		upgrades,
	});
	// A is 0.5 DPS above B, inside the error. B upgrades with both its items and A with one of three. C is 10 DPS below both.
	const A = card('A', 'Stratholme', [20, -5, -8], 1);
	const B = card('B', 'Blackrock Spire', [19.5, 3], 2);
	const C = card('C', 'Blackrock Spire', [10, 9, 8], 3);
	const D = card('D', 'Scholomance', [-2], 0);
	// In `dropsRunGroups`' order.
	const GROUPS = [A, B, C, D];
	const keys = (groups: DropsSourceGroup[]) => groups.map(group => group.key);
	const order = (value: Parameters<typeof dropsOrderedGroups>[1], combined: ReadonlyMap<string, BulkDropsCombined> | null = null) =>
		keys(dropsOrderedGroups(GROUPS, value, DROPS_ITERATIONS, combined));

	it('Recommended breaks a tie between two best upgrades by upgrade share, and keeps cards with no upgrade last', () => {
		expect(order('recommended')).toEqual(['B', 'A', 'C', 'D']);
	});

	it('gives the summary the Recommended order’s first card to farm first, not the card with the best gain', () => {
		expect(dropsSummary({ ...RESULTS, iterations: DROPS_ITERATIONS }, [], GROUPS).farmFirst?.key).toBe('B');
		expect(dropsSummary({ ...RESULTS, iterations: DROPS_ITERATIONS }, [], [D]).farmFirst).toBeNull();
	});

	it('Recommended keeps the gain order where the tie groups tell the two apart', () => {
		const first = card('A', 'Stratholme', [20, -5, -8], 1, { tieGroup: 1 });
		const second = card('B', 'Blackrock Spire', [19.5, 3], 2, { tieGroup: 2 });
		expect(keys(dropsOrderedGroups([first, second, C, D], 'recommended', DROPS_ITERATIONS, null))).toEqual(['A', 'B', 'C', 'D']);
	});

	it('Recommended ties each card with the card leading its run, so a card passes only the cards within the error of its gain', () => {
		// 2 DPS apart, inside the error of two rows at ±1, 4 DPS apart outside it. The last card has the best share.
		const steps = [20, 18, 16, 14].map((gain, index) => card(`S${index}`, 'Stratholme', index === 3 ? [gain] : [gain, -1, -2], 1));
		expect(keys(dropsOrderedGroups(steps, 'recommended', DROPS_ITERATIONS, null))).toEqual(['S0', 'S1', 'S3', 'S2']);
	});

	it('Biggest upgrade goes by best gain alone', () => {
		expect(order('gain')).toEqual(['A', 'B', 'C', 'D']);
	});

	it('Most upgrades goes by upgrade count, then share', () => {
		const half = card('E', 'Scholomance', [15, 14, -1, -2], 2);
		expect(keys(dropsOrderedGroups([A, B, C, half, D], 'upgrades', DROPS_ITERATIONS, null))).toEqual(['C', 'B', 'E', 'A', 'D']);
	});

	it('Zone goes by the zone, Recommended within one', () => {
		expect(order('zone')).toEqual(['B', 'C', 'D', 'A']);
	});

	it('Combined gain puts the cards with one first, largest first, and the rest after by best gain', () => {
		const combined = (gain: number): BulkDropsCombined => ({ itemIds: [], leftOutIds: [], gain, margin: 1, baselineDps: DROPS_CURRENT_DPS });
		expect(
			order(
				'combined',
				new Map([
					['C', combined(30)],
					['B', combined(25)],
				]),
			),
		).toEqual(['C', 'B', 'A', 'D']);
	});

	it('Combined gain puts a proven set above a larger one within its margin, as a single upgrade must clear it', () => {
		const combined = (gain: number, margin: number): BulkDropsCombined => ({ itemIds: [], leftOutIds: [], gain, margin, baselineDps: DROPS_CURRENT_DPS });
		expect(
			order(
				'combined',
				new Map([
					['C', combined(30, 40)],
					['B', combined(25, 5)],
				]),
			),
		).toEqual(['B', 'C', 'A', 'D']);
	});

	it('returns a copy and leaves the groups in their order', () => {
		dropsOrderedGroups(GROUPS, 'upgrades', DROPS_ITERATIONS, null);
		expect(keys(GROUPS)).toEqual(['A', 'B', 'C', 'D']);
	});
});

describe('dropsStale', () => {
	const PICKS = [FELSTRIKER.id, GLOVES.id];

	it('reads as the run’s while the worn gear and the picks are the run’s', () => {
		expect(dropsStale(RESULTS, CURRENT_GEAR, PICKS, PICKS)).toBeNull();
	});

	it('reads as a gear change once the worn gear differs, whatever the picks', () => {
		expect(dropsStale(RESULTS, FELSTRIKER_GEAR, PICKS, [GLOVES.id])).toEqual({ kind: 'gear' });
		expect(dropsStale(RESULTS, wearing({ [ItemSlot.ItemSlotHands]: null }), PICKS, PICKS)).toEqual({ kind: 'gear' });
	});

	it('counts the picks of the run and of now once they differ under the run’s gear', () => {
		expect(dropsStale(RESULTS, CURRENT_GEAR, PICKS, [...PICKS, RING.id])).toEqual({ kind: 'picks', from: 2, to: 3 });
		expect(dropsStale(RESULTS, CURRENT_GEAR, PICKS, [FELSTRIKER.id, RING.id])).toEqual({ kind: 'picks', from: 2, to: 2 });
	});
});
