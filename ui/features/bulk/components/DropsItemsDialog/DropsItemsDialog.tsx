import { FiltersButton, FiltersMenuView, type FiltersMenuViewProps } from '@features/gear/components/FiltersMenu';
import { activeFilterCount } from '@features/gear/model/active_filters';
import { railStep } from '@features/gear/model/rail';
import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import { Dialog } from '@ui-kit/Dialog';
import { useMediumLayout } from '@ui-kit/hooks/useMediumLayout';
import { Icon } from '@ui-kit/Icon';
import { SearchField } from '@ui-kit/TextField';
import { ToggleGroup } from '@ui-kit/ToggleGroup';
import { type KeyboardEvent, useMemo, useState } from 'react';

import { DROPS_FILTER_ROWS, dropsMatchesSearch } from '../../model/drops/filters';
import { type DropsItemList, dropsPickableIds } from '../../model/drops/items';
import { DROPS_RAIL_ALL, type DropsGrouping, dropsOtherSources, dropsRailGroups, dropsRailKeys, dropsRailParents } from '../../model/drops/rail';
import type { DropsNames, DropsSourceNode } from '../../model/drops/sources';
import { DropsItemsList } from '../DropsItemsList';
import { DropsItemsRail } from '../DropsItemsRail';

export interface DropsItemsDialogViewProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	list: DropsItemList;
	grouping: DropsGrouping;
	onGroupingChange: (grouping: DropsGrouping) => void;
	/** The Sources tree the list was picked from, whose leaf order the source grouping follows. */
	tree: readonly DropsSourceNode[];
	names: DropsNames;
	/** The ids of the listed items the filters hide. They sit in the hidden sheet, and a ticked one still runs. */
	hidden: ReadonlySet<number>;
	/** Drops' own filters and what the menu offers. They only change what the dialog shows. */
	filtersMenu: Omit<FiltersMenuViewProps, 'open' | 'onOpenChange' | 'rows'>;
	/**
	 * Called with an entry's non-worn ids, the hidden ones included, from its rail box, Select all or Clear selection.
	 * Called with its hidden ids from Clear selected, or with one row's id.
	 */
	onIncludedChange: (ids: readonly number[], included: boolean) => void;
	/** The rail key the dialog opens on. */
	target?: string | null;
	/** Whether a new `target` opens the hidden sheet or closes it. */
	showHidden?: boolean;
}

const t = (key: string) => i18n.t(`bulk_tab.drops.setup.${key}`);

