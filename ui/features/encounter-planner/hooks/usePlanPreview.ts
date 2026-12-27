import { movementOf, type ResultMovement } from '@features/results/model/movement/from_result';
import type { EncounterPlan } from '@generated/proto/common';
import { useSimHost } from '@sim/context/SimHostContext';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import { SimResult } from '@sim/proto/sim_result';
import { subscribeEncounterChange } from '@sim/state/subscriptions';
import { messageOf } from '@sim/wasm/round_runner';
import { useEffect, useState } from 'react';

export interface PlanPreview {
	/** Null until the first fight is through. */
	readonly movement: ResultMovement | null;
	/** The number of waves in the plan of that fight. A plan with another number of them counts its waves differently. */
	readonly waveCount?: number;
	/** Why the last fight did not run. */
	readonly error?: string;
}

const NONE: PlanPreview = { movement: null };

// Every preview runs this seed, so its jitters stay the same from one edit to the next.
const PREVIEW_SEED = 1;
// Milliseconds an edit rests before its fight runs.
const REST = 250;

/**
 * One fight of the page's character with the plan, as long as the encounter's duration without its variation. While `open`, it
 * runs again after each edit of the plan or the encounter, and the last fight stays until the next one is through.
 */
export const usePlanPreview = (open: boolean, plan: EncounterPlan): PlanPreview => {
	const { sim } = useSimHost();
	const encounter = useStoreSubscribe(subscribeEncounterChange(sim.encounter), () => sim.store.getState().encounter);
	const [preview, setPreview] = useState(NONE);

	// The next opening may be on another encounter.
	useEffect(() => {
		if (!open) setPreview(NONE);
	}, [open]);

	useEffect(() => {
		if (!open) return;
		let replaced = false;
		const timer = setTimeout(async () => {
			try {
				const result = await sim.runSim({
					silent: true,
					singleIteration: true,
					rngSeed: PREVIEW_SEED,
					encounter: { ...sim.encounter.toProto(), durationVariation: 0, plan },
				});
				// An aborted run leaves the last fight.
				if (!replaced && result instanceof SimResult) setPreview({ movement: movementOf({ result, filter: {} }), waveCount: plan.addWaves.length });
			} catch (error) {
				if (!replaced) setPreview(last => ({ ...last, error: messageOf(error).split('\n')[0] }));
			}
		}, REST);
		return () => {
			replaced = true;
			clearTimeout(timer);
		};
	}, [open, sim, plan, encounter]);

	return preview;
};
