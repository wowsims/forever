import type { Faction } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateBulkSlotName, translateSlotName } from '@i18n/localization';
import type { BulkDropsCombined, BulkRankedResult, BulkResults } from '@sim/bulk/types';
import { getBulkPlayerHands } from '@sim/bulk/utils';
import { useSimHost } from '@sim/context/SimHostContext';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { useUiStore } from '@sim/hooks/useUiStore';
import { RANKING_METRICS } from '@sim/settings/display_metrics';
import { BULK_DROPS_ITEM_ORDERS, type BulkDropsItemOrder, type BulkDropsOrder, type BulkDropsView } from '@sim/state/sim_store';
import { formatSignificance } from '@sim/utils/format';
import { BooleanPicker } from '@ui-kit/BooleanPicker';
import { Box } from '@ui-kit/Box';
import { Button } from '@ui-kit/Button';
import { Chip } from '@ui-kit/Chip';
import { ChoiceField } from '@ui-kit/ChoiceField';
import { InlineToast, toastManager } from '@ui-kit/Toast';
import { ToggleGroup } from '@ui-kit/ToggleGroup';
import clsx from 'clsx';
import { type ReactNode, useMemo, useState } from 'react';

import { trackEvent } from '../../../../tracking/utils';
import { DropsSetupProvider, useDropsSetup } from '../../context/DropsSetupContext';
import { useBulkMode } from '../../hooks/useBulkMode';
import { useBulkResults } from '../../hooks/useBulkResults';
import { useBulkState } from '../../hooks/useBulkState';
import { useCanRunDrops } from '../../hooks/useCanRunDrops';
import { useOtherMetrics } from '../../hooks/useOtherMetrics';
import { useRankingMetric } from '../../hooks/useRankingMetric';
import { dropsDowngrades, dropsItemsView, dropsOrderedGroups, dropsOrders, dropsRunGroups, type DropsStale, dropsStale } from '../../model/drops/results';
import { setDropsHideDowngrades, setDropsItemOrder, setDropsOrder, setDropsView } from '../../model/drops/settings';
import { formatBulkDelta } from '../../model/results/format';
import { equipAndToast } from '../../model/results/results';
import { bulkRowMetrics } from '../../model/results/row_metrics';
import { metricLabel } from '../../model/run/metric';
import { runBulkBatch } from '../../model/run/run';
import { BulkNobodyDiedNote } from '../BulkNobodyDiedNote';
import { BulkRankingList } from '../BulkRankingList';
import { BulkResultRowView } from '../BulkResults/BulkResultRow';
import { BulkResultSlots } from '../BulkResults/BulkResultSlots';
import { BulkResultsCsvButton } from '../BulkResultsCsvButton';
import { BulkRowMetrics } from '../BulkRowMetrics';
import { DropsItemLabel } from '../DropsItemLabel';
import { DropsSlotSection } from '../DropsSlotSection';
import { DropsSourceCardView } from '../DropsSourceCard';
import { DropsSummaryView } from '../DropsSummary';

const t = (key: string, options: { name?: string; from?: number; to?: number; count?: number } = {}) => i18n.t(`bulk_tab.drops.results.${key}`, options);

export interface DropsResultsViewProps {
	/** Set once an input of the run is no longer the run's. Its notice takes the place of the "Next upgrades only" one. */
	stale?: { title: string; text: string; action: ReactNode } | null;
	summary: ReactNode;
	view: BulkDropsView;
	onViewChange: (view: BulkDropsView) => void;
	/** The Sources view's order. */
	order: BulkDropsOrder;
	/** Offers the Combined gain order, on a run with combined results. */
	combinedOrder: boolean;
	onOrderChange: (order: BulkDropsOrder) => void;
	/** The Items view's order. */
	itemOrder: BulkDropsItemOrder;
	onItemOrderChange: (order: BulkDropsItemOrder) => void;
	hideDowngrades: boolean;
	onHideDowngradesChange: (hide: boolean) => void;
	/** How many items the Hide downgrades box hides, or would. */
	downgrades: number;
	/** The source the Items view is narrowed to. Null shows every item. */
	filter: { label: string; onClear: () => void } | null;
	cards: ReactNode;
	/** The Items view in its order. */
	items: ReactNode;
	/** At the end of the view switch's row, such as the CSV export. */
	actions?: ReactNode;
}

