import { FiltersButton, type FiltersMenuRow, FiltersMenuView, type FiltersMenuViewProps } from '@features/gear/components/FiltersMenu';
import { railStep } from '@features/gear/model/rail';
import type { DatabaseFilters } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { BooleanPicker } from '@ui-kit/BooleanPicker';
import { Button } from '@ui-kit/Button';
import { Dialog } from '@ui-kit/Dialog';
import { Field } from '@ui-kit/Field';
import { useMediumLayout } from '@ui-kit/hooks/useMediumLayout';
import { Icon } from '@ui-kit/Icon';
import { Pill } from '@ui-kit/Pill';
import { SearchField } from '@ui-kit/TextField';
import { ToggleGroup } from '@ui-kit/ToggleGroup';
import { itemQualityClassName } from '@ui-kit/utils/css';
import { VirtualList } from '@ui-kit/VirtualList';
import clsx from 'clsx';
import { Fragment, type KeyboardEvent, type ReactNode, useEffect, useId, useMemo, useRef, useState } from 'react';
import { useMeasure } from 'react-use';

import { dropsMatchesSearch, dropsPassesFilters } from '../../model/drops/filters';
import { type DropsItem, type DropsItemList, dropsPickableIds, dropsPicked, dropsTickCount } from '../../model/drops/items';
import {
	DROPS_RAIL_ALL,
	type DropsGrouping,
	dropsOtherSources,
	type DropsRailGroup,
	dropsRailGroups,
	dropsRailKeys,
	dropsRailParents,
} from '../../model/drops/rail';
import { type DropsNames, type DropsSourceNode, tickState } from '../../model/drops/sources';
import { DropsBoePill } from '../DropsBoePill';
import { DropsItemIcon } from '../DropsItemIcon';
import { DropsSourceList } from '../DropsSourceList';
import { DropsTickRow } from '../DropsTickRow';

export interface DropsItemsDialogViewProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	list: DropsItemList;
	grouping: DropsGrouping;
	onGroupingChange: (grouping: DropsGrouping) => void;
	/** The Sources tree the list was picked from, whose leaf order the source grouping follows. */
	tree: readonly DropsSourceNode[];
	names: DropsNames;
	/** Drops' own filters, which only change what the dialog shows. */
	filters: DatabaseFilters;
	activeFilters: number;
	filtersMenu: Omit<FiltersMenuViewProps, 'open' | 'onOpenChange' | 'slot' | 'rows' | 'filters'>;
	/** Called with the shown, non-worn ids under a rail box, Select all or Clear selection, or one row's id. */
	onIncludedChange: (ids: readonly number[], included: boolean) => void;
	/** The rail key the dialog opens on. */
	target?: string | null;
}

// No source, raid, faction or required level row: the Sources tree and the level 45 cutoff decide those.
const FILTER_ROWS: ReadonlyArray<FiltersMenuRow> = ['ilvl', 'stats', 'bonus', 'armor', 'weapons', 'ranged'];

// Below md a row puts its sources under the name. Both lines fit the same height.
const ROW_HEIGHT = 40;
// The list holds a column of items per this many pixels of its width, up to the limit, and fills them across.
const COLUMN_MIN_WIDTH = 480;
const MAX_COLUMNS = 3;

const t = (key: string) => i18n.t(`bulk_tab.drops.setup.${key}`);

const RAIL_NAV = clsx(
	'shrink-0 border-border max-md:-mx-(--modal-padding) max-md:flex max-md:scrollbar-none max-md:overflow-x-auto max-md:border-b max-md:px-(--modal-padding) md:w-72 md:overflow-y-auto md:border-e',
);
const RAIL_ENTRY = clsx(
	'flex shrink-0 cursor-pointer items-center border-b-2 border-transparent p-2 leading-normal text-link transition-colors duration-150 ease-in-out select-none hover:text-link-hover focus-visible:focus-ring-inset data-active:border-primary data-active:text-white',
);