// Search, the filters and the rail pick live here and reach nothing that runs. The rail is built from the items the
// search leaves, and its counts and boxes hold the ones the filters hide. The list leaves those out and its hidden sheet
// holds them. Below md the rail has no boxes, so Select all and Clear selection sit above the list and reach the hidden
// items too.
export const DropsItemsDialogView = ({
	open,
	onOpenChange,
	list,
	grouping,
	onGroupingChange,
	tree,
	names,
	hidden,
	filtersMenu,
	onIncludedChange,
	target = null,
	showHidden = false,
}: DropsItemsDialogViewProps) => {
	const [search, setSearch] = useState('');
	const [pick, setPick] = useState(DROPS_RAIL_ALL);
	const [hiddenOpen, setHiddenOpen] = useState(false);
	const [shownTarget, setShownTarget] = useState<string | null>(null);
	// A new target picks its entry once, so an entry picked after it stays. It clears the search, which could hide the entry.
	if (target !== shownTarget) {
		setShownTarget(target);
		if (target) {
			setPick(target);
			setSearch('');
			setHiddenOpen(showHidden);
		}
	}
	const [filtersOpen, setFiltersOpen] = useState(false);
	const [opened, setOpened] = useState<ReadonlySet<string>>(new Set());
	const medium = useMediumLayout();

	const found = useMemo(() => ({ items: list.items.filter(entry => dropsMatchesSearch(entry, search, names)) }), [list, search, names]);
	const parents = useMemo(() => (grouping === 'source' ? dropsRailParents(found, tree, names) : []), [found, grouping, tree, names]);
	const groups = useMemo(() => dropsRailGroups(found, grouping, parents), [found, grouping, parents]);
	const picked = groups.find(group => group.key === pick) ?? groups[0];
	const toggleParent = (key: string) =>
		setOpened(was => {
			const next = new Set(was);
			if (!next.delete(key)) next.add(key);
			return next;
		});
	const pickedIds = dropsPickableIds(picked.items);
	const shown = picked.items.filter(entry => !hidden.has(entry.item.id));
	const hiddenItems = picked.items.filter(entry => hidden.has(entry.item.id));
	// A pick, a search or a filters edit that leaves the entry no hidden item closes the sheet, so a later entry does not
	// reopen it.
	if (hiddenOpen && hiddenItems.length === 0) setHiddenOpen(false);

	const railKeys = dropsRailKeys(groups, { grouping, picked: picked.key, medium, opened });

	// On the popup, through `Dialog`'s own prop, as the gear picker's rail does. The filters menu is a dialog of its own.
	const onRailKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
		if (!open || filtersOpen) return;
		const next = railStep(railKeys, picked.key, event.key);
		if (next === null) return;
		event.preventDefault();
		setPick(next);
	};

	return (
		<Dialog
			open={open}
			onOpenChange={onOpenChange}
			size="full"
			bodyClassName="min-h-0"
			title={t('items_title')}
			onKeyDown={onRailKeyDown}
			testId="drops-items-dialog">
			<div className="flex flex-wrap items-center gap-2">
				<SearchField
					value={search}
					onChange={setSearch}
					placeholder={i18n.t('common.search')}
					inputClassName="max-w-48"
					inputTestId="drops-items-search"
				/>
				<FiltersButton
					active={activeFilterCount(filtersMenu.filters, DROPS_FILTER_ROWS, filtersMenu)}
					onClick={() => setFiltersOpen(true)}
					testId="drops-items-filters-button"
				/>
				<ToggleGroup
					size="sm"
					tone="neutral"
					className="ms-auto"
					aria-label={t('items_title')}
					value={grouping}
					options={[
						{ value: 'slot', label: t('by_slot') },
						{ value: 'source', label: t('by_source') },
					]}
					onChange={next => {
						setPick(DROPS_RAIL_ALL);
						onGroupingChange(next);
					}}
				/>
			</div>
			<div className="flex min-h-0 flex-1 gap-(--modal-padding) max-md:flex-col max-md:gap-2">
				<DropsItemsRail
					grouping={grouping}
					groups={groups}
					parents={parents}
					picked={picked}
					opened={opened}
					onPick={setPick}
					onToggleParent={toggleParent}
					onIncludedChange={onIncludedChange}
					medium={medium}
				/>
				<div className="flex min-h-0 min-w-0 flex-1 flex-col gap-2">
					{!medium && (
						<div className="flex flex-wrap items-center justify-end gap-2">
							<Button variant="field" size="sm" disabled={pickedIds.length === 0} onClick={() => onIncludedChange(pickedIds, true)}>
								<Icon name="check" />
								{t('select_all')}
							</Button>
							<Button variant="outline-secondary" size="sm" disabled={pickedIds.length === 0} onClick={() => onIncludedChange(pickedIds, false)}>
								<Icon name="xmark" />
								{t('clear_selection')}
							</Button>
						</div>
					)}
					<DropsItemsList
						shown={shown}
						hidden={hiddenItems}
						sheetOpen={hiddenOpen}
						onSheetOpenChange={setHiddenOpen}
						sourcesOf={entry => dropsOtherSources(entry, picked.source, names)}
						onIncludedChange={onIncludedChange}
						medium={medium}
					/>
				</div>
			</div>
			<FiltersMenuView rows={DROPS_FILTER_ROWS} open={filtersOpen} onOpenChange={setFiltersOpen} {...filtersMenu} />
		</Dialog>
	);
};
