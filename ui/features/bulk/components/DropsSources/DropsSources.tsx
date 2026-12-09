import { Combobox } from '@base-ui/react/combobox';
import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import { Chip } from '@ui-kit/Chip';
import { Input } from '@ui-kit/FormControl';
import { usePortalContainer } from '@ui-kit/hooks/usePortalContainer';
import { Icon } from '@ui-kit/Icon';
import { Pill } from '@ui-kit/Pill';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import clsx from 'clsx';
import { type RefObject, useId, useMemo, useRef, useState } from 'react';

import {
	DROPS_SEARCH_MIN_LENGTH,
	dropsNodeState,
	type DropsQuickPick,
	type DropsSearchHit,
	type DropsSourceChip,
	dropsSourceChips,
	type DropsSourceNode,
	dropsSourceSearch,
} from '../../model/drops/sources';

export interface DropsSourcesViewProps {
	tree: readonly DropsSourceNode[];
	/** The ticked leaf keys, which may name nodes the tree does not list. */
	ticked: ReadonlySet<string>;
	onTick: (node: DropsSourceNode, checked: boolean) => void;
	quickPicks: readonly DropsQuickPick[];
	onQuickPick: (pick: DropsQuickPick | 'clear') => void;
	/** Opens the source list, on a chip's node when given. */
	onBrowse: (node?: DropsSourceNode) => void;
	/** The distinct items of the ticked sources, as the Items card counts them. */
	items: number;
	/** The search field, which takes focus when a chip that held it leaves. */
	searchRef: RefObject<HTMLInputElement | null>;
}

const t = (key: string, values: Record<string, unknown> = {}) => i18n.t(`bulk_tab.drops.setup.${key}`, values);

const HIT_ICONS = { checked: 'check', mixed: 'minus', unchecked: 'plus' } as const;

const HitLabel = ({ hit }: { hit: DropsSearchHit }) => {
	const { label } = hit.node;
	const [start, end] = hit.match;
	return (
		<>
			{label.slice(0, start)}
			<strong>{label.slice(start, end)}</strong>
			{label.slice(end)}
		</>
	);
};

type SearchProps = Pick<DropsSourcesViewProps, 'tree' | 'ticked' | 'onTick'> & { inputRef: RefObject<HTMLInputElement | null> };

