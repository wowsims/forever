import type { EpMetric, EpValue, StatWeightsResult } from '@generated/proto/api';
import type { Player } from '@sim/player/player';
import type { Stats, UnitStat } from '@sim/proto/stats';
import type { StatWeightActionSettings } from '@sim/settings/stat_weight_settings';
import { sanitizeId } from '@sim/utils/format';
import { roundFloat } from '@sim/utils/math';
import { BooleanPicker } from '@ui-kit/BooleanPicker';
import { TableCell, TableRow } from '@ui-kit/Table';
import { NumberField } from '@ui-kit/TextField';
import { TooltipButton } from '@ui-kit/TooltipButton';
import clsx from 'clsx';

import type { EpMetricInfo } from '../../model/ep_plan';
import { type CombinedEp, epStatResult, epValueOf } from '../../model/ep_result';
import { StatWeightCells } from './StatWeightCells';
import { statHelpLines } from './utils';

/** One shown metric's pair of cells: its value (none before a run, or for a stat or metric the run did not weigh, or an excluded stat) and its EP ratio. */
export interface StatWeightRowMetric {
	metric: EpMetric;
	value?: EpValue;
	epRatio: number;
}

export interface StatWeightRowInclude {
	value: boolean;
	disabled: boolean;
	onChange: (included: boolean) => void;
}

export interface StatWeightRowViewProps {
	stat: UnitStat;
	fullName: string;
	shortName: string;
	/** The tooltip of the icon next to the stat name, one line each, with no icon without any. */
	helpLines?: string[];
	metrics: StatWeightRowMetric[];
	/** The row's weighted EP minus its current EP weight, which colours the EP cells. */
	epDelta: number;
	/** The stored EP weight. The Current EP cell shows it per percentage point for a rating with a percent, as stored otherwise. */
	currentEp: number;
	/** Called with the stored unit. */
	onCurrentEpChange: (value: number) => void;
	/** Absent for a stat outside the spec's EP set: the Update cell stays empty. */
	include?: StatWeightRowInclude;
	showThreatMetrics: boolean;
	showUpdateColumn?: boolean;
}

export const StatWeightRowView = ({
	stat,
	fullName,
	shortName,
	helpLines = [],
	metrics,
	epDelta,
	currentEp,
	onCurrentEpChange,
	include,
	showThreatMetrics,
	showUpdateColumn = true,
}: StatWeightRowViewProps) => {
	const cellClassName = clsx('ui-ep-weights-table-cell', showThreatMetrics && 'max-lg:pl-0');

	return (
		<TableRow>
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
			</TableCell>
			{showUpdateColumn && (
				<TableCell testId="swcalc-include-toggle" className={cellClassName}>
					{include && (
						<BooleanPicker
							id={`sw-stat-toggle-${sanitizeId(fullName)}`}
							value={include.value}
							disabled={include.disabled}
							onChange={include.onChange}
						/>
					)}
				</TableCell>
			)}
			{metrics.map(({ metric, value, epRatio }) => (
				<StatWeightCells key={metric} stat={stat} value={value} epRatio={epRatio} epDelta={epDelta} cellClassName={cellClassName} />
			))}
			<TableCell testId="current-ep" className={cellClassName}>
				<NumberField
					id={`ep-weight-stat-${sanitizeId(shortName)}`}
					float
					value={stat.storedEpToShown(currentEp)}
					onChange={value => onCurrentEpChange(roundFloat(stat.shownEpToStored(value)))}
					inputClassName={showThreatMetrics ? 'ui-ep-weights-compact-input' : undefined}
				/>
			</TableCell>
		</TableRow>
	);
};

export interface StatWeightRowProps {
	stat: UnitStat;
	metrics: readonly EpMetricInfo[];
	result: StatWeightsResult | null;
	epRatios: number[];
	combinedEp: CombinedEp | null;
	epWeights: Stats;
	settings: StatWeightActionSettings;
	player: Player<any>;
	/** A reference stat is never excluded, and its toggle is locked. */
	isReferenceStat: (stat: UnitStat) => boolean;
	isExcluded: (stat: UnitStat) => boolean;
	includable: boolean;
	showThreatMetrics: boolean;
	showUpdateColumn?: boolean;
}

export const StatWeightRow = ({
	stat,
	metrics,
	result,
	epRatios,
	combinedEp,
	epWeights,
	settings,
	player,
	isReferenceStat,
	isExcluded,
	includable,
	showThreatMetrics,
	showUpdateColumn = true,
}: StatWeightRowProps) => {
	const excluded = isExcluded(stat);
	const rowResult = excluded ? null : result;
	const currentEp = epWeights.getUnitStat(stat);
	// A blocked metric's EPs all read 0, so their sum says nothing about the current weight.
	const weightedEp = combinedEp?.blockedBy === undefined ? combinedEp?.entries.find(entry => entry.stat.equals(stat))?.value : undefined;

	return (
		<StatWeightRowView
			stat={stat}
			fullName={stat.getWeightName(player.getClass())}
			shortName={stat.getShortName(player.playerClass.classID)}
			helpLines={statHelpLines(stat, rowResult ? epStatResult(rowResult, stat) : undefined)}
			metrics={metrics.map(({ metric }) => ({
				metric,
				value: rowResult ? epValueOf(rowResult, metric, stat) : undefined,
				epRatio: epRatios[metric],
			}))}
			epDelta={weightedEp === undefined ? 0 : weightedEp - currentEp}
			currentEp={currentEp}
			onCurrentEpChange={value => player.setEpWeights(player.getEpWeights().withUnitStat(stat, value))}
			include={
				includable
					? {
							value: !excluded,
							disabled: isReferenceStat(stat),
							onChange: included => settings.setStatExcluded(stat, !included),
						}
					: undefined
			}
			showThreatMetrics={showThreatMetrics}
			showUpdateColumn={showUpdateColumn}
		/>
	);
};
