import { Player as PlayerProto } from '@generated/proto/api';
import { Spec } from '@generated/proto/common';
import { DatabaseFilters, IndividualSimSettings, SimSettings, StatFilters } from '@generated/proto/ui';
import { bulkState, patchBulkState, seedBulkSettings } from '@sim/settings/bulk_settings';
import { encodeLinkHash } from '@sim/state/sim_links';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { memoryEnv } from '@testing/sim/memory_env';
import {
	envelope,
	loadSettings,
	senderStatFilters as linkedStatFilters,
	STORAGE_KEY,
	viewerFiltersWith,
	viewerStatFilters as savedStatFilters,
} from '@testing/sim/stat_filters';
import { beforeAll, describe, expect, it, vi } from 'vitest';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const savedWith = (statFilters: StatFilters | undefined) => envelope(SimSettings.create({ filters: DatabaseFilters.create(viewerFiltersWith(statFilters)) }));

// A link's hash, and the `i` parameter that names its categories: `u` is the one that carries settings.
const linkLocation = async (settings: IndividualSimSettings, categories: string | null) => ({
	hash: '#' + (await encodeLinkHash(IndividualSimSettings.toBinary(settings))),
	search: categories == null ? '' : `?i=${categories}`,
});

const load = async (location: { hash: string; search: string } = { hash: '', search: '' }, saved = savedWith(savedStatFilters)) => {
	const env = memoryEnv(location);
	env.storage.setItem(STORAGE_KEY, IndividualSimSettings.toJsonString(saved));
	const built = await makeIndividualSim({ env });
	loadSettings(built);
	return built.sim.getFilters();
};

const lessStatFilters = (filters: DatabaseFilters) => ({ ...filters, statFilters: undefined });

const SCHOLOMANCE = 'drop:2057:10508';
const STRATHOLME = 'drop:2017:10440';

beforeAll(() => serveDatabase());

describe('loadIndividualSettings', () => {
	it('restores the autosaved stat filters', async () => {
		expect(StatFilters.equals((await load()).statFilters!, savedStatFilters)).toBe(true);
	});

	it('keeps the autosaved stat filters over the ones a link carries, and takes its other filters', async () => {
		const linked = envelope(SimSettings.create({ filters: DatabaseFilters.create({ minIlvl: 50, statFilters: linkedStatFilters }) }));

		const filters = await load(await linkLocation(linked, 'gu'));

		expect(StatFilters.equals(filters.statFilters!, savedStatFilters)).toBe(true);
		expect(filters.minIlvl).toBe(50);
	});

	it.each([
		['filters without stat filters', envelope(SimSettings.create({ filters: DatabaseFilters.create({ minIlvl: 50 }) }))],
		['settings without filters', envelope(SimSettings.create({ iterations: 1000 }))],
		['no settings at all', envelope()],
	])('keeps the autosaved stat filters through a link with %s, and every other filter as before', async (_name, linked) => {
		const filters = await load(await linkLocation(linked, 'gu'));

		const withoutStatFiltersInPlay = await load(await linkLocation(linked, 'gu'), savedWith(undefined));
		expect(StatFilters.equals(filters.statFilters!, savedStatFilters)).toBe(true);
		expect(DatabaseFilters.equals(lessStatFilters(filters), lessStatFilters(withoutStatFiltersInPlay))).toBe(true);
	});

	it('leaves every autosaved filter as it was under a link that carries no settings category', async () => {
		const linked = envelope(SimSettings.create({ filters: DatabaseFilters.create({ minIlvl: 50, statFilters: linkedStatFilters }) }));

		expect(DatabaseFilters.equals(await load(await linkLocation(linked, null)), await load())).toBe(true);
	});
});

describe('the batch', () => {
	const linked = IndividualSimSettings.create({
		apiVersion: 3,
		player: PlayerProto.create({ talentsString: '05' }),
		batch: { drops: { sources: [SCHOLOMANCE] } },
	});

	// A page on the link at `location`, its batch holding a Drops selection, loaded as the page loads.
	const loadWithBatch = async (location: { hash: string; search: string } = { hash: '', search: '' }) => {
		const env = memoryEnv(location);
		const built = await makeIndividualSim({ env });
		seedBulkSettings(built.player);
		patchBulkState(built.player, { mode: 'drops', dropsSources: [STRATHOLME] });
		loadSettings(built);
		return { env, ...built };
	};

	it('loads nothing from a link whose categories name only the batch', async () => {
		const { player } = await loadWithBatch(await linkLocation(linked, 'b'));

		expect(player.getTalentsString()).toBe('');
		expect(bulkState(player).dropsSources).toEqual([STRATHOLME]);
	});

	it('loads the other categories a link names beside the batch, and keeps the batch', async () => {
		const { player } = await loadWithBatch(await linkLocation(linked, 'tb'));

		expect(player.getTalentsString()).toBe('05');
		expect(bulkState(player).dropsSources).toEqual([STRATHOLME]);
	});

	it('stays out of the autosave', async () => {
		const { env } = await loadWithBatch();

		expect(IndividualSimSettings.fromJsonString(env.storage.getItem(STORAGE_KEY)!).batch).toBeUndefined();
	});
});

describe('Show power tools', () => {
	it("is one setting for every spec page, outside a page's saved settings, and its defaults keep it", async () => {
		const env = memoryEnv();
		(await makeIndividualSim({ env })).sim.setShowPowerTools(true);

		const protection = await makeIndividualSim({ spec: Spec.SpecProtectionWarrior, env });
		expect(protection.sim.getShowPowerTools()).toBe(true);

		loadSettings(protection);
		protection.host.applyDefaults();
		expect(protection.sim.getShowPowerTools()).toBe(true);
		expect(env.storage.getItem(STORAGE_KEY)).not.toContain('showPowerTools');
	});

	it('stays off on the next page once turned off', async () => {
		const env = memoryEnv();
		(await makeIndividualSim({ env })).sim.setShowPowerTools(true);
		(await makeIndividualSim({ env })).sim.setShowPowerTools(false);

		expect((await makeIndividualSim({ env })).sim.getShowPowerTools()).toBe(false);
	});
});
