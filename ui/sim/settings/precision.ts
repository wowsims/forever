import type { SimOptions, StatSweepRequest, StatWeightsRequest } from '@generated/proto/api';
import { PrecisionMode as SavedPrecisionMode } from '@generated/proto/ui';

import type { PrecisionMode, StatWeightsSlice } from '../state/sim_store';
import { ROUND_DEFAULT_TARGET_ERROR_PCT, ROUND_FLOOR_ITERATIONS } from '../wasm/rounds_constants_auto_gen';

export type PrecisionSettings = Pick<StatWeightsSlice, 'precisionMode' | 'iterations' | 'target' | 'maxIterationMultiplier'>;

export const DEFAULT_TARGET_ERROR_PCT = ROUND_DEFAULT_TARGET_ERROR_PCT;
// The most a request's int32 iterations hold.
export const MAX_ITERATIONS = 2 ** 31 - 1;

/** `multiplier` times `unit`, held to MAX_ITERATIONS; a multiplier of 0 means no cap. */
const iterationCap = (multiplier: number, unit: number) => (multiplier > 0 ? Math.min(multiplier * unit, MAX_ITERATIONS) : MAX_ITERATIONS);

/** Whether a sim runs Target ±: it has a precision, as SimTargeted in sim/core/precision.go reads it. */
export const simTargeted = (simOptions?: SimOptions) => !!simOptions?.precision;

/**
 * A Target ± run's cap, as simTargetCap in sim/core/precision.go: Max thousand iterations; without a Max, the
 * request's iterations, where a request without the field carries its cap; with neither, the int32 range.
 */
export const simTargetCap = ({ iterations, precision }: SimOptions) => {
	const multiplier = precision?.maxIterationMultiplier ?? 0;
	if (multiplier > 0) return iterationCap(multiplier, ROUND_FLOOR_ITERATIONS);
	return iterations > 0 ? iterations : MAX_ITERATIONS;
};

export const statWeightsTargeted = (request: StatWeightsRequest) => !!request.target;

export const statSweepTargeted = (request: StatSweepRequest) => !!request.target;

/** Whether a run can start at `precision`: Target ± needs a target above 0. */
export const precisionRunnable = ({ precisionMode, target }: PrecisionSettings) => precisionMode !== 'target' || target > 0;

/** `unset` stands in for settings saved with no mode. */
export const precisionModeFromProto = (saved: SavedPrecisionMode, unset: PrecisionMode): PrecisionMode => {
	if (saved === SavedPrecisionMode.PrecisionModeUnknown) return unset;
	return saved === SavedPrecisionMode.PrecisionModeTarget ? 'target' : 'iterations';
};

export const precisionModeToProto = (mode: PrecisionMode): SavedPrecisionMode =>
	mode === 'target' ? SavedPrecisionMode.PrecisionModeTarget : SavedPrecisionMode.PrecisionModeIterations;
