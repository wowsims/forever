import { usePendingIcon, useResolvedIcon } from '@sim/hooks/useResolvedIcon';
import { IconPicker } from '@ui-kit/IconPicker';

import { useIconField } from '../../hooks/useIconField';
import { keptTooltipOf, overwrittenOf } from '../../input';
import type { IconPickerConfig } from './types';

export interface ConnectedIconPickerProps<ModObject, ValueType> {
	modObject: ModObject;
	config: IconPickerConfig<ModObject, ValueType>;
	testId?: string;
}

export const ConnectedIconPicker = <ModObject, ValueType>({ modObject, config, testId }: ConnectedIconPickerProps<ModObject, ValueType>) => {
	const { value, level, set, hidden, disabled, frameProps } = useIconField(modObject, config);

	const icon = useResolvedIcon(config.actionId ?? undefined);
	// Pending, not resolved: a missing improved icon makes the picker write its counter, which would flash while it loads.
	const improvedIcon = usePendingIcon(config.improvedId);
	const improvedIcon2 = usePendingIcon(config.improvedId2);

	if (hidden) return null;

	return (
		<IconPicker
			{...frameProps}
			testId={testId}
			states={config.states}
			icon={icon}
			improvedIcon={improvedIcon}
			improvedIcon2={improvedIcon2}
			keptTooltip={keptTooltipOf(config, modObject, value)}
			{...overwrittenOf(config, modObject, value)}
			value={level}
			onChange={set}
			disabled={disabled}
		/>
	);
};
