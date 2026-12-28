import { ItemQuality } from '@generated/proto/common';
import { UIItem as Item } from '@generated/proto/ui';
import { serveDatabase } from '@testing/sim/individual_sim';
import { itemFilterHarness } from '@testing/sim/item_filters';
import { beforeAll, describe, expect, it, vi } from 'vitest';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(() => serveDatabase());

const ITEMS = [
	Item.create({ id: 2, quality: ItemQuality.ItemQualityUncommon }),
	Item.create({ id: 3, quality: ItemQuality.ItemQualityRare }),
	Item.create({ id: 4, quality: ItemQuality.ItemQualityEpic }),
	Item.create({ id: 5, quality: ItemQuality.ItemQualityLegendary }),
];

describe('Player.filterItemData item quality filter', () => {
	const setup = async () => {
		const { sim, listed } = await itemFilterHarness(ITEMS);
		return (qualities: ItemQuality[]) => {
			sim.setFilters({ ...sim.getFilters(), itemQualities: qualities });
			return listed();
		};
	};

	it('keeps every item with no quality picked', async () => {
		const listed = await setup();
		expect(listed([])).toEqual([2, 3, 4, 5]);
	});

	it('keeps the items of any picked quality', async () => {
		const listed = await setup();
		expect(listed([ItemQuality.ItemQualityEpic])).toEqual([4]);
		expect(listed([ItemQuality.ItemQualityRare, ItemQuality.ItemQualityLegendary])).toEqual([3, 5]);
	});
});
