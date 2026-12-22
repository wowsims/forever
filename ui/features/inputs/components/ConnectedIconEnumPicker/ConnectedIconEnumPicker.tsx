import { actionIdHref } from '@sim/hooks/useActionId';
import { useActionIds } from '@sim/hooks/useActionIds';
import { useResolvedIcon } from '@sim/hooks/useResolvedIcon';
import { actionIdTooltipProps } from '@sim/proto/action_id/tooltip_data';
import { IconEnumPicker } from '@ui-kit/IconEnumPicker';
import { useState } from 'react';

import { useIconEnumField } from '../../hooks/useIconEnumField';
import { keptTooltipOf, overwrittenOf } from '../../input';
import type { IconEnumPickerConfig, IconEnumValueConfig } from './types';

export interface ConnectedIconEnumPickerProps<ModObject, T> {
	modObject: ModObject;
	config: IconEnumPickerConfig<ModObject, T>;
	testId?: string;
}

export const ConnectedIconEnumPicker = <ModObject, T>({ modObject, config, testId }: ConnectedIconEnumPickerProps<ModObject, T>) => {
	const { value, values, shows, pick, hidden, disabled, frameProps } = useIconEnumField(modObject, config);

	// Only the selection shows until the menu first opens, so the other options fill then. The selection
	// keeps its own icon, so the swatch does not blank while the options fill. Each opening renders again,
	// so values given as a function are read afresh.
	const [openings, setOpenings] = useState(0);
	const selected = values.find(valueConfig => config.equals(valueConfig.value, value));
	const [selectedIcon] = useActionIds([selected && shows(selected) ? selected.actionId : undefined]);
	const icons = useActionIds(values.map(valueConfig => (openings > 0 && shows(valueConfig) ? valueConfig.actionId : undefined)));
	const backupIcon = useResolvedIcon(selected ? undefined : config.backupIconUrl?.(value));

	if (hidden) return null;

	const iconOf = (valueConfig: IconEnumValueConfig<ModObject, T>, index: number) => {
		const icon = icons[index] ?? (valueConfig === selected ? selectedIcon : undefined);
		if (!icon || !valueConfig.buffActionId) return icon;
		return { ...icon, href: actionIdHref(valueConfig.buffActionId) || undefined };
	};

	return (
		<IconEnumPicker
			{...frameProps}
			testId={testId}
			options={values.map((valueConfig, index) => ({
				value: valueConfig.value,
				icon: iconOf(valueConfig, index),
				color: valueConfig.color,
				iconUrl: valueConfig.iconUrl,
				text: valueConfig.text,
				tooltip: valueConfig.tooltip,
				tooltipProps:
					valueConfig.buffActionId && shows(valueConfig) ? actionIdTooltipProps(valueConfig.buffActionId, { useBuffAura: true }) : undefined,
				hidden: !shows(valueConfig),
				...(openings > 0 && shows(valueConfig) && !config.equals(valueConfig.value, config.zeroValue)
					? overwrittenOf(config, modObject, valueConfig.value)
					: undefined),
			}))}
			equals={config.equals}
			zeroValue={config.zeroValue}
			backupIcon={backupIcon}
			tooltip={config.tooltip}
			keptTooltip={keptTooltipOf(config, modObject, value)}
			{...overwrittenOf(config, modObject, value)}
			direction={config.direction}
			numColumns={typeof config.numColumns === 'function' ? config.numColumns(modObject) : config.numColumns}
			footer={config.footer}
			onOpenChange={open => {
				if (open) setOpenings(count => count + 1);
			}}
			value={value}
			onChange={pick}
			disabled={disabled}
		/>
	);
};