// Base UI's multiple combobox with the shown hits that read checked as its value, so a press on a hit toggles its node.
// A press keeps the query and the list open, so several hits of one query can be picked in a row.
const SourceSearch = ({ tree, ticked, onTick, inputRef }: SearchProps) => {
	const [query, setQuery] = useState('');
	const [open, setOpen] = useState(false);
	const portalContainer = usePortalContainer();
	const anchor = useRef<HTMLDivElement>(null);

	const groups = useMemo(() => dropsSourceSearch(tree, query), [tree, query]);
	const items = useMemo(() => groups.map(group => ({ value: group.category.key, label: group.category.label, items: group.hits })), [groups]);
	const selected = groups.flatMap(group => group.hits).filter(hit => dropsNodeState(hit.node, ticked) === 'checked');
	const searchable = query.trim().length >= DROPS_SEARCH_MIN_LENGTH;

	return (
		<Combobox.Root
			multiple
			autoHighlight
			items={items}
			filter={null}
			value={selected}
			onValueChange={(next: DropsSearchHit[], details) => {
				if (details.reason !== 'item-press') return;
				const keys = new Set(next.map(hit => hit.node.key));
				const was = new Set(selected.map(hit => hit.node.key));
				const changed = next.find(hit => !was.has(hit.node.key)) ?? selected.find(hit => !keys.has(hit.node.key));
				if (changed) onTick(changed.node, keys.has(changed.node.key));
			}}
			inputValue={query}
			onInputValueChange={(next, details) => {
				if (details.isItemPress) return;
				// Base UI clears the input once the list unmounts, which a query below the minimum does without a close.
				if (details.reason === 'input-clear' && query.trim().length < DROPS_SEARCH_MIN_LENGTH) return;
				setQuery(next);
			}}
			open={open && searchable}
			onOpenChange={(next, details) => {
				if (!next && details.reason === 'item-press') details.cancel();
				else setOpen(next);
			}}
			itemToStringLabel={(hit: DropsSearchHit) => hit.node.label}
			isItemEqualToValue={(a: DropsSearchHit, b: DropsSearchHit) => a.node.key === b.node.key}>
			<Combobox.InputGroup ref={anchor} className="relative">
				<Icon name="magnifying-glass" className="pointer-events-none absolute top-1/2 left-2 -translate-y-1/2 text-gray-400" />
				<Combobox.Input
					ref={inputRef}
					render={<Input className="pl-8" />}
					aria-label={t('search_sources')}
					placeholder={t('search_sources_placeholder')}
				/>
			</Combobox.InputGroup>
			<Combobox.Portal container={portalContainer ?? undefined}>
				<Combobox.Positioner className="z-dropdown w-(--anchor-width) max-w-(--available-width)" anchor={anchor} align="start" sideOffset={2}>
					<Combobox.Popup className="flex max-h-(--available-height) flex-col border border-surface-border bg-surface-raised py-1 text-ui text-foreground shadow-popup">
						<Combobox.Empty className="px-2 py-1 text-secondary empty:hidden">{t('search_sources_empty')}</Combobox.Empty>
						<Combobox.List className="max-h-96 min-h-0 overflow-y-auto">
							{(group: (typeof items)[number]) => (
								<Combobox.Group key={group.value} items={group.items}>
									<Combobox.GroupLabel className="px-2 pt-2 pb-1 text-xs text-gray-400 uppercase">{group.label}</Combobox.GroupLabel>
									<Combobox.Collection>
										{(hit: DropsSearchHit) => {
											const state = dropsNodeState(hit.node, ticked);
											return (
												<Combobox.Item
													key={hit.node.key}
													value={hit}
													className="flex cursor-pointer items-center gap-2 px-2 py-1 outline-none select-none data-highlighted:bg-surface-hover">
													<Icon
														name={HIT_ICONS[state]}
														fixedWidth
														className={state === 'unchecked' ? 'shrink-0 text-gray-400' : 'shrink-0 text-primary'}
													/>
													<span className="min-w-0 grow truncate">
														<HitLabel hit={hit} />
														{hit.detail && <span className="text-gray-400"> · {hit.detail}</span>}
														{state === 'mixed' && <span className="sr-only">, {t('partly_picked')}</span>}
													</span>
													<span className="shrink-0 text-xs text-gray-400">
														{t('item_count', { count: hit.node.itemIds.length })}
													</span>
												</Combobox.Item>
											);
										}}
									</Combobox.Collection>
								</Combobox.Group>
							)}
						</Combobox.List>
					</Combobox.Popup>
				</Combobox.Positioner>
			</Combobox.Portal>
		</Combobox.Root>
	);
};

// Above this many sources a zone's tooltip lists them in two columns.
const TOOLTIP_ONE_COLUMN_MAX = 10;

interface SourceChipProps {
	chip: DropsSourceChip;
	ticked: ReadonlySet<string>;
	/** A zone's chip lists the zone's sources in a tooltip and in its description. */
	listsSources: boolean;
	onShow: () => void;
	onRemove: () => void;
}

