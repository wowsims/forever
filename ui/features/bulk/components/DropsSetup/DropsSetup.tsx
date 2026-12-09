import { useFiltersMenuPlayerProps } from '@features/gear/hooks/useFiltersMenuPlayerProps';
import { filterOptionsOf } from '@features/gear/model/filter_options';
import { Profession } from '@generated/proto/common';
import { DatabaseFilters } from '@generated/proto/ui';
import { usePlayer } from '@sim/context/SimHostContext';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { bulkState } from '@sim/settings/bulk_settings';
import { Box } from '@ui-kit/Box';
import { type ReactNode, type RefObject, useMemo, useRef, useState } from 'react';

import { useBulkState } from '../../hooks/useBulkState';
import { useDropsSetup } from '../../hooks/useDropsSetup';
import { dropsActiveFilterCount, dropsDefaultFilters, dropsHiddenIds } from '../../model/drops/filters';
import { dropsPickableIds, dropsTickCount } from '../../model/drops/items';
import { DROPS_RAIL_ALL, type DropsGrouping, dropsSlotRailKey } from '../../model/drops/rail';
import { dropsFiltersOf, setDropsFilters, setDropsItemsIncluded, setDropsSources } from '../../model/drops/settings';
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
	<div className="grid grid-cols-1 gap-4 md:grid-cols-2 md:items-start" data-testid="drops-setup">
		<Box className="grid content-start gap-4" testId="drops-setup-sources">
			{sources}
		</Box>
		<Box className="grid content-start gap-4" testId="drops-setup-items">
			{items}
		</Box>
	</div>
);

// Which dialog is open, the source the sources dialog opens on, the slot the items dialog opens on, and the items
// dialog's grouping, search and pick are the pane's own state. The settings keep the sources, the excluded ids, the
// filters and the preset pick.
export const DropsSetup = () => {
	const player = usePlayer();
	const playerClass = player.getPlayerClass();
	const playerProps = useFiltersMenuPlayerProps(player);
	const { tree, ticked, list, names, dungeonLevels } = useDropsSetup();
	const stored = useBulkState(slice => slice.dropsFilters);
	const filters = useMemo(() => stored ?? dropsDefaultFilters(playerClass), [stored, playerClass]);
	const options = useMemo(
		() =>
			filterOptionsOf(
				list.items.map(entry => entry.item),
				() => undefined,
			),
		[list],
	);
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
						filters={filters}
						hidden={hidden}
						activeFilters={dropsActiveFilterCount(filters, playerClass)}
						filtersMenu={{
							onFiltersChange: edit => {
								const next = DatabaseFilters.clone(dropsFiltersOf(player));
								edit(next);
								setDropsFilters(player, next);
							},
							...playerProps,
							...options,
							// The dialog has no quality row.
							itemQualities: [],
						}}
						onIncludedChange={(ids, included) => setDropsItemsIncluded(player, ids, included)}
					/>
				</>
			}
		/>
	);
};
