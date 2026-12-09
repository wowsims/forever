import type { EpMetric, EpValue, StatWeightsResult } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { Player } from '@sim/player/player';
import type { Stats, UnitStat } from '@sim/proto/stats';
import type { StatWeightActionSettings } from '@sim/settings/stat_weight_settings';
import { sanitizeId } from '@sim/utils/format';
import { roundFloat } from '@sim/utils/math';
import { BooleanPicker } from '@ui-kit/BooleanPicker';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { Pill } from '@ui-kit/Pill';
import { TableCell, TableRow } from '@ui-kit/Table';
import { NumberField } from '@ui-kit/TextField';
import { tooltipAnchorProps } from '@ui-kit/Tooltip';
import { TooltipButton } from '@ui-kit/TooltipButton';
import { toneTextClass } from '@ui-kit/utils/css';
import clsx from 'clsx';

import type { EpMetricInfo } from '../../model/ep_plan';
import { type CombinedEp, type EpEntry, epStatResult, epValueOf } from '../../model/ep_result';
import { ReferenceMenu } from './ReferenceMenu';
import { StatWeightCells } from './StatWeightCells';
import type { EpReferenceTag, MissingValue } from './types';
import { EP_TOOLTIP_ID, statHelpLines } from './utils';

/** One shown metric's pair of cells: its value (none before a run, or for a stat or metric the run did not weigh, or an excluded stat) and its EP ratio. */
export interface StatWeightRowMetric {
	metric: EpMetric;
	value?: EpValue;
	epRatio: number;
}

export interface StatWeightRowInclude {
	value: boolean;
	/** Set for a reference stat, which every run weighs: a lock with this tooltip takes the toggle's place. */
	lockedReason?: string;
	onChange: (included: boolean) => void;
}

const weighText = (key: string) => i18n.t(`sidebar.buttons.stat_weights.modal.weigh.${key}`);

const NewEpValue = ({ value, currentEp }: { value: number; currentEp: number }) => {
	const difference = value - currentEp;
	const shownDifference = Math.abs(difference).toFixed(2);
	const sign = shownDifference === '0.00' ? undefined : difference > 0 ? 'positive' : 'negative';
	return (
		<>
			{value.toFixed(2)}
			{sign && (
				<span className={clsx('ml-1 text-xs whitespace-nowrap', toneTextClass(sign))}>
					{sign === 'positive' ? '▲' : '▼'} {shownDifference}
				</span>
			)}
		</>
	);
};

export interface StatWeightRowViewProps {
	stat: UnitStat;
	fullName: string;
	shortName: string;
	/** The tooltip of the icon next to the stat name, one line each, with no icon without any. */
	helpLines?: string[];
	/** One per group of shown metrics whose EPs divide by this stat. */
	referenceTags?: EpReferenceTag[];
	metrics: StatWeightRowMetric[];
	missing?: MissingValue;
	/** The row's weighted EP minus its current EP weight, which colours the EP cells. */
	epDelta: number;
	/** What Apply would write, in the stored unit. The New EP cell stays empty without it. */
	newEp?: number;
	showNewEp?: boolean;
	/** The stored EP weight. The Current EP cell shows it per percentage point for a rating with a percent, as stored otherwise. */
	currentEp: number;
	/** Called with the stored unit. */
	onCurrentEpChange: (value: number) => void;
	/** Absent for a stat outside the spec's EP set: the Weigh cell stays empty. */
	include?: StatWeightRowInclude;
	showThreatMetrics: boolean;
	showUpdateColumn?: boolean;
}

