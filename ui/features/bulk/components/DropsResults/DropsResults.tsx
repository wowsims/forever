import type { Faction } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateBulkSlotName, translateSlotName } from '@i18n/localization';
import type { BulkDropsCombined, BulkRankedResult, BulkResults } from '@sim/bulk/types';
import { getBulkPlayerCanDualWield } from '@sim/bulk/utils';
import { useSimHost } from '@sim/context/SimHostContext';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { BULK_DROPS_ITEM_ORDERS, BULK_DROPS_ORDERS, type BulkDropsItemOrder, type BulkDropsOrder, type BulkDropsView } from '@sim/state/sim_store';
import { formatDeltaText, formatSignificance } from '@sim/utils/format';
import { percentOf } from '@sim/utils/math';
import { Box } from '@ui-kit/Box';
import { Button } from '@ui-kit/Button';
import { Chip } from '@ui-kit/Chip';
import { ChoiceField } from '@ui-kit/ChoiceField';
import { createToastManager, ToastArea, toastManager } from '@ui-kit/Toast';
import { ToggleGroup } from '@ui-kit/ToggleGroup';
import clsx from 'clsx';
import { type ReactNode, useEffect, useMemo, useState } from 'react';

import { useBulkMode } from '../../hooks/useBulkMode';
import { useBulkState } from '../../hooks/useBulkState';
import { useCanRunDrops } from '../../hooks/useCanRunDrops';
import { useDropsSetup } from '../../hooks/useDropsSetup';
import { dropsPickedItemIds } from '../../model/drops/items';
import {
	dropsCombinedView,
	dropsGap,
	dropsItemChains,
	dropsItemName,
	dropsOrderedGroups,
	dropsRowDetails,
	dropsRowDps,
	dropsRunGroups,
	dropsSlotSections,
	dropsSourceText,
	type DropsStale,
	dropsStale,
	dropsSummary,
	topUpgrade,
} from '../../model/drops/results';
import { setDropsItemOrder, setDropsOrder, setDropsView } from '../../model/drops/settings';
import { equipAndToast } from '../../model/results/results';
import { baselineSignificance, rowConf95 } from '../../model/results/tie_chains';
import { runBulkBatch } from '../../model/run/run';
import { BulkRankingList } from '../BulkRankingList';
import { BulkResultRowView } from '../BulkResults/BulkResultRow';
import { BulkResultSlots } from '../BulkResults/BulkResultSlots';
import { BulkResultsCsvButton } from '../BulkResultsCsvButton';
import { DropsBossCardView } from '../DropsBossCard';
import { DropsItemLabel } from '../DropsItemLabel';
import { DropsSlotSection } from '../DropsSlotSection';
import { DropsSummaryView } from '../DropsSummary';

const t = (key: string, options: { name?: string; from?: number; to?: number } = {}) => i18n.t(`bulk_tab.drops.results.${key}`, options);

export interface DropsResultsViewProps {
	/** Set once the gear or the picks are no longer the run's. Its notice takes the place of the "Next upgrades only" one. */
	stale?: { title: string; text: string; action: ReactNode } | null;
	summary: ReactNode;
	view: BulkDropsView;
	onViewChange: (view: BulkDropsView) => void;
	/** The Bosses view's order and the orders it offers. */
	order: BulkDropsOrder;
	orders: readonly BulkDropsOrder[];
	onOrderChange: (order: BulkDropsOrder) => void;
	/** The Items view's order. */
	itemOrder: BulkDropsItemOrder;
	onItemOrderChange: (order: BulkDropsItemOrder) => void;
	/** The source the Items view is narrowed to. Null shows every item. */
	filter: { label: string; onClear: () => void } | null;
	cards: ReactNode;
	/** The Items view's rows. By slot they are the current gear's row alone, above the sections. */
	rows: ReactNode;
	/** The Items view's slot sections, shown by slot only, two per row from `xl`. */
	sections: ReactNode;
	/** At the end of the view switch's row, such as the CSV export. */
	actions?: ReactNode;
}

interface DropsNoteProps {
	title: string;
	body: ReactNode;
	testId: string;
}

