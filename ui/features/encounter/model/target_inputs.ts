import { EncounterPlan, Target as TargetProto, TargetInput } from '@generated/proto/common';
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

/** Gives every target and plan add with a preset target that preset's inputs, as a saved or imported encounter can hold old ones. */
export const repairTargetInputs = (encounter: Encounter): void => {
	const presets = encounter.sim.db.getAllPresetTargets();
	const repair = (target: TargetProto): TargetProto => {
		const preset = presets.find(entry => entry.target?.id === target.id)?.target;
		if (!preset) return target;
		const targetInputs = presetInputs(target.targetInputs, preset.targetInputs);
		const unchanged =
			targetInputs.length === target.targetInputs.length && targetInputs.every((input, index) => TargetInput.equals(input, target.targetInputs[index]));
		return unchanged ? target : { ...TargetProto.clone(target), targetInputs };
	};

	batch(() => {
		const targets = encounter.getTargets();
		const repaired = targets.map(repair);
		if (repaired.some((target, index) => target !== targets[index])) encounter.setTargets(repaired);

		const plan = EncounterPlan.clone(encounter.getPlan());
		plan.addWaves.forEach(wave => (wave.adds = wave.adds.map(repair)));
		encounter.setPlan(plan);
	});
};
