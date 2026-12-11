import { GearChangeIcon } from '@features/gear/components/GearChangeIcon';
import { ItemDetailCell } from '@features/gear/components/ItemCell';
import { ResultReferenceDiff } from '@features/results/components/ResultMetricList';
import { ResultMetricValue } from '@features/results/components/ResultMetricValue';
import { PrecisionMetric } from '@generated/proto/api';
import i18n from '@i18n/config';
import { translateSlotName } from '@i18n/localization';
import { bulkMetricLowerIsBetter } from '@sim/bulk/metric';
import type { BulkRankedResult, BulkResults } from '@sim/bulk/types';
import { useSimHost } from '@sim/context/SimHostContext';
import { useDisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import type { TalentsConfig } from '@sim/talents/config';
import { classTalentsConfig } from '@sim/talents/factory';
import { type DeltaText, formatDeltaText, formatSignificance, formatToNumber } from '@sim/utils/format';
import { stDevToConf95, zTest } from '@sim/utils/math';
import { Button } from '@ui-kit/Button';
import { Pill } from '@ui-kit/Pill';
import { toastManager } from '@ui-kit/Toast';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import clsx from 'clsx';
import { type ReactNode, useId } from 'react';

import { gearSetupLabel } from '../../model/builds/gear_setups';
import { rotationLabel } from '../../model/builds/rotations';
import { settingsLabel } from '../../model/builds/settings_entries';
import { talentsLabel } from '../../model/builds/talents';
import { itemSlotUnchanged } from '../../model/gear/swappable_slots';
import { changedEnchantLabels } from '../../model/results/compare';
import { formatBulkDps } from '../../model/results/format';
import { type BulkEquipped, bulkResultKey, equipBulkResult } from '../../model/results/results';
import { rowIterations } from '../../model/results/tie_chains';
import { bulkMetricLabel } from '../../model/run/metric';
import { BulkEnchantsDiffer } from '../BulkEnchantsDiffer';
import { BulkSetupLabel, type BulkSetupLabels, BulkSetupLines, bulkSetupText } from '../BulkSetupLabel';
import { BulkTalentsGrid, bulkTalentsText } from '../BulkTalentsGrid';

export interface BulkResultRowViewProps {
	/** False leaves the value, its margin and its delta out. */
	showValue: boolean;
	/** The name of the metric the batch ranked by, after the value: "DPS". */
	unit: string;
	avg: number;
	/** The 95% confidence interval of this row's own mean. Zero leaves it out. */
	plusMinus: number;
	/** The current gear's row: named so, with no delta and no Equip. */
	isBase: boolean;
	/** The reference row: no delta. */
	isReference?: boolean;
	delta: DeltaText;
	significance: string;
	/** The row's gear setup as its pill label, "Current gear" on a Builds batch's current gear row, or none in Gear mode. */
	gearSetup?: string | null;
	/** The gear setup's enchants that differ from its gear set's own, each as "Slot: Enchant". An empty list shows no count. */
	enchants?: readonly string[];
	/** The row's talent setup, with its talents in the label's tooltip, or none in Gear mode. */
	talents?: { label: string; talentsString: string; config: TalentsConfig<any> } | null;
	/** The row's rotation, or none in Gear mode. */
	rotation?: { label: string } | null;
	/** The row's settings, or none in Gear mode. */
	settings?: { label: string } | null;
	/** A named bundle's row: its name shows in place of the four parts, which its tooltip lists. */
	bundle?: string | null;
	/** The current gear with other talents, rotation or settings: says so in place of the gear cells. */
	gearUnchanged?: boolean;
	/** A tie group follows this row: its own border separates them, so the row draws no separator or padding. */
	beforeGroup?: boolean;
	onEquip: () => void;
	children: ReactNode;
}

const NO_ENCHANTS: readonly string[] = [];

// The sr-only copies of the talents and of a bundle's parts describe their pills for screen readers, which the tooltips do
// not reach.
export const BulkResultRowView = ({
	showValue,
	unit,
	avg,
	plusMinus,
	isBase,
	isReference = false,
	delta,
	significance,
	gearSetup = null,
	enchants = NO_ENCHANTS,
	talents = null,
	rotation = null,
	settings = null,
	bundle = null,
	gearUnchanged = false,
	beforeGroup = false,
	onEquip,
	children,
}: BulkResultRowViewProps) => {
	const marginTooltipId = useId();
	const deltaTooltipId = useId();
	const talentsTooltipId = useId();
	const bundleTooltipId = useId();
	const parts: BulkSetupLabels = { gear: gearSetup, talents: talents?.label ?? null, rotation: rotation?.label ?? null, settings: settings?.label ?? null };

	return (
		<div
			className={clsx(
				'flex items-center gap-4 not-last:not-only:mb-6 max-md:flex-wrap',
				!beforeGroup && 'not-last:not-only:border-b not-last:not-only:border-b-border not-last:not-only:pb-6',
			)}
			data-testid="bulk-sim-result-root">
			{/* Wide enough for "9,999.99 DPS(±1)" and its pill on one line each, so every row's gear starts at the same x. */}
			<div className="w-52 shrink-0" data-testid="results-sim">
				{showValue && (
					<div className="flex flex-col items-start gap-2 text-left font-bold" data-testid="results-sim-dps">
						{isBase && <span className="text-sm font-normal">{i18n.t('bulk_tab.results.current_gear')}</span>}
						<div>
							<ResultMetricValue
								average={formatBulkDps(avg)}
								unit={unit}
								margin={plusMinus > 0 ? formatToNumber(plusMinus, { maximumFractionDigits: 0 }) : undefined}
								marginTooltipId={marginTooltipId}
							/>
						</div>
						{!isBase && !isReference && <ResultReferenceDiff diff={{ ...delta, significance }} tooltipId={deltaTooltipId} hideLabel />}
						<Tooltip id={marginTooltipId} content={i18n.t('bulk_tab.results.margin_of_error', { metric: unit })} />
						<Tooltip id={deltaTooltipId} />
					</div>
				)}
			</div>
			<div className="flex min-w-0 flex-1 flex-wrap gap-1 max-md:order-last max-md:basis-full" data-testid="bulk-gear-combo">
				{(gearSetup !== null || talents || rotation || settings || bundle) && (
					<div className="flex basis-full flex-wrap items-center gap-2 text-sm wrap-break-word" data-testid="bulk-result-talents">
						{bundle && (
							<>
								<Pill
									rounded="xs"
									tabIndex={0}
									className="cursor-default focus-visible:focus-ring"
									aria-describedby={`${bundleTooltipId}-text`}
									testId="bulk-result-bundle"
									{...tooltipAnchorProps(bundleTooltipId)}>
									{bundle}
								</Pill>
								<span id={`${bundleTooltipId}-text`} className="sr-only">
									{bulkSetupText(parts)}
								</span>
								<Tooltip id={bundleTooltipId} align="start" content={<BulkSetupLines labels={parts} />} />
							</>
						)}
						{!bundle && gearSetup !== null && (
							<Pill rounded="xs" testId="bulk-result-gear-set">
								<BulkSetupLabel kind="gear" label={gearSetup} />
							</Pill>
						)}
						{enchants.length > 0 && <BulkEnchantsDiffer enchants={enchants} />}
						{!bundle && talents && (
							<>
								<Pill
									rounded="xs"
									tabIndex={0}
									className="cursor-default focus-visible:focus-ring"
									aria-describedby={`${talentsTooltipId}-text`}
									testId="bulk-result-talents-anchor"
									{...tooltipAnchorProps(talentsTooltipId)}>
									<BulkSetupLabel kind="talents" label={talents.label} />
								</Pill>
								<span id={`${talentsTooltipId}-text`} className="sr-only">
									{bulkTalentsText(talents)}
								</span>
								<Tooltip
									id={talentsTooltipId}
									align="start"
									content={<BulkTalentsGrid config={talents.config} talentsString={talents.talentsString} />}
								/>
							</>
						)}
						{!bundle && rotation && (
							<Pill rounded="xs" testId="bulk-result-rotation">
								<BulkSetupLabel kind="rotation" label={rotation.label} />
							</Pill>
						)}
						{!bundle && settings && (
							<Pill rounded="xs" testId="bulk-result-settings">
								<BulkSetupLabel kind="settings" label={settings.label} />
							</Pill>
						)}
					</div>
				)}
				{gearUnchanged ? (
					<span className="text-sm text-muted" data-testid="bulk-result-gear-unchanged">
						{i18n.t('bulk_tab.results.gear_unchanged')}
					</span>
				) : (
					children
				)}
			</div>
			<div className="ml-auto flex shrink-0 justify-end">
				<Button className={clsx(isBase && 'hidden')} data-testid="bulk-equip-btn" data-hidden={isBase ? '' : undefined} onClick={onEquip}>
					{i18n.t('bulk_tab.results.equip_button')}
				</Button>
			</div>
		</div>
	);
};

const equippedToast = (equipped: BulkEquipped): string => {
	switch (equipped) {
		case 'build':
			return i18n.t('bulk_tab.results.build_equipped');
		case 'gear':
			return i18n.t('bulk_tab.results.gear_equipped');
	}
};

export interface BulkResultRowProps {
	result: BulkRankedResult;
	results: BulkResults;
	beforeGroup?: boolean;
	onActivateTab: (id: string) => void;
}

export const BulkResultRow = ({ result, results, beforeGroup, onActivateTab }: BulkResultRowProps) => {
	const host = useSimHost();
	const { damage: showDamage } = useDisplayMetrics(host.sim);
	const { originalGearResults: baseResult, currentGear, iterations, metric } = results;

	// Deliberately the UNPAIRED error: it describes this row's own mean. Tie grouping uses the much tighter paired error
	// of the difference between rows.
	const plusMinusDps = stDevToConf95(result.dpsMetrics.stdev, rowIterations(result, iterations));
	const isReference = bulkResultKey(result) === bulkResultKey(baseResult);
	const isBaseResult = isReference && results.referenceIsCurrent;
	const gearUnchanged = !isBaseResult && result.gear.equals(currentGear);

	const test = zTest(
		rowIterations(result, iterations),
		result.dpsMetrics.avg,
		result.dpsMetrics.stdev,
		rowIterations(baseResult, iterations),
		baseResult.dpsMetrics.avg,
		baseResult.dpsMetrics.stdev,
	);
	const delta = formatDeltaText(baseResult.dpsMetrics.avg, result.dpsMetrics.avg, 2, bulkMetricLowerIsBetter(metric), !test.isDiff, true);

	const resultAsSpec = result.gear.asSpec();
	const originalEquipmentSpec = currentGear.asSpec();
	// Gear-mode rows carry no settings. A Builds row names all four parts of its build, shared with every other row or
	// not.
	const builds = result.settings !== null;

	return (
		<BulkResultRowView
			// The damage toggle hides a batch's DPS, as it hides the sidebar's. Another metric is the user's pick and shows.
			showValue={showDamage || metric !== PrecisionMetric.PrecisionMetricDps}
			unit={bulkMetricLabel(metric)}
			avg={result.dpsMetrics.avg}
			plusMinus={plusMinusDps}
			isBase={isBaseResult}
			isReference={isReference}
			delta={delta}
			significance={formatSignificance(test)}
			gearSetup={result.gearSetup ? gearSetupLabel(result.gearSetup) : builds ? i18n.t('bulk_tab.results.current_gear') : null}
			enchants={changedEnchantLabels(result)}
			talents={
				builds
					? {
							label: talentsLabel(result.talents),
							talentsString: result.talents.talentsString,
							config: classTalentsConfig[host.player.getClass()],
						}
					: null
			}
			rotation={builds ? { label: rotationLabel(result.rotation) } : null}
			settings={result.settings ? { label: settingsLabel(result.settings) } : null}
			bundle={result.gearSetup?.bundle ?? null}
			gearUnchanged={gearUnchanged}
			beforeGroup={beforeGroup}
			onEquip={() => {
				const equipped = equipBulkResult(host, result);
				onActivateTab('gear-tab');
				toastManager.add({ variant: 'success', body: equippedToast(equipped) });
			}}>
			{!isBaseResult &&
				resultAsSpec.items.map((spec, idx) => {
					if (itemSlotUnchanged(resultAsSpec.items, originalEquipmentSpec.items, idx)) return null;

					// The same item with a different enchant shows the compact change icon (enchant marker). A new
					// item appearing at all already says the slot changed.
					const sameItem = spec.id !== 0 && spec.id === originalEquipmentSpec.items[idx]?.id;
					return (
						<div key={idx} className="flex w-16 flex-col items-center gap-1">
							{sameItem ? (
								<div className="ui-bulk-result-item ui-bulk-item-cell" data-testid="bulk-result-item">
									<GearChangeIcon
										slot={idx}
										item={host.sim.db.lookupItemSpec(spec) ?? undefined}
										previousItem={currentGear.getEquippedItem(idx) ?? undefined}
										showEnchant
									/>
								</div>
							) : (
								<ItemDetailCell
									testId="bulk-result-item"
									className="ui-bulk-result-item ui-bulk-item-cell mb-0 p-0 [&_.ui-item-picker-labels-container]:hidden"
									slot={idx}
									item={spec.id !== 0 ? host.sim.db.lookupItemSpec(spec) : null}
								/>
							)}
							<span className="max-w-full truncate text-xs text-muted">{translateSlotName(idx)}</span>
						</div>
					);
				})}
		</BulkResultRowView>
	);
};
