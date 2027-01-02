import { requestPlayer } from '@features/apl/model/apl_entry';
import { ItemSlot } from '@generated/proto/common';
import { MIN_RANGE_WEAPON_TYPES } from '@sim/proto/sim_tables_auto_gen';

import { shownPlayer, type SimResultData } from '../result_data';
import { buildMovementRun, type MovementRun } from './movement';

export interface ResultMovement {
	/** Null when no unit walked in the run and its one target stayed up. */
	readonly run: MovementRun | null;
	/** The first target's name, for a run with no target lanes. */
	readonly targetName: string;
}

/** The movement of the result's first iteration, or null for a filter that names no player of it. */
export const movementOf = (resultData: SimResultData): ResultMovement | null => {
	const player = shownPlayer(resultData);
	if (!player) return null;
	const { result } = resultData;
	const settings = requestPlayer(result, player);
	const rangedId = settings?.equipment?.items[ItemSlot.ItemSlotRanged]?.id;
	const rangedType = rangedId ? settings?.database?.items.find(item => item.id === rangedId)?.rangedWeaponType : undefined;
	const targets = result.getTargets();
	const run = buildMovementRun({
		player,
		playerStartYards: settings?.distanceFromTarget ?? 0,
		logs: result.logs,
		duration: result.firstIterationDuration,
		deadZone: rangedType !== undefined && MIN_RANGE_WEAPON_TYPES.includes(rangedType),
		targets: targets.map(target => {
			const config = result.request.encounter?.targets[target.index];
			return {
				index: target.index,
				name: target.planAdd?.name ?? target.targetName ?? target.name,
				wave: target.planAdd ? { index: target.planAdd.waveIndex, name: target.planAdd.waveName } : undefined,
				upAtStart: !target.planAdd && !config?.disabledAtStart,
				logs: target.logs,
			};
		}),
	});
	return { run, targetName: targets[0]?.name ?? '' };
};
