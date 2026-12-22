import type { Player } from '@sim/player/player';

import type { KeptInput } from '../../input';
import type { IconPickerConfig } from '../ConnectedIconPicker/types';

export interface MultiIconPickerConfig<ModObject> extends KeptInput<ModObject, boolean> {
	inputs: Array<IconPickerConfig<ModObject, any>>;
	label?: string;
	tooltip?: string;
	showWhen?: (obj: Player<any>) => boolean;
}
