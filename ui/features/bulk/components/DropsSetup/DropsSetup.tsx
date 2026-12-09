import { useFiltersMenu } from '@features/gear/hooks/useFiltersMenu';
import { Profession } from '@generated/proto/common';
import { usePlayer } from '@sim/context/SimHostContext';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { bulkState } from '@sim/settings/bulk_settings';
import { Box } from '@ui-kit/Box';
import { type ReactNode, type RefObject, useMemo, useRef, useState } from 'react';

import { useDropsSetup } from '../../context/DropsSetupContext';
import { useBulkState } from '../../hooks/useBulkState';
import { dropsDefaultFilters, dropsHiddenIds } from '../../model/drops/filters';
import { dropsPickableIds, dropsTickCount } from '../../model/drops/items';
import { DROPS_RAIL_ALL, type DropsGrouping, dropsSlotRailKey } from '../../model/drops/rail';
import { setDropsFilters, setDropsItemsIncluded, setDropsSources } from '../../model/drops/settings';
import { dropsQuickPicks, type DropsSourceNode, dropsTicksAfter } from '../../model/drops/sources';
import { DropsItemsCardView } from '../DropsItemsCard';
import { DropsItemsDialogView } from '../DropsItemsDialog';
import { DropsSourcesView } from '../DropsSources';
import { DropsSourcesDialogView } from '../DropsSourcesDialog';

export interface DropsSetupViewProps {
	sources: ReactNode;
	items: ReactNode;
}

export const DropsSetupView = ({ sources, items }: DropsSetupViewProps) => (
	<div className="grid grid-cols-1 gap-4 md:grid-cols-2 md:items-start">
		<Box className="grid content-start gap-4">{sources}</Box>
		<Box className="grid content-start gap-4">{items}</Box>
	</div>
);

// Which dialog is open, the source the sources dialog opens on, the entry the items dialog opens on and its grouping
// are the pane's own state. The items dialog keeps its search and rail pick. The settings keep the sources, the
// excluded ids and the filters.
export const DropsSetup = () => {
	const player = usePlayer();
	const playerClass = player.getPlayerClass();
	const { tree, ticked, list, names, dungeonLevels } = useDropsSetup();
	const stored = useBulkState(slice => slice.dropsFilters);
	const filters = useMemo(() => stored ?? dropsDefaultFilters(playerClass), [stored, playerClass]);
	const items = useMemo(() => list.items.map(entry => entry.item), [list]);
	// One list holds both hands' weapons, so the menu shows one speed pair, which bounds every weapon but an off-hand-only one.
	const filtersMenu = { ...useFiltersMenu({ filters, setFilters: next => setDropsFilters(player, next), items }), canDualWield: false };
	const profession1 = usePlayerStore('profession1');
	const profession2 = usePlayerStore('profession2');
	const professions = useMemo(() => [profession1, profession2].filter(profession => profession !== Profession.ProfessionUnknown), [profession1, profession2]);
	const quickPicks = useMemo(() => dropsQuickPicks(tree, { dungeonLevels, professions }), [tree, dungeonLevels, professions]);
	const [grouping, setGrouping] = useState<DropsGrouping>('slot');
	const hidden = useMemo(() => dropsHiddenIds(list, filters), [list, filters]);
	const [choose, setChoose] = useState<{ open: boolean; target: string | null; showHidden?: boolean }>({ open: false, target: null });
	const [browse, setBrowse] = useState<{ open: boolean; target: string | null }>({ open: false, target: null });
	const searchRef = useRef<HTMLInputElement>(null);
	const browseOpener = useRef<Element | null>(null);
	// A chip that opened the source list leaves the page when the dialog unticks its zone or fills its category. Focus
	// then goes to the search at the close.
	const browseReturn = useMemo<RefObject<HTMLElement | null>>(
		() => ({
			get current() {
				return browseOpener.current?.isConnected === false ? searchRef.current : null;
			},
		}),
		[],
	);
	const onTick = (node: DropsSourceNode, checked: boolean) => setDropsSources(player, dropsTicksAfter(bulkState(player).dropsSources, node, checked));

	return (
		<DropsSetupView
			sources={
				<>
					<DropsSourcesView
						tree={tree}
						ticked={ticked}
						onTick={onTick}
						quickPicks={quickPicks}
						onQuickPick={pick =>
							setDropsSources(player, pick === 'clear' ? [] : dropsTicksAfter(bulkState(player).dropsSources, { leafKeys: pick.keys }, true))
						}
						onBrowse={node => {
							browseOpener.current = document.activeElement;
							setBrowse({ open: true, target: node?.key ?? null });
						}}
						items={dropsTickCount(list.items).total}
						searchRef={searchRef}
					/>
					<DropsSourcesDialogView
						open={browse.open}
						onOpenChange={open => setBrowse({ open, target: null })}
						target={browse.target}
						finalFocus={browseReturn}
						tree={tree}
						ticked={ticked}
						onTick={onTick}
						dungeonLevels={dungeonLevels}
					/>
				</>
			}
			items={
				<>
					<DropsItemsCardView
						list={list}
						hidden={hidden}
						onChoose={slot => {
							if (slot !== undefined) setGrouping('slot');
							setChoose({ open: true, target: slot === undefined ? null : dropsSlotRailKey(slot) });
						}}
						onShowHidden={() => setChoose({ open: true, target: DROPS_RAIL_ALL, showHidden: true })}
						onClear={() => setDropsItemsIncluded(player, dropsPickableIds(list.items), false)}
					/>
					<DropsItemsDialogView
						open={choose.open}
						onOpenChange={open => setChoose({ open, target: null })}
						target={choose.target}
						showHidden={choose.showHidden}
						list={list}
						grouping={grouping}
						onGroupingChange={setGrouping}
						tree={tree}
						names={names}
						hidden={hidden}
						filtersMenu={filtersMenu}
						onIncludedChange={(ids, included) => setDropsItemsIncluded(player, ids, included)}
					/>
				</>
			}
		/>
	);
};