// A warning toast held in flow at the top of the results, with no close button: it stays as long as they do. It shows the
// title and body it mounted with, so a caller keys it by its text.
const DropsNote = ({ title, body, testId }: DropsNoteProps) => {
	const manager = useMemo(createToastManager, []);
	const [content] = useState({ title, body });
	// Added once the area is mounted and subscribed, as a toast added earlier is dropped.
	useEffect(() => {
		manager.add({ variant: 'warning', ...content, autohide: false, canClose: false });
		return () => manager.close();
	}, [manager, content]);
	return <ToastArea manager={manager} inline testId={testId} />;
};

export const DropsResultsView = ({
	stale = null,
	summary,
	view,
	onViewChange,
	order,
	orders,
	onOrderChange,
	itemOrder,
	onItemOrderChange,
	filter,
	cards,
	rows,
	sections,
	actions,
}: DropsResultsViewProps) => (
	<div className="grid content-start gap-4" data-testid="drops-results" data-stale={stale ? '' : undefined}>
		{stale ? (
			<DropsNote
				key={`${stale.title} ${stale.text}`}
				testId="drops-stale-note"
				title={stale.title}
				body={
					<>
						<p className="mb-0">{stale.text}</p>
						{stale.action}
					</>
				}
			/>
		) : (
			<DropsNote testId="drops-next-upgrade-note" title={t('next_upgrade_title')} body={t('next_upgrade_note')} />
		)}
		<div className={clsx(stale && 'opacity-60')}>{summary}</div>
		<div className="flex flex-wrap items-center gap-2">
			<ToggleGroup
				size="sm"
				tone="neutral"
				aria-label={t('view_label')}
				value={view}
				options={[
					{ value: 'bosses', label: t('view.bosses') },
					{ value: 'items', label: t('view.items') },
				]}
				onChange={onViewChange}
			/>
			{view === 'bosses' && (
				<ChoiceField
					id="drops-order"
					label={t('order_label')}
					layout="inline"
					size="sm"
					testId="drops-order"
					options={orders.map(value => ({ value, label: t(`order.${value}`) }))}
					value={order}
					onChange={onOrderChange}
				/>
			)}
			{view === 'items' && (
				<ChoiceField
					id="drops-item-order"
					label={t('order_label')}
					layout="inline"
					size="sm"
					testId="drops-item-order"
					options={BULK_DROPS_ITEM_ORDERS.map(value => ({ value, label: t(`item_order.${value}`) }))}
					value={itemOrder}
					onChange={onItemOrderChange}
				/>
			)}
			{view === 'items' && filter && (
				<Chip
					testId="drops-source-filter"
					nameAs="span"
					label={
						<>
							{t('filtered_by')} <span className="font-bold">{filter.label}</span>
						</>
					}
					deleteLabel={t('clear_filter')}
					confirmDelete={false}
					onDelete={filter.onClear}
				/>
			)}
			{actions && <div className="ms-auto">{actions}</div>}
		</div>
		{view === 'bosses' ? (
			<>
				<p className="mb-0 text-xs text-gray-400" data-testid="drops-legend">
					{t('legend')}
				</p>
				<div className="grid grid-cols-1 gap-2 md:grid-cols-2 xl:grid-cols-3">{cards}</div>
			</>
		) : (
			<div>
				{rows}
				{itemOrder === 'slot' && <div className="grid grid-cols-1 gap-6 xl:grid-cols-2">{sections}</div>}
			</div>
		)}
	</div>
);

// The rerun is the run button's own start, under its gate: off until the equip's recount is in, and off outside Drops.
const DropsRerunButton = ({ onRun }: { onRun: () => void }) => {
	const { drops } = useBulkMode();
	const canRun = useCanRunDrops(dropsPickedItemIds(useDropsSetup().list).length);
	return (
		<Button size="sm" className="mt-2" data-testid="drops-run-again" disabled={!(drops && canRun)} onClick={onRun}>
			{t('run_again')}
		</Button>
	);
};

const staleText = (stale: DropsStale): string => {
	if (stale.kind === 'gear') return t('stale.gear');
	return stale.from === stale.to ? t('stale.picks') : t('stale.picks_count', { from: stale.from, to: stale.to });
};

