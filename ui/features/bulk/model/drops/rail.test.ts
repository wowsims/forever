import { BulkSimItemSlot } from '@sim/bulk/utils';
import {
	BARTHILAS,
	BLACKROCK_SPIRE,
	DRAKKISATH,
	dropsItemListFixture,
	dropsNamesFixture,
	dropsTreeFixture,
	FELSTRIKER,
	REND,
	RIVENDARE,
	STRATHOLME,
	WYRMTHALAK,
} from '@testing/storybook/fixtures/bulk-drops';
import { describe, expect, it, vi } from 'vitest';

import { DROPS_RAIL_ALL, dropsOtherSources, dropsRailGroups, dropsRailKeys, dropsRailParents, type DropsRailState } from './rail';

vi.mock('@i18n/config', () => ({
	default: { t: (key: string) => key },
}));

const BRS = `parent:drop:${BLACKROCK_SPIRE}`;
const STRAT = `parent:drop:${STRATHOLME}`;
const leaf = (zoneId: number, npcId: number) => `drop:${zoneId}:${npcId}`;

const list = dropsItemListFixture();
const names = dropsNamesFixture();
const parents = dropsRailParents(list, dropsTreeFixture(), names);
const bySource = dropsRailGroups(list, 'source', parents);
const keys = (view: Partial<DropsRailState>) =>
	dropsRailKeys(bySource, { grouping: 'source', openKey: DROPS_RAIL_ALL, medium: true, expanded: new Set(), ...view });

describe('dropsRailGroups', () => {
	it('lists All, then each parent before its sources in tree order, each source under its parent', () => {
		expect(bySource.map(group => group.key)).toEqual([
			DROPS_RAIL_ALL,
			BRS,
			leaf(BLACKROCK_SPIRE, DRAKKISATH),
			leaf(BLACKROCK_SPIRE, WYRMTHALAK),
			leaf(BLACKROCK_SPIRE, REND),
			STRAT,
			leaf(STRATHOLME, RIVENDARE),
			leaf(STRATHOLME, BARTHILAS),
		]);
		expect(bySource.slice(-2).map(({ title, source, parent }) => [title, source, parent])).toEqual([
			['Baron Rivendare', leaf(STRATHOLME, RIVENDARE), STRAT],
			['Magistrate Barthilas', leaf(STRATHOLME, BARTHILAS), STRAT],
		]);
	});

	it('lists All as the list itself, then one group per slot', () => {
		const bySlot = dropsRailGroups(list, 'slot', []);
		expect(bySlot[0].items).toBe(list.items);
		expect(bySlot.map(group => group.key)).toEqual([
			DROPS_RAIL_ALL,
			...[BulkSimItemSlot.ItemSlotHands, BulkSimItemSlot.ItemSlotFinger, BulkSimItemSlot.ItemSlotHandWeapon].map(slot => `slot:${slot}`),
		]);
	});
});

describe('dropsOtherSources', () => {
	it('names every selected source of the item but the one its row sits under', () => {
		const felstriker = list.items.find(entry => entry.item.id === FELSTRIKER)!;
		expect(dropsOtherSources(felstriker, leaf(BLACKROCK_SPIRE, REND), names)).toEqual(['Baron Rivendare']);
		expect(dropsOtherSources(felstriker, undefined, names)).toEqual(['Warchief Rend Blackhand', 'Baron Rivendare']);
	});
});

describe('dropsRailKeys', () => {
	it('reaches every entry by slot', () => {
		const bySlot = dropsRailGroups(list, 'slot', []);
		expect(dropsRailKeys(bySlot, { grouping: 'slot', openKey: DROPS_RAIL_ALL, medium: true, expanded: new Set() })).toEqual(bySlot.map(group => group.key));
	});

	it('reaches the sources of the expanded parents from md up, and an open source under a collapsed one', () => {
		expect(keys({})).toEqual([DROPS_RAIL_ALL]);
		expect(keys({ expanded: new Set([STRAT]) })).toEqual([DROPS_RAIL_ALL, leaf(STRATHOLME, RIVENDARE), leaf(STRATHOLME, BARTHILAS)]);
		expect(keys({ openKey: leaf(STRATHOLME, BARTHILAS) })).toEqual([DROPS_RAIL_ALL, leaf(STRATHOLME, BARTHILAS)]);
	});

	it('reaches the parents below md, and the open source in its place among them', () => {
		expect(keys({ medium: false, expanded: new Set([STRAT]) })).toEqual([DROPS_RAIL_ALL, BRS, STRAT]);
		expect(keys({ medium: false, openKey: leaf(BLACKROCK_SPIRE, REND) })).toEqual([DROPS_RAIL_ALL, BRS, leaf(BLACKROCK_SPIRE, REND), STRAT]);
	});
});
