import { usePlayer } from '@sim/context/SimHostContext';
import { createContext, type ReactNode, useContext, useMemo } from 'react';

import { type DropsSetupState, useDropsSetupRead } from '../hooks/useDropsSetupRead';
import { dropsPickedItemIds, dropsTwoHanderSkipped } from '../model/drops/items';

interface DropsSetupValue extends DropsSetupState {
	/** The ids a run sends, ascending: the ticked items not worn. */
	pickedIds: readonly number[];
	/** The picks a worn two-hander skips. */
	twoHanderSkipped: number;
	sourcesTicked: boolean;
}

// Outside Drops mode, until the database is loaded and with no provider above.
const EMPTY: DropsSetupValue = {
	tree: [],
	ticked: new Set(),
	list: { items: [] },
	names: { zone: () => null, npc: () => null, faction: () => null },
	dungeonLevels: new Map(),
	pickedIds: [],
	twoHanderSkipped: 0,
	sourcesTicked: false,
};

const DropsSetupContext = createContext<DropsSetupValue>(EMPTY);

// Built once for the Setup pane, the Results pane and the run card. The equip toast renders outside the tab and has one of
// its own. The element stays in every mode, so a Gear↔Drops switch remounts nothing under it.
export const DropsSetupProvider = ({ children }: { children?: ReactNode }) => {
	const player = usePlayer();
	const setup = useDropsSetupRead();
	// The setup is rebuilt on every gear change, so the gear its list was built from is the live one.
	const value = useMemo(
		() =>
			setup
				? {
						...setup,
						pickedIds: dropsPickedItemIds(setup.list),
						twoHanderSkipped: dropsTwoHanderSkipped(setup.list, player.getGear(), player.getPlayerSpec()),
						sourcesTicked: setup.ticked.size > 0,
					}
				: EMPTY,
		[setup, player],
	);
	return <DropsSetupContext value={value}>{children}</DropsSetupContext>;
};

export const useDropsSetup = (): DropsSetupValue => useContext(DropsSetupContext);
