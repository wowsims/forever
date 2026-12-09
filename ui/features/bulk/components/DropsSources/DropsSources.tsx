import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import { Chip } from '@ui-kit/Chip';
import { Icon } from '@ui-kit/Icon';
import { Pill } from '@ui-kit/Pill';
import { SearchComboBox } from '@ui-kit/SearchComboBox';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import clsx from 'clsx';
import { type RefObject, useId, useMemo, useState } from 'react';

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

const SourceHit = ({ hit, ticked }: { hit: DropsSearchHit; ticked: ReadonlySet<string> }) => {
	const state = dropsNodeState(hit.node, ticked);
	return (
		<>
			<Icon name={HIT_ICONS[state]} fixedWidth className={state === 'unchecked' ? 'shrink-0 text-gray-400' : 'shrink-0 text-primary'} />
			<span className="min-w-0 grow truncate">
				<HitLabel hit={hit} />
				{hit.detail && <span className="text-gray-400"> · {hit.detail}</span>}
				{state === 'mixed' && <span className="sr-only">, {t('partly_picked')}</span>}
			</span>
			<span className="shrink-0 text-xs text-gray-400">{t('item_count', { count: hit.node.itemIds.length })}</span>
		</>
	);
};

type SearchProps = Pick<DropsSourcesViewProps, 'tree' | 'ticked' | 'onTick'> & { inputRef: RefObject<HTMLInputElement | null> };

// A hit reads as picked only while its node is wholly ticked, so a press on a partly ticked zone ticks the rest of it.
const SourceSearch = ({ tree, ticked, onTick, inputRef }: SearchProps) => {
	const [query, setQuery] = useState('');
	const groups = useMemo(
		() => dropsSourceSearch(tree, query).map(group => ({ key: group.category.key, label: group.category.label, items: group.hits })),
		[tree, query],
	);

	return (
		<SearchComboBox
			query={query}
			onQueryChange={setQuery}
			groups={groups}
			itemKey={hit => hit.node.key}
			itemLabel={hit => hit.node.label}
			isItemSelected={hit => dropsNodeState(hit.node, ticked) === 'checked'}
			onItemPress={(hit, selected) => onTick(hit.node, selected)}
			renderItem={hit => <SourceHit hit={hit} ticked={ticked} />}
			label={t('search_sources')}
			placeholder={t('search_sources_placeholder')}
			emptyText={t('search_sources_empty')}
			icon="magnifying-glass"
			minQueryLength={DROPS_SEARCH_MIN_LENGTH}
			inputRef={inputRef}
		/>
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
					className: 'min-w-0',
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
		<div className="grid content-start gap-4">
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
			<SourceSearch tree={tree} ticked={ticked} onTick={onTick} inputRef={searchRef} />
			{quickPicks.length > 0 && (
				<div role="group" aria-labelledby={quickPicksLabel} className="grid gap-2">
					<span id={quickPicksLabel} className="text-sm text-gray-400">
						{t('quick_picks_title')}
					</span>
					<div className="flex flex-wrap gap-2">
						{quickPicks.map(pick => (
							<Button key={pick.id} variant="field" size="sm" className="text-xs" onClick={() => onQuickPick(pick)}>
								{t(`quick_picks.${pick.id}`)}
								<Icon name="plus" />
							</Button>
						))}
					</div>
				</div>
			)}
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
