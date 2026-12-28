import { PrecisionMetric } from '@generated/proto/api';
import { Faction, HandType, ItemSlot, ItemType } from '@generated/proto/common';
import type { UIItem, UIItemSource } from '@generated/proto/ui';
import type { TopGearResult } from '@sim/bulk/types';
import { Gear } from '@sim/proto/gear';
import { CURRENT_ROTATION_SETUP, CURRENT_TALENT_SETUP } from '@testing/storybook/fixtures/bulk-compare';
import {
	BLACKROCK_SPIRE,
	DRAKKISATH,
	DROPS_CURRENT_DPS,
	DROPS_ITERATIONS,
	dropsDbFixture,
	dropsMetrics,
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
import { dropsCombinedSets } from './combined';

const REND_KEY = `drop:${BLACKROCK_SPIRE}:${REND}`;
const RIVENDARE_KEY = `drop:${STRATHOLME}:${RIVENDARE}`;
const WYRMTHALAK_KEY = `drop:${BLACKROCK_SPIRE}:${WYRMTHALAK}`;
const DRAKKISATH_KEY = `drop:${BLACKROCK_SPIRE}:${DRAKKISATH}`;

const item = (id: number, type: ItemType, sources: UIItemSource[], fields: Partial<UIItem> = {}) =>
	makeUIItem({ id, name: `Item ${id}`, type, handType: HandType.HandTypeUnknown, reqLvl: 60, sources, ...fields });

const rend = [dropSource(BLACKROCK_SPIRE, REND)];
const WORN_MAIN_HAND = item(1, ItemType.ItemTypeWeapon, [], { handType: HandType.HandTypeOneHand });
const WORN_OFF_HAND = item(2, ItemType.ItemTypeWeapon, [], { handType: HandType.HandTypeOneHand });
const WORN_RING_1 = item(3, ItemType.ItemTypeFinger, []);
const WORN_RING_2 = item(4, ItemType.ItemTypeFinger, []);
const RING = item(101, ItemType.ItemTypeFinger, rend);
const OTHER_RING = item(102, ItemType.ItemTypeFinger, rend);
const FELSTRIKER = item(103, ItemType.ItemTypeWeapon, [...rend, dropSource(STRATHOLME, RIVENDARE)], { handType: HandType.HandTypeOneHand });
const TWO_HANDER = item(104, ItemType.ItemTypeWeapon, [...rend, dropSource(STRATHOLME, RIVENDARE)], { handType: HandType.HandTypeTwoHand });
const GLOVES = item(105, ItemType.ItemTypeHands, rend);
const TRINKET = item(106, ItemType.ItemTypeTrinket, rend, { limitCategory: 7 });
const SAME_CATEGORY_TRINKET = item(107, ItemType.ItemTypeTrinket, rend, { limitCategory: 7 });
const LOSING_CHEST = item(108, ItemType.ItemTypeChest, rend);
const BELT = item(109, ItemType.ItemTypeWaist, [dropSource(BLACKROCK_SPIRE, WYRMTHALAK)]);
const drakkisath = [dropSource(BLACKROCK_SPIRE, DRAKKISATH)];
const pairOf = { limitCategory: 8, limitQuantity: 2 };
const oneOf = { limitCategory: 9, limitQuantity: 1 };
const PAIR_HEAD = item(110, ItemType.ItemTypeHead, drakkisath, pairOf);
const PAIR_SHOULDERS = item(111, ItemType.ItemTypeShoulder, drakkisath, pairOf);
const PAIR_CHEST = item(112, ItemType.ItemTypeChest, drakkisath, pairOf);
const ONE_OF_TRINKET = item(113, ItemType.ItemTypeTrinket, drakkisath, oneOf);
const OTHER_ONE_OF_TRINKET = item(114, ItemType.ItemTypeTrinket, drakkisath, oneOf);
const ITEMS = [
	WORN_MAIN_HAND,
	WORN_OFF_HAND,
	WORN_RING_1,
	WORN_RING_2,
	RING,
	OTHER_RING,
	FELSTRIKER,
	TWO_HANDER,
	GLOVES,
	TRINKET,
	SAME_CATEGORY_TRINKET,
	LOSING_CHEST,
	BELT,
	PAIR_HEAD,
	PAIR_SHOULDERS,
	PAIR_CHEST,
	ONE_OF_TRINKET,
	OTHER_ONE_OF_TRINKET,
];

const DB = dropsDbFixture(ITEMS);

const CURRENT_GEAR = wearingFrom(new Gear({}))({
	[ItemSlot.ItemSlotMainHand]: WORN_MAIN_HAND,
	[ItemSlot.ItemSlotOffHand]: WORN_OFF_HAND,
	[ItemSlot.ItemSlotFinger1]: WORN_RING_1,
	[ItemSlot.ItemSlotFinger2]: WORN_RING_2,
});
const wearing = wearingFrom(CURRENT_GEAR);
const row = (gear: Gear, gain: number): TopGearResult => ({
	gear,
	dpsMetrics: dropsMetrics(DROPS_CURRENT_DPS + gain),
	pairedErrorToBaseline: 1,
	pairedDiffToBaseline: gain,
});

const resultsOf = (rows: TopGearResult[]) =>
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
		PrecisionMetric.PrecisionMetricDps,
	);

