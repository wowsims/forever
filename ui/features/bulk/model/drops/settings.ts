import { enchantPresetPool } from '@features/enchant-presets/model/enchant_presets';
import { BulkSettings, type PrecisionMetric } from '@generated/proto/api';
import { ItemSpec } from '@generated/proto/common';
import type { DatabaseFilters, UIItem } from '@generated/proto/ui';
import type { Player } from '@sim/player/player';
import type { Database } from '@sim/proto/database';
import { type BulkDropsStored, bulkState, patchBulkState, storeBulkDropsSettings } from '@sim/settings/bulk_settings';
import { metricKeyOf } from '@sim/settings/display_metrics';
import type { BulkDropsItemOrder, BulkDropsOrder, BulkDropsView, BulkSlice, StatSweepMetric } from '@sim/state/sim_store';
import { memoLast } from '@sim/utils/misc';
import { ROUND_DEFAULT_TARGET_ERROR_PCT } from '@sim/wasm/rounds_constants_auto_gen';

import {
	dropsDungeonLevels,
	dropsFactionItems,
	type DropsItemContext,
	dropsItemContext,
	type DropsItemList,
	dropsItemList,
	dropsLevelItems,
	dropsPhaseItems,
	dropsSelectedItemIds,
	dropsUsableItems,
} from './items';
import { dropsItemSourceKeys, type DropsNames, dropsNamesOf, type DropsSourceNode, dropsSourceTree } from './sources';

const patchDropsSettings = (player: Player<any>, patch: Partial<BulkDropsStored>, bumps: ReadonlyArray<keyof BulkSlice['v']> = []) => {
	patchBulkState(player, patch, bumps);
	storeBulkDropsSettings(player, bulkState(player));
};

export const setDropsSources = (player: Player<any>, keys: readonly string[]) => patchDropsSettings(player, { dropsSources: [...keys].sort() }, ['settings']);

export const setDropsExcluded = (player: Player<any>, ids: readonly number[]) =>
	patchDropsSettings(player, { dropsExcluded: [...new Set(ids)].sort((a, b) => a - b) }, ['settings']);

export const setDropsItemsSelected = (player: Player<any>, ids: readonly number[], selected: boolean) => {
	const { dropsExcluded } = bulkState(player);
	const changed = new Set(ids);
	setDropsExcluded(player, selected ? dropsExcluded.filter(id => !changed.has(id)) : [...dropsExcluded, ...ids]);
};

export const setDropsView = (player: Player<any>, view: BulkDropsView) => patchDropsSettings(player, { dropsView: view });

export const setDropsOrder = (player: Player<any>, order: BulkDropsOrder) => patchDropsSettings(player, { dropsOrder: order });

export const setDropsItemOrder = (player: Player<any>, order: BulkDropsItemOrder) => patchDropsSettings(player, { dropsItemOrder: order });

// No bump: the setting adds a request after the run and leaves the candidate count alone.
export const setDropsCombinedGain = (player: Player<any>, on: boolean) => patchDropsSettings(player, { dropsCombinedGain: on });

// A bump: the target is part of the request, so it moves which selected items the cache holds.
export const setDropsTarget = (player: Player<any>, target: number) => patchDropsSettings(player, { dropsTarget: target }, ['settings']);

export const dropsTargetErrorPct = (powerTools: boolean, slice: Pick<BulkSlice, 'dropsTarget'>): number =>
	powerTools ? slice.dropsTarget : ROUND_DEFAULT_TARGET_ERROR_PCT;

// A bump: the metric is part of the request, so it moves which selected items the cache holds.
export const setDropsMetric = (player: Player<any>, metric: PrecisionMetric) => patchDropsSettings(player, { dropsMetric: metric }, ['settings']);

/** The flags `dropsOfferedMetrics` reads. `healing` is the sim's own flag, without the tank's healing that shows with its threat. */
export interface DropsMetricFlags {
	healing: boolean;
	threat: boolean;
	healingSpec: boolean;
}

const DROPS_METRICS: readonly StatSweepMetric[] = ['dps', 'hps', 'tps', 'dtps', 'tmi'];

/**
 * The metrics a Drops run may rank on, in the picker's order: DPS always, HPS for a healing spec with the healing metrics
 * shown, and TPS, DTPS and TMI with the threat metrics shown.
 */