export const StatWeightRowView = ({
	stat,
	fullName,
	shortName,
	helpLines = [],
	referenceTags = [],
	metrics,
	missing,
	epDelta,
	newEp,
	showNewEp = false,
	currentEp,
	onCurrentEpChange,
	include,
	showThreatMetrics,
	showUpdateColumn = true,
}: StatWeightRowViewProps) => {
	const cellClassName = clsx('ui-ep-weights-table-cell', showThreatMetrics && 'max-lg:pl-0');

	return (
		<TableRow className="ui-ep-weights-stat-row" data-reference={referenceTags.length ? '' : undefined}>
			<TableCell className={cellClassName}>
				<span className="inline-flex items-center gap-1">
					{fullName}
					{helpLines.length > 0 && (
						<TooltipButton
							tooltip={helpLines.map(line => (
								<div key={line}>{line}</div>
							))}
							label={helpLines.join(', ')}
						/>
					)}
				</span>
				{referenceTags.map(({ text, pick }) => (
					<ReferenceMenu
						key={text}
						pick={pick}
						triggerRender={<Button variant="unstyled" className={clsx('ml-1', showThreatMetrics && 'max-lg:hidden')} />}
						trigger={
							<Pill tone="primary" size="xs" className="font-normal">
								{text}
								<Icon name="chevron-down" />
							</Pill>
						}
					/>
				))}
			</TableCell>
			{showUpdateColumn && (
				<TableCell testId="swcalc-include-toggle" className={cellClassName}>
					{include?.lockedReason ? (
						<Button variant="unstyled" aria-label={include.lockedReason} {...tooltipAnchorProps(EP_TOOLTIP_ID, include.lockedReason)}>
							<Icon name="lock" className="text-muted" />
						</Button>
					) : (
						include && <BooleanPicker id={`sw-stat-toggle-${sanitizeId(fullName)}`} value={include.value} onChange={include.onChange} />
					)}
				</TableCell>
			)}
			{metrics.map(({ metric, value, epRatio }) => (
				<StatWeightCells key={metric} stat={stat} value={value} epRatio={epRatio} epDelta={epDelta} missing={missing} cellClassName={cellClassName} />
			))}
			{showNewEp && (
				<TableCell className={[cellClassName, 'ui-ep-weights-new-ep text-right']}>
					{newEp !== undefined && <NewEpValue value={stat.storedEpToShown(newEp)} currentEp={stat.storedEpToShown(currentEp)} />}
				</TableCell>
			)}
			<TableCell testId="current-ep" className={cellClassName}>
				<span className="inline-flex items-center gap-1">
					<NumberField
						id={`ep-weight-stat-${sanitizeId(shortName)}`}
						float
						value={stat.storedEpToShown(currentEp)}
						onChange={value => onCurrentEpChange(roundFloat(stat.shownEpToStored(value)))}
						inputClassName={showThreatMetrics ? 'ui-ep-weights-compact-input' : undefined}
					/>
					{include && !include.value && (
						<span
							className={clsx('text-xs text-muted', showThreatMetrics && 'max-lg:hidden')}
							{...tooltipAnchorProps(EP_TOOLTIP_ID, weighText('kept_tooltip'))}>
							{weighText('kept')}
						</span>
					)}
				</span>
			</TableCell>
		</TableRow>
	);
};

export interface StatWeightRowProps {
	stat: UnitStat;
	metrics: readonly EpMetricInfo[];
	referenceTags?: EpReferenceTag[];
	result: StatWeightsResult | null;
	epRatios: number[];
	combinedEp: CombinedEp | null;
	newEpEntries?: readonly EpEntry[];
	showNewEp?: boolean;
	epWeights: Stats;
	settings: StatWeightActionSettings;
	player: Player<any>;
	lockedReason: (stat: UnitStat) => string | undefined;
	isExcluded: (stat: UnitStat) => boolean;
	includable: boolean;
	showThreatMetrics: boolean;
	showUpdateColumn?: boolean;
}

export const StatWeightRow = ({
	stat,
	metrics,
	referenceTags,
	result,
	epRatios,
	combinedEp,
	newEpEntries,
	showNewEp,
	epWeights,
	settings,
	player,
	lockedReason,
	isExcluded,
	includable,
	showThreatMetrics,
	showUpdateColumn = true,
}: StatWeightRowProps) => {
	const excluded = isExcluded(stat);
	const rowResult = excluded ? null : result;
	const currentEp = epWeights.getUnitStat(stat);
	// A blocked metric has no EPs to sum, so the sum says nothing about the current weight.
	const weightedEp = combinedEp?.blockedBy === undefined ? combinedEp?.entries.find(entry => entry.stat.equals(stat))?.value : undefined;
	// A stat outside the spec's EP set is in no run, so it has no value to wait for.
	const missing: MissingValue = excluded ? 'not_weighed' : result && includable ? 'next_run' : 'not_applicable';

	return (
		<StatWeightRowView
			stat={stat}
			fullName={stat.getWeightName(player.getClass())}
			shortName={stat.getShortName(player.playerClass.classID)}
			helpLines={statHelpLines(stat, rowResult ? epStatResult(rowResult, stat) : undefined)}
			referenceTags={referenceTags}
			metrics={metrics.map(({ metric }) => ({
				metric,
				value: rowResult ? epValueOf(rowResult, metric, stat) : undefined,
				epRatio: epRatios[metric],
			}))}
			missing={missing}
			epDelta={weightedEp === undefined ? 0 : weightedEp - currentEp}
			newEp={newEpEntries?.find(entry => entry.stat.equals(stat))?.value}
			showNewEp={showNewEp}
			currentEp={currentEp}
			onCurrentEpChange={value => player.setEpWeights(player.getEpWeights().withUnitStat(stat, value))}
			include={
				includable
					? {
							value: !excluded,
							lockedReason: lockedReason(stat),
							onChange: included => settings.setStatExcluded(stat, !included),
						}
					: undefined
			}
			showThreatMetrics={showThreatMetrics}
			showUpdateColumn={showUpdateColumn}
		/>
	);
};