interface RailProps {
	label: string;
	/** The rail key the dialog opened on. */
	target: string | null;
	children: ReactNode;
}

// The rail scrolls, sideways below md, so the entry the dialog opens on can sit outside it. The rail mounts with the
// dialog's popup, later than the dialog itself, so the scroll is its own.
const Rail = ({ label, target, children }: RailProps) => {
	const ref = useRef<HTMLElement>(null);
	useEffect(() => {
		if (target) ref.current?.querySelector('[data-active]')?.scrollIntoView({ block: 'nearest' });
	}, [target]);
	return (
		<nav ref={ref} aria-label={label} className={RAIL_NAV} data-testid="drops-items-rail">
			{children}
		</nav>
	);
};

interface RailEntryProps {
	group: DropsRailGroup;
	title?: string;
	active: boolean;
	onClick: () => void;
	/** The smaller entry of the row of the picked parent's sources. */
	compact?: boolean;
}

// A tab of the rail below md, its counts raised beside the name.
const RailEntry = ({ group, title = group.title, active, onClick, compact }: RailEntryProps) => {
	const { ticked, total } = dropsTickCount(group.items);
	return (
		<Button
			variant="unstyled"
			aria-current={active ? 'true' : undefined}
			data-active={active ? '' : undefined}
			className={clsx(RAIL_ENTRY, compact ? 'text-xs font-normal' : 'text-sm font-bold')}
			onClick={onClick}>
			<span className="min-w-0 grow truncate">{title}</span>
			<span className="-mt-px shrink-0 self-start ps-px text-xs leading-none font-normal tabular-nums">
				{ticked}/{total}
			</span>
		</Button>
	);
};

interface RailRowProps {
	group: DropsRailGroup;
	active: boolean;
	onClick: () => void;
	onIncludedChange: DropsItemsDialogViewProps['onIncludedChange'];
	expanded?: boolean;
}

// The rail from md up: a box that ticks every shown, non-worn item of the row, then the name and counts, which pick the
// row or open a parent, and a parent's chevron at the end.
const RailRow = ({ group, active, onClick, onIncludedChange, expanded }: RailRowProps) => {
	const { ticked, total } = dropsTickCount(group.items);
	return (
		<DropsTickRow
			label={group.title}
			state={tickState(ticked, total)}
			disabled={total === 0}
			onTick={checked => onIncludedChange(dropsPickableIds(group.items), checked)}
			count={
				<span className="shrink-0 tabular-nums">
					{ticked}/{total}
				</span>
			}
			expanded={expanded}
			onClick={onClick}
			active={active}
		/>
	);
};

interface ItemRowProps {
	entry: DropsItem;
	sources: readonly string[];
	onIncludedChange: DropsItemsDialogViewProps['onIncludedChange'];
}

