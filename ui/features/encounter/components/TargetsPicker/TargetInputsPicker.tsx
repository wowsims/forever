import { InputType } from '@generated/proto/common';
import type { Encounter } from '@sim/raid/encounter';
import type { ControlSize } from '@ui-kit/Field';
import { FieldGrid } from '@ui-kit/FieldGrid';

import type { ShownTargetInput } from '../../hooks/useTargetInputs';
import { TargetInputPicker } from './TargetInputPicker';

export interface TargetInputsPickerProps {
	encounter: Encounter;
	targetIndex: number;
	inputs: ReadonlyArray<ShownTargetInput>;
	flagSize?: ControlSize;
}

/**
 * The inputs a target preset declares, one picker per input: the fields two to a row, then each Bool
 * input on a row of its own, so a checkbox never sits beside a field. The preset fixes the set, so
 * nothing is added, removed or moved here.
 */
export const TargetInputsPicker = ({ encounter, targetIndex, inputs, flagSize }: TargetInputsPickerProps) => {
	if (!inputs.length) return null;
	const picker = ({ key, inputIndex, input }: ShownTargetInput, size?: ControlSize) => (
		<TargetInputPicker key={key} encounter={encounter} targetIndex={targetIndex} inputIndex={inputIndex} input={input} size={size} />
	);
	const fields = inputs.filter(({ input }) => input.inputType !== InputType.Bool);
	const flags = inputs.filter(({ input }) => input.inputType === InputType.Bool);

	return (
		<div className="flex flex-col gap-2" data-testid="target-inputs-picker">
			{fields.length > 0 && <FieldGrid className="grid-cols-2">{fields.map(input => picker(input))}</FieldGrid>}
			{flags.map(input => picker(input, flagSize))}
		</div>
	);
};
