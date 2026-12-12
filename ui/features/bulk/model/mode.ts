import type { Player } from '@sim/player/player';
import { patchBulkState, storeBulkMode } from '@sim/settings/bulk_settings';
import { BULK_MODES, type BulkMode, type BulkSlice } from '@sim/state/sim_store';

// The mode a batch runs in. With power tools off a stored Builds runs as Gear, but Drops is no power tool and stays.
export const bulkRunMode = (powerTools: boolean, mode: BulkMode): BulkMode => (mode === 'builds' && !powerTools ? 'gear' : mode);

export const bulkRunsBuilds = (powerTools: boolean, mode: BulkMode): boolean => bulkRunMode(powerTools, mode) === 'builds';

export const bulkRunsDrops = (powerTools: boolean, mode: BulkMode): boolean => bulkRunMode(powerTools, mode) === 'drops';

// Builds is offered only with power tools on.
export const bulkMenuModes = (powerTools: boolean): readonly BulkMode[] => (powerTools ? BULK_MODES : ['drops', 'gear']);

// The slice fields that hold each mode's own results, started flag and stored ranking metric.
export const BULK_MODE_FIELDS = {
	gear: { results: 'gearResults', started: 'gearStarted', metric: 'gearMetric' },
	drops: { results: 'dropsResults', started: 'dropsStarted', metric: 'dropsMetric' },
	builds: { results: 'buildsResults', started: 'buildsStarted', metric: 'buildsMetric' },
} as const satisfies Record<BulkMode, { results: keyof BulkSlice; started: keyof BulkSlice; metric: keyof BulkSlice }>;

export const bulkModeResults = (runMode: BulkMode, slice: Pick<BulkSlice, 'gearResults' | 'dropsResults' | 'buildsResults'>) =>
	slice[BULK_MODE_FIELDS[runMode].results];

export const bulkModeStarted = (runMode: BulkMode, slice: Pick<BulkSlice, 'gearStarted' | 'dropsStarted' | 'buildsStarted'>) =>
	slice[BULK_MODE_FIELDS[runMode].started];

// Bumps `settings`: Drops counts from its own sources, exclusions and enchant preset pool, so a mode switch recounts.
export const setBulkMode = (player: Player<any>, mode: BulkMode) => {
	patchBulkState(player, { mode }, ['settings']);
	storeBulkMode(player, mode);
};