const SourceChip = ({ chip, ticked, listsSources, onShow, onRemove }: SourceChipProps) => {
	const { node, detail, ticks } = chip;
	const tooltipId = useId();
	const name = [node.label, ...(detail ? [detail] : []), ...(ticks ? [t('sources_of', { ticked: ticks.leaves, total: node.leafKeys.length })] : [])].join(
		', ',
	);
	const names = (sources: readonly DropsSourceNode[]) => sources.map(source => source.label).join(', ');
	const picked = node.children.filter(source => ticked.has(source.key));
	const unpicked = node.children.filter(source => !ticked.has(source.key));
	const twoColumns = node.children.length > TOOLTIP_ONE_COLUMN_MAX;
	return (
		<li className="flex max-w-full min-w-0">
			<Chip
				nameProps={{
					className: 'ui-chip-name min-w-0',
					'aria-label': t('show_source', { name }),
					...(listsSources ? { 'aria-describedby': `${tooltipId}-text`, ...tooltipAnchorProps(tooltipId) } : {}),
				}}
				className="max-w-full min-w-0"
				onSelect={onShow}
				label={
					<span className="flex min-w-0 items-center gap-2">
						<span className="truncate">
							{node.label}
							{detail && <span className="text-gray-400"> · {detail}</span>}
						</span>
						{ticks && (
							<span className="shrink-0 text-gray-400 tabular-nums">
								{ticks.leaves}/{node.leafKeys.length}
							</span>
						)}
						<Pill size="xs" count className="shrink-0">
							{ticks ? ticks.items : node.itemIds.length}
						</Pill>
					</span>
				}
				confirmDelete={false}
				deleteLabel={t('remove', { name })}
				onDelete={onRemove}
				testId="drops-source-chip"
			/>
			{listsSources && (
				<>
					<span id={`${tooltipId}-text`} className="sr-only">
						{[
							...(picked.length > 0 ? [t('sources_picked', { names: names(picked) })] : []),
							...(unpicked.length > 0 ? [t('sources_not_picked', { names: names(unpicked) })] : []),
						].join('. ')}
					</span>
					<Tooltip
						id={tooltipId}
						align="start"
						maxWidth={twoColumns ? 'max-w-tooltip-dropdown max-md:max-w-tooltip-sm' : undefined}
						content={
							<ul aria-hidden className={clsx('m-0 list-none p-0', twoColumns && 'columns-2 gap-x-4')}>
								{node.children.map(source => (
									<li key={source.key} className={clsx('break-inside-avoid truncate py-px', !ticked.has(source.key) && 'opacity-40')}>
										{source.label}
									</li>
								))}
							</ul>
						}
					/>
				</>
			)}
		</li>
	);
};

export const DropsSourcesView = ({ tree, ticked, onTick, quickPicks, onQuickPick, onBrowse, items, searchRef }: DropsSourcesViewProps) => {
	const chips = useMemo(() => dropsSourceChips(tree, ticked), [tree, ticked]);
	const quickPicksLabel = useId();
	// A removed chip takes its delete button with it, so focus goes to the search.
	const remove = (node: DropsSourceNode) => {
		onTick(node, false);
		searchRef.current?.focus();
	};

	return (
		<div className="grid content-start gap-4" data-testid="drops-sources">
			<div className="flex items-center gap-2">
				<h5 className="mb-0">{t('sources_title')}</h5>
				<span className="mr-auto text-sm text-gray-400" data-testid="drops-sources-items">
					{items > 0 && t('item_count', { count: items })}
				</span>
				<Button variant="primary" size="sm" onClick={() => onBrowse()}>
					{t('browse_all')}
				</Button>
				<Button variant="link" size="sm" data-testid="drops-sources-clear" onClick={() => onQuickPick('clear')}>
					{i18n.t('common.clear')}
				</Button>
			</div>
			{quickPicks.length > 0 && (
				<div role="group" aria-labelledby={quickPicksLabel} className="flex flex-wrap items-center gap-2">
					<span id={quickPicksLabel} className="text-xs text-gray-400 uppercase">
						{t('quick_picks_title')}
					</span>
					{quickPicks.map(pick => (
						<Button key={pick.id} variant="field" size="sm" onClick={() => onQuickPick(pick)}>
							{t(`quick_picks.${pick.id}`)}
						</Button>
					))}
				</div>
			)}
			<SourceSearch tree={tree} ticked={ticked} onTick={onTick} inputRef={searchRef} />
			{chips.length === 0 ? (
				<p className="mb-0 text-sm text-gray-400">{t('sources_empty')}</p>
			) : (
				<ul aria-label={t('picked_sources')} className="m-0 flex list-none flex-wrap gap-2 p-0">
					{chips.map(chip => (
						<SourceChip
							key={chip.node.key}
							chip={chip}
							ticked={ticked}
							listsSources={!tree.includes(chip.node) && chip.node.children.length > 0}
							onShow={() => onBrowse(chip.node)}
							onRemove={() => remove(chip.node)}
						/>
					))}
				</ul>
			)}
		</div>
	);
};