export const DropsResultsView = ({
	stale = null,
	summary,
	view,
	onViewChange,
	order,
	combinedOrder,
	onOrderChange,
	itemOrder,
	onItemOrderChange,
	hideDowngrades,
	onHideDowngradesChange,
	downgrades,
	filter,
	cards,
	items,
	actions,
}: DropsResultsViewProps) => (
	<div className="grid content-start gap-4" data-testid="drops-results" data-stale={stale ? '' : undefined}>
		{/* A warning held in flow at the top of the results, with no close button: it stays as long as they do. */}
		{stale ? (
			<InlineToast
				key={`${stale.title} ${stale.text}`}
				variant="warning"
				canClose={false}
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
			<InlineToast variant="warning" canClose={false} testId="drops-next-upgrade-note" title={t('next_upgrade_title')} body={t('next_upgrade_note')} />
		)}
		<div className={clsx(stale && 'opacity-60')}>{summary}</div>
		<div className="flex flex-wrap items-center gap-2">
			<ToggleGroup
				size="sm"
				tone="neutral"
				aria-label={t('view_label')}
				value={view}
				options={[
					{ value: 'sources', label: t('view.sources') },
					{ value: 'items', label: t('view.items') },
				]}
				onChange={onViewChange}
			/>
			{view === 'sources' && (
				<ChoiceField
					id="drops-order"
					label={t('order_label')}
					layout="inline"
					size="sm"
					testId="drops-order"
					options={dropsOrders(combinedOrder).map(value => ({ value, label: t(`order.${value}`) }))}
					value={order}
					onChange={onOrderChange}
				/>
			)}
			{view === 'items' && (
				<>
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
					<BooleanPicker
						id="drops-hide-downgrades"
						label={t('hide_downgrades', { count: downgrades })}
						labelTooltip={t('hide_downgrades_tooltip')}
						layout="inline"
						size="xs"
						value={hideDowngrades}
						onChange={onHideDowngradesChange}
					/>
				</>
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
		{view === 'sources' ? <div className="grid grid-cols-1 gap-2 md:grid-cols-2 xl:grid-cols-3">{cards}</div> : <div>{items}</div>}
	</div>
);

const trackResults = (label: 'view' | 'order' | 'item_order' | 'hide_downgrades', value: string) =>
	trackEvent({ action: 'click', category: 'drops_results', label, value });

// The rerun is the run button's own start, under its gate: off until the equip's recount is in, and off outside Drops.
const DropsRerunButton = ({ from, onRun }: { from: 'after_equip' | 'outdated'; onRun: () => void }) => {
	const { drops } = useBulkMode();
	const canRun = useCanRunDrops();
	return (
		<Button
			size="sm"
			className="mt-2"
			data-testid="drops-run-again"
			disabled={!(drops && canRun)}
			onClick={() => {
				trackEvent({ action: 'click', category: 'drops', label: 'rerun', value: from });
				onRun();
			}}>
			{t('run_again')}
		</Button>
	);
};

const staleText = (stale: DropsStale): string => {
	if (stale.kind === 'gear') return t('stale.gear');
	if (stale.kind === 'selection' && stale.from !== stale.to) return t('stale.setup_count', { from: stale.from, to: stale.to });
	return t('stale.setup');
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
	const hideDowngrades = useBulkState(slice => slice.dropsHideDowngrades);
	const [source, setSource] = useState<string | null>(null);
	// A new run's results open unfiltered.
	const [shownResults, setShownResults] = useState(results);
	if (shownResults !== results) {
		setShownResults(results);
		setSource(null);
	}
	const { originalGearResults: current, currentGear, iterations, metric: runMetric } = results;
	const gear = usePlayerStore('gear');
	const runSelected = useBulkState(slice => slice.dropsRunSelected);
	const runKey = useBulkState(slice => slice.dropsRunKey);
	const key = useBulkState(slice => slice.dropsCurrentKey);
	const { selected } = useDropsSetup();
	const metric = RANKING_METRICS[useRankingMetric().shown];
	const stale = useMemo(
		() => dropsStale(results, gear, { selected: runSelected, key: runKey }, { selected, metric, key }),
		[results, gear, runSelected, runKey, selected, metric, key],
	);

	const db = player.sim.db;
	const run = useMemo(
		() => dropsRunGroups(db, results, runSources, runFaction, runMetric, combined),
		[db, results, runSources, runFaction, runMetric, combined],
	);
	const hands = useMemo(() => getBulkPlayerHands(player), [player]);
	const otherMetrics = useOtherMetrics(runMetric);
	const powerTools = useUiStore('showPowerTools');
	const downgrades = useMemo(() => dropsDowngrades(results, run, source, otherMetrics), [results, run, source, otherMetrics]);
	const items = useMemo(
		() => dropsItemsView(results, run, { source, bySlot: itemOrder === 'slot', hands, hidden: hideDowngrades ? downgrades : undefined }),
		[results, run, source, itemOrder, hands, hideDowngrades, downgrades],
	);
	// A stored Combined gain order reads as Recommended on a run with none, and stays stored.
	const order = dropsOrders(combined !== null).includes(storedOrder) ? storedOrder : 'recommended';
	const cards = useMemo(() => dropsOrderedGroups(run.cards, order, iterations, combined, runMetric), [run, order, iterations, combined, runMetric]);
	const unit = metricLabel(runMetric);
	const filterCard = source === null ? undefined : run.cards.find(card => card.key === source);

	const filterByCard = (key: string) => {
		setSource(key);
		setDropsView(player, 'items');
	};
	// The equip stays on the Upgrades side. Its announcement offers the same run again, with the gear it starts on as baseline.
	// The toast renders outside the tab, so its button reads the selection through a provider of its own.
	const equip = (row: BulkRankedResult) => {
		const toastId = equipAndToast(host, row, text => ({
			delay: RERUN_TOAST_DELAY,
			body: (
				<>
					<p className="mb-0">{text}</p>
					<DropsSetupProvider>
						<DropsRerunButton
							from="after_equip"
							onRun={() => {
								toastManager.close(toastId);
								void runBulkBatch(host);
							}}
						/>
					</DropsSetupProvider>
				</>
			),
		}));
	};

	// Every Drops output ranks on the run's metric, so a row shows that value whatever the display settings hide.
	const renderRow = (row: BulkRankedResult) => {
		const { newItem, slot, sources } = run.rowDetails.get(row)!;
		const isCurrent = row === current;
		const { avg, plusMinus, spread, diff, significance } = bulkRowMetrics(row, results, { drops: true });
		return (
			<BulkResultRowView
				showDamage
				avg={avg}
				unit={unit}
				plusMinus={plusMinus}
				spread={powerTools ? spread : 0}
				scored={!!results.scoreWeights}
				isBase={isCurrent}
				delta={formatBulkDelta(current.dpsMetrics.avg, diff, runMetric, stale !== null || !significance.isDiff)}
				significance={isCurrent ? '' : formatSignificance(significance)}
				otherMetrics={<BulkRowMetrics row={row} results={results} metrics={otherMetrics} drops isBase={isCurrent} noColor={stale !== null} />}
				equipped={!isCurrent && row.gear.equals(gear)}
				onEquip={() => equip(row)}>
				{!isCurrent && (
					<>
						<BulkResultSlots gear={row.gear} currentGear={currentGear} slotNames={false} />
						{newItem && slot !== undefined && (
							<div className="flex min-w-0 flex-1 items-center pl-1">
								<DropsItemLabel item={newItem} slot={translateSlotName(slot)} sources={sources} />
							</div>
						)}
					</>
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
					action: (
						<DropsRerunButton
							from="outdated"
							onRun={() => {
								void runBulkBatch(host);
							}}
						/>
					),
				}
			}
			summary={
				<>
					<BulkNobodyDiedNote results={results} />
					<DropsSummaryView {...run.summary} metric={runMetric} showSpread={powerTools} />
				</>
			}
			view={view}
			onViewChange={next => {
				trackResults('view', next);
				setDropsView(player, next);
			}}
			order={order}
			combinedOrder={combined !== null}
			onOrderChange={next => {
				trackResults('order', next);
				setDropsOrder(player, next);
			}}
			itemOrder={itemOrder}
			onItemOrderChange={next => {
				trackResults('item_order', next);
				setDropsItemOrder(player, next);
			}}
			hideDowngrades={hideDowngrades}
			onHideDowngradesChange={next => {
				trackResults('hide_downgrades', String(next));
				setDropsHideDowngrades(player, next);
			}}
			downgrades={downgrades.size}
			filter={filterCard ? { label: filterCard.text, onClear: () => setSource(null) } : null}
			// The rank follows the Recommended order alone.
			cards={cards.map((card, index) => (
				<DropsSourceCardView
					key={card.key}
					rank={order === 'recommended' && card.upgrades > 0 ? index + 1 : null}
					label={card.label}
					strip={card.strip.map(({ best, ...entry }) => ({ ...entry, onEquip: best ? () => equip(best) : undefined }))}
					best={card.best}
					upgrades={card.upgrades}
					total={card.total}
					combined={card.combined}
					metric={runMetric}
					filtering={source === card.key}
					onFilter={() => filterByCard(card.key)}
				/>
			))}
			items={
				items.bySlot ? (
					<>
						{/* The current gear's row on top, as the reference, then a box per slot group, two per row from `xl`. */}
						<Box className="mb-6">{renderRow(current)}</Box>
						<div className="grid grid-cols-1 gap-6 xl:grid-cols-2">
							{items.sections.map(({ slot, ...section }) => (
								<DropsSlotSection key={slot} label={translateBulkSlotName(slot)} {...section} renderRow={renderRow} />
							))}
						</div>
					</>
				) : (
					<BulkRankingList key={source ?? ''} chains={items.chains} renderRow={renderRow} boxed />
				)
			}
			actions={<BulkResultsCsvButton />}
		/>
	);
};

// The Results pane of a Drops run. With no results it shows nothing, as `BulkResults` does.
export const DropsResults = () => {
	const results = useBulkResults();
	const runSources = useBulkState(slice => slice.dropsRunSources);
	const runFaction = useBulkState(slice => slice.dropsRunFaction);
	const combined = useBulkState(slice => slice.dropsCombined);

	if (!results?.[0]) return null;
	return <DropsResultsPane results={results[0].results} runSources={runSources} runFaction={runFaction} combined={combined} />;
};