// Box, icon and name share one field, so the name ticks the box and a worn row dims once, through the field's disabled look.
// A press on the first source or the tags ticks the box too, and the box stays the keyboard's way in. A press in the
// sources list reaches the row through React alone, since the list sits in a portal, and ticks nothing.
const ItemRow = ({ entry, sources, onIncludedChange }: ItemRowProps) => {
	const { item, worn, included, tags } = entry;
	const id = useId();

	return (
		<div
			className="flex h-full min-w-0 cursor-pointer items-center gap-2 px-1 hover:bg-gray-800 in-data-[stripe=even]:not-hover:bg-table-odd in-data-[stripe=odd]:not-hover:bg-table-even"
			data-testid="drops-item-row"
			data-worn={worn ? '' : undefined}
			onClick={event => {
				const target = event.target as Element;
				if (!worn && event.currentTarget.contains(target) && !target.closest('label, input, button, a, [role="checkbox"]'))
					onIncludedChange([item.id], !included);
			}}>
			<Field.Root
				id={id}
				layout="inline"
				size="xs"
				disabled={worn}
				className="ui-boolean-picker min-w-0 grow max-md:grid max-md:grid-cols-[auto_minmax(0,1fr)] max-md:content-center max-md:gap-y-0">
				<span className="flex shrink-0 items-center gap-2 max-md:row-span-2">
					<BooleanPicker id={id} value={dropsPicked(entry)} disabled={worn} onChange={checked => onIncludedChange([item.id], checked)} />
					<DropsItemIcon id={item.id} item={item} name={item.name} size="sm" navigate={false} tabIndex={-1} />
				</span>
				<span className="flex min-w-0 grow items-center gap-2">
					<Field.Label className={clsx('min-w-0 cursor-pointer truncate text-base', itemQualityClassName(item.quality))}>{item.name}</Field.Label>
					<DropsBoePill item={item} />
				</span>
				{!worn && sources.length > 0 && (
					<span className="flex min-w-0 text-xs text-gray-400 md:max-w-2/5">
						<DropsSourceList sources={sources} />
					</span>
				)}
			</Field.Root>
			{worn && <span className="max-w-2/5 min-w-0 truncate text-xs text-gray-400">{i18n.t('bulk_tab.drops.worn')}</span>}
			{tags.map(tag => (
				<Pill key={tag} size="xs" rounded="xs" testId="drops-item-tag" className="shrink-0">
					{i18n.t(`bulk_tab.drops.items.tags.${tag}`)}
				</Pill>
			))}
		</div>
	);
};

