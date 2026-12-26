import { Encounter as EncounterProto, Target as TargetProto, TargetInput } from '@generated/proto/common';
import type { Database } from '@sim/proto/database';
import type { Encounter } from '@sim/raid/encounter';
import { batch } from '@sim/state/batch';

// The preset's inputs in its order, which the target AIs read by index, each with the value the target holds for it.
const presetInputs = (inputs: ReadonlyArray<TargetInput>, preset: ReadonlyArray<TargetInput>): TargetInput[] =>
	preset.map(presetInput => {
		const input = TargetInput.clone(presetInput);
		const saved = inputs.find(other => other.label === input.label && other.inputType === input.inputType);
		if (saved) {
			input.boolValue = saved.boolValue;
			input.numberValue = saved.numberValue;
			if (saved.enumValue < Math.max(1, input.enumOptions.length)) input.enumValue = saved.enumValue;
		}
		return input;
	});

// The list itself when no entry changes.
const mapChanged = <T>(list: T[], change: (entry: T) => T): T[] => {
	const next = list.map(change);
	return next.some((entry, index) => entry !== list[index]) ? next : list;
};

/**
 * The encounter with every target and plan add holding its preset target's inputs, none with no preset, as the sim
 * reads inputs through the preset alone. Unchanged until the database has loaded.
 */
export const repairedEncounter = (encounter: EncounterProto, db: Database | undefined): EncounterProto => {
	if (!db) return encounter;
	const presets = db.getAllPresetTargets();
	const repair = (target: TargetProto): TargetProto => {
		const preset = presets.find(entry => entry.target?.id === target.id)?.target;
		const targetInputs = presetInputs(target.targetInputs, preset?.targetInputs ?? []);
		const unchanged =
			targetInputs.length === target.targetInputs.length && targetInputs.every((input, index) => TargetInput.equals(input, target.targetInputs[index]));
		return unchanged ? target : { ...target, targetInputs };
	};

	const { plan } = encounter;
	const targets = mapChanged(encounter.targets, repair);
	const addWaves =
		plan &&
		mapChanged(plan.addWaves, wave => {
			const adds = mapChanged(wave.adds, repair);
			return adds === wave.adds ? wave : { ...wave, adds };
		});
	if (targets === encounter.targets && addWaves === plan?.addWaves) return encounter;
	return { ...encounter, targets, plan: plan && { ...plan, addWaves: addWaves! } };
};

/** Repairs the live encounter, as a saved or imported one can hold old target inputs. */
export const repairTargetInputs = (encounter: Encounter): void => {
	const targets = encounter.getTargets();
	const repaired = repairedEncounter({ ...EncounterProto.create(), targets, plan: encounter.getPlan() }, encounter.sim.db);
	batch(() => {
		if (repaired.targets !== targets) encounter.setTargets(repaired.targets);
		encounter.setPlan(repaired.plan!);
	});
};
