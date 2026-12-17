import { useSimHost } from '@sim/context/SimHostContext';
import { useTypedLocalStorage } from '@ui-kit/hooks/useTypedLocalStorage';

import { PRESET_BUILDS_COLLAPSED_STORAGE_KEY } from '../storage_keys';

const parseCollapsed = (value: unknown): boolean | undefined => (typeof value === 'boolean' ? value : undefined);

export const usePresetBuildCollapsed = () => {
	const host = useSimHost();
	const [stored, setStored] = useTypedLocalStorage<boolean>(host.getStorageKey(PRESET_BUILDS_COLLAPSED_STORAGE_KEY), parseCollapsed, false);
	const collapsed = stored ?? false;
	const toggleCollapsed = () => setStored(!collapsed);

	return {
		collapsible: {
			expanded: !collapsed,
			onToggle: toggleCollapsed,
		},
	};
};
