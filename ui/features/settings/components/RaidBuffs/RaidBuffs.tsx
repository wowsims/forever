import type { IconPickerStatOption, RenderableStatOptions } from '@features/settings/model/stat_options';
import { useMemo } from 'react';

import { StatOptionRows } from '../OptionRows/StatOptionRows';

export interface RaidBuffsProps {
	options: ReadonlyArray<RenderableStatOptions>;
	/** On/off options listed after the rest, such as the debuffs no stat filter covers. */
	miscOptions: ReadonlyArray<IconPickerStatOption>;
}

export const RaidBuffs = ({ options, miscOptions }: RaidBuffsProps) => (
	<StatOptionRows options={useMemo(() => [...options, ...miscOptions], [options, miscOptions])} />
);
