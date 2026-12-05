import { type ListItemsConfig, useListItems } from '@features/inputs/hooks/useListItems';
import { keyFor } from '@features/inputs/list_ids';
import { TargetInput } from '@generated/proto/common';
import type { Encounter } from '@sim/raid/encounter';
import { subscribeEncounterField } from '@sim/state/subscriptions';
import { useMemo } from 'react';

import { isTargetInputShown } from '../model/target_inputs';

export interface ShownTargetInput {
	key: number;
	inputIndex: number;
	input: TargetInput;
}

export const useShownTargetInputs = (encounter: Encounter, targetIndex: number): Array<ShownTargetInput> => {
	const config = useMemo(
		(): ListItemsConfig<Encounter, TargetInput> => ({
			storeSubscribe: (subject: Encounter) => subscribeEncounterField(subject, 'targets'),
			getValue: (subject: Encounter) => subject.getTargets()[targetIndex].targetInputs.slice(),
			setValue: (subject: Encounter, newValue: Array<TargetInput>) =>
				subject.modifyTarget(targetIndex, target => {
					target.targetInputs = newValue;
				}),
			newItem: () => TargetInput.create(),
		}),
		[targetIndex],
	);
	const { items, itemConfig, hidden } = useListItems(encounter, config);
	if (hidden) return [];
	return items.flatMap((input, inputIndex) =>
		isTargetInputShown(items, input)
			? [{ key: keyFor(input, inputIndex), inputIndex, input: itemConfig(input, inputIndex).getValue(encounter) ?? input }]
			: [],
	);
};