export const dropsOfferedMetrics = ({ healing, threat, healingSpec }: DropsMetricFlags): StatSweepMetric[] =>
	DROPS_METRICS.filter(metric => metric === 'dps' || (metric === 'hps' ? healingSpec && healing : threat));

/** The metric the picker shows and a run ranks on: the stored one while it is offered, else DPS. */
export const dropsShownMetric = (stored: PrecisionMetric, offered: readonly StatSweepMetric[]): StatSweepMetric => {
	const key = metricKeyOf(stored);
	return offered.includes(key) ? key : 'dps';
};

// No bump: the filters only change what the items dialog shows.
export const setDropsFilters = (player: Player<any>, filters: DatabaseFilters) => patchDropsSettings(player, { dropsFilters: filters });

export interface DropsSetupData {
	/** Built from the items the level cutoff, the phase, the player's side and the class let through, so a source with none is absent. */
	tree: DropsSourceNode[];
	list: DropsItemList;
	names: DropsNames;
	/** The level of each dungeon zone the database holds, whatever the class, phase or filters. */
	dungeonLevels: ReadonlyMap<number, number>;
}

interface DropsSourceLayer {
	items: UIItem[];
	sourceKeys: ReadonlyMap<UIItem, readonly string[]>;
	tree: DropsSourceNode[];
	names: DropsNames;
}

const levelLayer = memoLast<{ items: UIItem[]; byId: ReadonlyMap<number, UIItem>; dungeonLevels: ReadonlyMap<number, number> }>();
const sourceLayer = memoLast<DropsSourceLayer>();

// The level cutoff reads only the database, so a dungeon keeps its level whatever the class, phase or filters. The item
// count is part of the key because loading the leftover database adds items to the same `Database`.
const dropsLevelLayer = (db: Database, all: UIItem[]) =>
	levelLayer([db, all.length], () => {
		const dungeonLevels = dropsDungeonLevels(all);
		const items = dropsLevelItems(all, dungeonLevels);
		return { items, byId: new Map(items.map(item => [item.id, item])), dungeonLevels };
	});

/**
 * An item with only the sources the level cutoff keeps, so a run's results name no source the Sources tree hides. An
 * item the cutoff leaves out entirely, such as a worn one, is given as the database holds it.
 */
export const dropsLevelItemById =
	(db: Database) =>
	(id: number): UIItem | undefined =>
		dropsLevelLayer(db, db.getAllItems()).byId.get(id) ?? db.getItemById(id);

// The part of the setup that only the database, the phase, the side and the class decide. The item count is part of the
// key for the same reason as in `dropsLevelLayer`.
const dropsSourceLayer = (db: Database, context: DropsItemContext): DropsSourceLayer => {
	const all = db.getAllItems();
	const { playerSpec, phase, faction } = context;
	return sourceLayer([db, all.length, phase, faction, playerSpec], () => {
		const names = dropsNamesOf(db);
		const items = dropsUsableItems(dropsFactionItems(dropsPhaseItems(dropsLevelLayer(db, all).items, phase), faction), playerSpec);
		const sourceKeys = new Map(items.map(item => [item, dropsItemSourceKeys(item, names)]));
		return { items, sourceKeys, tree: dropsSourceTree(items, names), names };
	});
};

/** The one read of the database, the live gear, the phase and the Drops selection that the Setup pane and the request both use. */
export const dropsSetupFor = (player: Player<any>): DropsSetupData => {
	const context = dropsItemContext(player);
	const { dropsSources, dropsExcluded } = bulkState(player);
	const { items, sourceKeys, tree, names } = dropsSourceLayer(player.sim.db, context);
	const { dungeonLevels } = dropsLevelLayer(player.sim.db, player.sim.db.getAllItems());
	const list = dropsItemList(items, new Set(dropsSources), new Set(dropsExcluded), context, item => sourceKeys.get(item)!);
	return { tree, list, names, dungeonLevels };
};

// One new item per candidate, sent with the enchant presets Gear mode has ticked and none of its frozen slots. The server
// knows only the items a request ships, so every selected id goes in `items`.
export const dropsRequestSettings = (player: Player<any>): BulkSettings =>
	BulkSettings.create({
		items: dropsSelectedItemIds(dropsSetupFor(player).list).map(id => ItemSpec.create({ id })),
		singleChange: true,
		enchants: enchantPresetPool(player),
	});
