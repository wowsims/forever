import { createContext, useContext } from 'react';

export const BULK_TAB_ID = 'bulk-tab';
export const GEAR_TAB_ID = 'gear-tab';
export const SETTINGS_TAB_ID = 'settings-tab';
export const TALENTS_TAB_ID = 'talents-tab';
export const RESULTS_TAB_ID = 'detailed-results-tab-tab';
export const ROTATION_TAB_ID = 'rotation-tab';

// Which tab is open is `SimTabs`' own state; this is how a pane's contents open a sibling tab.
export const TabActivationContext = createContext<(id: string) => void>(() => {
	throw new Error('useActivateTab must be used inside <SimTabs>');
});

export const useActivateTab = (): ((id: string) => void) => useContext(TabActivationContext);

// The Settings tab on the side that is open: on the Upgrades side it keeps the Upgrades strip, as its own Settings tab does.
export const OpenSettingsContext = createContext<() => void>(() => {
	throw new Error('useOpenSettings must be used inside <SimTabs>');
});

export const useOpenSettings = (): (() => void) => useContext(OpenSettingsContext);