// Search, the filters and the rail pick live here and reach nothing that runs. The rail is built from the items search
// and the filters leave. From md up each rail row has a box, and by source a parent only opens. Below md the rail is a
// row of chips with no boxes, so Select all and Clear selection sit above the list.
export const DropsItemsDialogView = ({
	open,
	onOpenChange,
	list,
	grouping,
	onGroupingChange,
	tree,
	names,
	filters,
	activeFilters,
	filtersMenu,
	onIncludedChange,
	target = null,
}: DropsItemsDialogViewProps) => {
	const [search, setSearch] = useState('');
	const [pick, setPick] = useState(DROPS_RAIL_ALL);
	const [shownTarget, setShownTarget] = useState<string | null>(null);
	// A new target picks its entry once, so an entry picked after it stays.
	if (target !== shownTarget) {
		setShownTarget(target);
		if (target) setPick(target);
	}
	const [filtersOpen, setFiltersOpen] = useState(false);
	const listRef = useRef<HTMLDivElement>(null);
	const [paneRef, { width }] = useMeasure<HTMLDivElement>();
	const columns = Math.max(1, Math.min(MAX_COLUMNS, Math.floor(width / COLUMN_MIN_WIDTH)));

	const [opened, setOpened] = useState<ReadonlySet<string>>(new Set());
	const medium = useMediumLayout();

	const visible = useMemo(
		() => ({ items: list.items.filter(entry => dropsPassesFilters(entry.item, filters) && dropsMatchesSearch(entry, search, names)) }),
		[list, filters, search, names],
	);
	const parents = useMemo(() => (grouping === 'source' ? dropsRailParents(visible, tree, names) : []), [visible, grouping, tree, names]);
	const groups = useMemo(() => dropsRailGroups(visible, grouping, parents), [visible, grouping, parents]);
	const picked = groups.find(group => group.key === pick) ?? groups[0];
	const pickedParent = parents.find(parent => parent.group.key === (picked.parent ?? picked.key));
	const toggle = (key: string) =>
		setOpened(was => {
			const next = new Set(was);
			if (!next.delete(key)) next.add(key);
			return next;
		});
	const shown = picked.items;
	const shownIds = dropsPickableIds(shown);
	const sourcesOf = (entry: DropsItem) => dropsOtherSources(entry, picked.source, names);

	const railEntry = (group: DropsRailGroup, extra?: Partial<RailEntryProps>) => (
		<RailEntry key={group.key} group={group} active={group.key === picked.key} onClick={() => setPick(group.key)} {...extra} />
	);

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
				<FiltersButton active={activeFilters} onClick={() => setFiltersOpen(true)} testId="drops-items-filters-button" />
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
				{!medium ? (
					<Rail label={t(grouping === 'slot' ? 'by_slot' : 'by_source')} target={target}>
						{(grouping === 'slot' ? groups : [groups[0], ...parents.map(parent => parent.group)]).map(group => railEntry(group))}
					</Rail>
				) : grouping === 'slot' ? (
					<Rail label={t('by_slot')} target={target}>
						{groups.map(group => (
							<RailRow
								key={group.key}
								group={group}
								active={group.key === picked.key}
								onClick={() => setPick(group.key)}
								onIncludedChange={onIncludedChange}
							/>
						))}
					</Rail>
				) : (
					<Rail label={t('by_source')} target={target}>
						<RailRow
							group={groups[0]}
							active={groups[0].key === picked.key}
							onClick={() => setPick(DROPS_RAIL_ALL)}
							onIncludedChange={onIncludedChange}
						/>
						{parents.map(parent => {
							const expanded = opened.has(parent.group.key);
							return (
								<Fragment key={parent.group.key}>
									<RailRow
										group={parent.group}
										active={parent.group.key === picked.key}
										expanded={expanded}
										onClick={() => toggle(parent.group.key)}
										onIncludedChange={onIncludedChange}
									/>
									{expanded && (
										<div className="ms-2 grid border-s border-border pb-1">
											{parent.leaves.map(leaf => (
												<RailRow
													key={leaf.key}
													group={leaf}
													active={leaf.key === picked.key}
													onClick={() => setPick(leaf.key)}
													onIncludedChange={onIncludedChange}
												/>
											))}
										</div>
									)}
								</Fragment>
							);
						})}
					</Rail>
				)}
				{grouping === 'source' && !medium && pickedParent && (
					<nav aria-label={pickedParent.group.title} className={clsx(RAIL_NAV, 'max-md:-mt-2')} data-testid="drops-items-subrail">
						{railEntry(pickedParent.group, {
							title: i18n.t('bulk_tab.drops.setup.all_of', { name: pickedParent.group.title }),
							compact: true,
						})}
						{pickedParent.leaves.map(leaf => railEntry(leaf, { compact: true }))}
					</nav>
				)}
				<div ref={paneRef} className="flex min-h-0 min-w-0 flex-1 flex-col gap-2">
					{!medium && (
						<div className="flex flex-wrap items-center justify-end gap-2">
							<Button variant="field" size="sm" disabled={shownIds.length === 0} onClick={() => onIncludedChange(shownIds, true)}>
								<Icon name="check" />
								{t('select_all')}
							</Button>
							<Button variant="outline-secondary" size="sm" disabled={shownIds.length === 0} onClick={() => onIncludedChange(shownIds, false)}>
								<Icon name="xmark" />
								{t('clear_selection')}
							</Button>
						</div>
					)}
					{shown.length === 0 ? (
						<p className="mb-0 text-sm text-gray-400">{t('no_match')}</p>
					) : (
						<div ref={listRef} className="min-h-0 flex-1 overflow-x-hidden overflow-y-auto" data-testid="drops-item-list" tabIndex={0}>
							<VirtualList
								count={Math.ceil(shown.length / columns)}
								rowHeight={ROW_HEIGHT}
								getScrollElement={() => listRef.current}
								renderRow={index => (
									<div className="grid h-full gap-x-2" style={{ gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))` }}>
										{shown.slice(index * columns, (index + 1) * columns).map(entry => (
											<ItemRow key={entry.item.id} entry={entry} sources={sourcesOf(entry)} onIncludedChange={onIncludedChange} />
										))}
									</div>
								)}
							/>
						</div>
					)}
				</div>
			</div>
			<FiltersMenuView rows={FILTER_ROWS} open={filtersOpen} onOpenChange={setFiltersOpen} filters={filters} {...filtersMenu} />
		</Dialog>
	);
};