// Long enough to reach the button.
const RERUN_TOAST_DELAY = 10000;

interface DropsResultsPaneProps {
	results: BulkResults;
	runSources: readonly string[];
	runFaction: Faction;
	combined: ReadonlyMap<string, BulkDropsCombined> | null;
}

const DropsResultsPane = ({ results, runSources, runFaction, combined }: DropsResultsPaneProps) => {
	const host = useSimHost();
	const { player } = host;
	const view = useBulkState(slice => slice.dropsView);
	const storedOrder = useBulkState(slice => slice.dropsOrder);
	const itemOrder = useBulkState(slice => slice.dropsItemOrder);
	const [source, setSource] = useState<string | null>(null);
	// A new run's results open unfiltered.
	const [shownResults, setShownResults] = useState(results);
	if (shownResults !== results) {
		setShownResults(results);
		setSource(null);
	}
	const { originalGearResults: current, currentGear, iterations } = results;
	const gear = usePlayerStore('gear');
	const runPicks = useBulkState(slice => slice.dropsRunPicks);
	const { list } = useDropsSetup();
	const stale = useMemo(() => dropsStale(results, gear, runPicks, dropsPickedItemIds(list)), [results, gear, runPicks, list]);

	const db = player.sim.db;
	const { itemById, names, runKeys, items, groups } = useMemo(
		() => dropsRunGroups(db, results, runSources, runFaction),
		[db, results, runSources, runFaction],
	);
	const summary = useMemo(() => dropsSummary(results, items, groups), [results, items, groups]);
	// A stored Combined gain order reads as Recommended on a run with none, and stays stored.
	const orders = BULK_DROPS_ORDERS.filter(value => value !== 'combined' || combined !== null);
	const order = orders.includes(storedOrder) ? storedOrder : 'recommended';
	// A copy: the summary takes its first card from `groups` in the Recommended order, whatever this one is.
	const ordered = useMemo(() => dropsOrderedGroups(groups, order, iterations, combined), [groups, order, iterations, combined]);
	const chains = useMemo(() => dropsItemChains(results, items, { source, groups }), [results, items, source, groups]);
	const rowDetails = useMemo(() => dropsRowDetails(results, runKeys, names, itemById), [results, runKeys, names, itemById]);
	const canDualWield = getBulkPlayerCanDualWield(player);
	const slotSections = useMemo(
		() => (itemOrder === 'slot' ? dropsSlotSections(results, items, { source, groups, rowDetails, canDualWield }) : []),
		[itemOrder, results, items, source, groups, rowDetails, canDualWield],
	);

	const pct = (gain: number) => percentOf(gain, current.dpsMetrics.avg);
	const nameOf = (id: number) => dropsItemName(id, itemById);
	const selectCard = (key: string) => {
		setSource(key);
		setDropsView(player, 'items');
	};
	// The equip stays on the Upgrades side. Its announcement offers the same run again, with the gear it starts on as baseline.
	const equip = (row: BulkRankedResult) => {
		const toastId = equipAndToast(host, row, text => ({
			delay: RERUN_TOAST_DELAY,
			body: (
				<>
					<p className="mb-0">{text}</p>
					<DropsRerunButton
						onRun={() => {
							toastManager.close(toastId);
							void runBulkBatch(host);
						}}
					/>
				</>
			),
		}));
	};

	// The rank follows the Recommended order alone.
	const cards = ordered.map((group, index) => {
		const top = topUpgrade(group.items);
		const together = combined?.get(group.key);
		return (
			<DropsBossCardView
				key={group.key}
				rank={order === 'recommended' && group.upgrades > 0 ? index + 1 : null}
				label={group.label}
				strip={[
					...group.items.map(entry => ({
						itemId: entry.itemId,
						item: itemById(entry.itemId),
						name: nameOf(entry.itemId),
						gainPct: pct(entry.gain),
						upgrade: entry.upgrade,
						onEquip: () => equip(entry.best),
					})),
					...group.wornIds.map(id => ({ itemId: id, item: itemById(id), name: nameOf(id), gainPct: null, upgrade: false })),
				]}
				best={top ? { dps: current.dpsMetrics.avg + top.gain, pct: pct(top.gain) } : null}
				combined={together && dropsCombinedView(together, current.dpsMetrics.avg, itemById)}
				selected={source === group.key}
				onSelect={() => selectCard(group.key)}
			/>
		);
	});

	// Every Drops output is a DPS ranking, so a row shows its DPS whatever the display settings hide.
	const renderRow = (row: BulkRankedResult) => {
		const { newItem, slot, sources } = rowDetails.get(row)!;
		const isCurrent = row === current;
		const gap = dropsGap(row, current);
		const significance = baselineSignificance(row, current, iterations);
		const { avg, plusMinus } = dropsRowDps(row, current, iterations);
		return (
			<BulkResultRowView
				showDamage
				avg={avg}
				plusMinus={plusMinus}
				isBase={isCurrent}
				delta={formatDeltaText(current.dpsMetrics.avg, current.dpsMetrics.avg + gap, 2, undefined, stale !== null || !significance.isDiff, true)}
				significance={isCurrent ? '' : formatSignificance(significance)}
				equipped={!isCurrent && row.gear.equals(gear)}
				onEquip={() => equip(row)}>
				{!isCurrent && (
					<BulkResultSlots
						gear={row.gear}
						currentGear={currentGear}
						slotNames={false}
						label={newItem && slot !== undefined ? <DropsItemLabel item={newItem} slot={translateSlotName(slot)} sources={sources} /> : undefined}
					/>
				)}
			</BulkResultRowView>
		);
	};

	return (
		<DropsResultsView
			stale={
				stale && {
					title: t('stale.title'),
					text: staleText(stale),
					action: <DropsRerunButton onRun={() => void runBulkBatch(host)} />,
				}
			}
			summary={
				<DropsSummaryView
					current={{ avg: current.dpsMetrics.avg, plusMinus: rowConf95(current, iterations) }}
					bestDrop={
						summary.best
							? {
									name: nameOf(summary.best.itemId),
									dps: current.dpsMetrics.avg + summary.best.gain,
									pct: pct(summary.best.gain),
								}
							: null
					}
					farmFirst={
						summary.farmFirst && {
							...summary.farmFirst.label,
							upgrades: summary.farmFirst.upgrades,
							total: summary.farmFirst.items.length + summary.farmFirst.wornIds.length,
						}
					}
				/>
			}
			view={view}
			onViewChange={next => setDropsView(player, next)}
			order={order}
			orders={orders}
			onOrderChange={next => setDropsOrder(player, next)}
			itemOrder={itemOrder}
			onItemOrderChange={next => setDropsItemOrder(player, next)}
			filter={source === null ? null : { label: dropsSourceText(source, names), onClear: () => setSource(null) }}
			cards={cards}
			actions={<BulkResultsCsvButton />}
			rows={
				itemOrder === 'gain' ? (
					<BulkRankingList key={source ?? ''} chains={chains} renderRow={renderRow} boxed />
				) : (
					<Box className="mb-6">{renderRow(current)}</Box>
				)
			}
			sections={slotSections.map(({ slot, ...section }) => (
				<DropsSlotSection key={slot} label={translateBulkSlotName(slot)} {...section} renderRow={renderRow} />
			))}
		/>
	);
};

// The Results pane of a Drops run. Before one it invites a run, and once one started and has no results yet it shows nothing,
// as `BulkResults` does.
export const DropsResults = () => {
	const results = useBulkState(slice => slice.dropsResults);
	const started = useBulkState(slice => slice.dropsStarted);
	const runSources = useBulkState(slice => slice.dropsRunSources);
	const runFaction = useBulkState(slice => slice.dropsRunFaction);
	const combined = useBulkState(slice => slice.dropsCombined);

	if (!results?.[0]) return started ? null : <div className="flex items-center justify-center p-6">{t('run_simulation')}</div>;
	return <DropsResultsPane results={results[0].results} runSources={runSources} runFaction={runFaction} combined={combined} />;
};
