// The step the JSON and SIML importers share, on a host that records what it is given. Both importers' tests cover it
// end to end (json.test.ts on a real sim, siml.test.ts).
import { BulkSelection, IndividualSimSettings } from '@generated/proto/ui';
import { SimSettingCategories } from '@sim/constants/sim_settings';
import { fakeHost } from '@testing/sim/fake_host';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { loadBatchLeftovers, loadImportedSettings } from './load_imported_settings';

const loadLeftovers = vi.hoisted(() => vi.fn().mockResolvedValue(undefined));
vi.mock('@sim/proto/database', () => ({ Database: { loadLeftoversIfNecessary: loadLeftovers } }));

const applyBulkSelection = vi.hoisted(() => vi.fn());
vi.mock('@features/bulk/model/selection', () => ({ applyBulkSelection }));

const fromProto = vi.fn();
const host = fakeHost({ fromProto });
const batch = BulkSelection.fromJson({ combinations: { items: [{ id: 21670 }] } });

beforeEach(() => {
	fromProto.mockClear();
	applyBulkSelection.mockClear();
	loadLeftovers.mockClear();
});

describe('loadImportedSettings', () => {
	it('applies the batch of settings whose only category is the batch, and loads nothing else', () => {
		loadImportedSettings(host, IndividualSimSettings.create({ batch }), [SimSettingCategories.Batch]);
		expect(fromProto).not.toHaveBeenCalled();
		expect(applyBulkSelection).toHaveBeenCalledWith(host.player, batch);
	});

	it('loads the other categories, then applies the batch', () => {
		const settings = IndividualSimSettings.create({ batch });
		loadImportedSettings(host, settings, [SimSettingCategories.Gear, SimSettingCategories.Batch]);
		expect(fromProto).toHaveBeenCalledWith(settings, [SimSettingCategories.Gear]);
		expect(applyBulkSelection).toHaveBeenCalledWith(host.player, batch);
	});

	it('loads settings with no category and no batch as fromProto reads an empty list', () => {
		const settings = IndividualSimSettings.create();
		loadImportedSettings(host, settings, []);
		expect(fromProto).toHaveBeenCalledWith(settings, []);
		expect(applyBulkSelection).not.toHaveBeenCalled();
	});
});

describe('loadBatchLeftovers', () => {
	it('loads the leftover items of the Combinations picks, and none for settings without picks', async () => {
		await loadBatchLeftovers(IndividualSimSettings.create({ batch }));
		expect(loadLeftovers).toHaveBeenCalledTimes(1);
		expect(loadLeftovers.mock.calls[0][0].items).toEqual(batch.combinations!.items);

		await loadBatchLeftovers(IndividualSimSettings.create({ batch: BulkSelection.create() }));
		expect(loadLeftovers).toHaveBeenCalledTimes(1);
	});
});
