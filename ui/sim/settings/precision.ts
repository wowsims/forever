import type { SimOptions } from '@generated/proto/api';
import { PrecisionMode as SavedPrecisionMode } from '@generated/proto/ui';

import type { PrecisionMode, StatWeightsSlice } from '../state/sim_store';
import { ROUND_DEFAULT_TARGET_ERROR_PCT } from '../wasm/rounds_constants_auto_gen';

export type PrecisionSettings = Pick<StatWeightsSlice, 'precisionMode' | 'iterations' | 'targetCi' | 'maxIterationMultiplier'>;

export const DEFAULT_TARGET_ERROR_PCT = ROUND_DEFAULT_TARGET_ERROR_PCT;
// The most a request's int32 iterations hold.
export const MAX_ITERATIONS = 2 ** 31 - 1;

/** `multiplier` times `unit`, held to MAX_ITERATIONS; a multiplier of 0 means no cap. */
export const iterationCap = (multiplier: number, unit: number) => (multiplier > 0 ? Math.min(multiplier * unit, MAX_ITERATIONS) : MAX_ITERATIONS);

/** Whether a request with these options runs Target ±, as the sim reads them: a target above 0. */
export const isTargetPrecisionRun = (simOptions?: SimOptions) => (simOptions?.precision?.targetErrorPct ?? 0) > 0;

/** Whether a run can start at `precision`: Target ± needs a target above 0. */
export const precisionRunnable = ({ precisionMode, targetCi }: PrecisionSettings) => precisionMode !== 'target' || targetCi > 0;

/** `unset` stands in for settings saved with no mode. */
export const precisionModeFromProto = (saved: SavedPrecisionMode, unset: PrecisionMode): PrecisionMode => {
	if (saved === SavedPrecisionMode.PrecisionModeUnknown) return unset;
	return saved === SavedPrecisionMode.PrecisionModeTarget ? 'target' : 'iterations';
};

export const precisionModeToProto = (mode: PrecisionMode): SavedPrecisionMode =>
	mode === 'target' ? SavedPrecisionMode.PrecisionModeTarget : SavedPrecisionMode.PrecisionModeIterations;
