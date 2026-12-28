import { InputType, TargetInput } from '@generated/proto/common';
import type { Encounter } from '@sim/raid/encounter';
import { arrayEquals } from '@sim/utils/collections';

export const isTargetInputShown = (inputs: ReadonlyArray<TargetInput>, input: TargetInput): boolean =>
	!input.shownBy || inputs.some(other => other.label === input.shownBy && other.inputType === InputType.Bool && other.boolValue);

export const repairTargetInputs = (encounter: Encounter): void => {
	// An imported encounter can carry no targets.
	if (!encounter.primaryTarget) return;
	const presets = encounter.sim.db.getAllPresetTargets();
	const preset = presets.find(entry => encounter.primaryTarget.id === entry.target?.id);
	const targetInputs = preset?.target?.targetInputs || [];
	const current = encounter.primaryTarget.targetInputs;
	if (arrayEquals(current, targetInputs, (a, b) => a.label === b.label)) return;
	encounter.modifyTarget(0, target => {
		target.targetInputs = targetInputs.map(input => TargetInput.clone(input));
	});
};