// Rend drops every candidate but the belt. Felstriker moves the worn main hand across, and the two trinkets share a limit category.
const RESULTS = resultsOf([
	row(wearing({ [ItemSlot.ItemSlotFinger1]: RING }), 20),
	row(wearing({ [ItemSlot.ItemSlotFinger2]: RING }), 18),
	row(wearing({ [ItemSlot.ItemSlotMainHand]: FELSTRIKER, [ItemSlot.ItemSlotOffHand]: WORN_MAIN_HAND }), 15),
	row(wearing({ [ItemSlot.ItemSlotFinger1]: OTHER_RING }), 12),
	row(wearing({ [ItemSlot.ItemSlotFinger2]: OTHER_RING }), 11),
	row(wearing({ [ItemSlot.ItemSlotHands]: GLOVES }), 10),
	row(wearing({ [ItemSlot.ItemSlotMainHand]: TWO_HANDER, [ItemSlot.ItemSlotOffHand]: null }), 8),
	row(wearing({ [ItemSlot.ItemSlotTrinket1]: TRINKET }), 6),
	row(wearing({ [ItemSlot.ItemSlotTrinket2]: SAME_CATEGORY_TRINKET }), 5),
	row(wearing({ [ItemSlot.ItemSlotWaist]: BELT }), 9),
	row(wearing({ [ItemSlot.ItemSlotChest]: LOSING_CHEST }), -4),
]);
const SETS = dropsCombinedSets(DB, RESULTS, [REND_KEY, RIVENDARE_KEY, WYRMTHALAK_KEY], Faction.Alliance, PrecisionMetric.PrecisionMetricDps);

const ids = (gear: Gear) =>
	Object.fromEntries(gear.getItemSlots().flatMap(slot => (gear.getEquippedItem(slot) ? [[slot, gear.getEquippedItem(slot)!.id]] : [])));

describe('dropsCombinedSets', () => {
	it('wears a card’s upgrades together, largest gain first, leaving out what a slot or limit category conflict keeps out', () => {
		const set = SETS.get(REND_KEY)!;
		expect(set.itemIds).toEqual([RING.id, FELSTRIKER.id, OTHER_RING.id, GLOVES.id, TRINKET.id]);
		expect(set.leftOutIds).toEqual([TWO_HANDER.id, SAME_CATEGORY_TRINKET.id]);
		// The second ring takes the slot the first left free, and Felstriker brings the worn main hand into the off hand.
		expect(ids(set.gear)).toEqual({
			[ItemSlot.ItemSlotMainHand]: FELSTRIKER.id,
			[ItemSlot.ItemSlotOffHand]: WORN_MAIN_HAND.id,
			[ItemSlot.ItemSlotFinger1]: RING.id,
			[ItemSlot.ItemSlotFinger2]: OTHER_RING.id,
			[ItemSlot.ItemSlotHands]: GLOVES.id,
			[ItemSlot.ItemSlotTrinket1]: TRINKET.id,
		});
	});

	it('sims no set for a card whose upgrades all want the same hands, nor for a card with one upgrade', () => {
		expect([...SETS.keys()]).toEqual([REND_KEY]);
	});

	it('wears as many items of a limit category as its quantity allows', () => {
		const results = resultsOf([
			row(wearing({ [ItemSlot.ItemSlotHead]: PAIR_HEAD }), 30),
			row(wearing({ [ItemSlot.ItemSlotShoulder]: PAIR_SHOULDERS }), 25),
			row(wearing({ [ItemSlot.ItemSlotChest]: PAIR_CHEST }), 20),
			row(wearing({ [ItemSlot.ItemSlotTrinket1]: ONE_OF_TRINKET }), 6),
			row(wearing({ [ItemSlot.ItemSlotTrinket2]: OTHER_ONE_OF_TRINKET }), 5),
		]);
		const set = dropsCombinedSets(DB, results, [DRAKKISATH_KEY], Faction.Alliance, PrecisionMetric.PrecisionMetricDps).get(DRAKKISATH_KEY)!;
		expect(set.itemIds).toEqual([PAIR_HEAD.id, PAIR_SHOULDERS.id, ONE_OF_TRINKET.id]);
		expect(set.leftOutIds).toEqual([PAIR_CHEST.id, OTHER_ONE_OF_TRINKET.id]);
	});
});
