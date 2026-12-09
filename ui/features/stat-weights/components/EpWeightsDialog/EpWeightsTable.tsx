import type { EpMetric, StatWeightsResult } from '@generated/proto/api';
import type { Player } from '@sim/player/player';
import type { Stats, UnitStat } from '@sim/proto/stats';
import type { StatWeightActionSettings } from '@sim/settings/stat_weight_settings';
import { Table } from '@ui-kit/Table';
import { type ReactNode, useCallback } from 'react';

import type { EpMetricInfo } from '../../model/ep_plan';
import type { CombinedEp } from '../../model/ep_result';
import type { EpStatSet } from '../../model/ep_unit_stats';
import { isEpStat } from '../../model/ep_unit_stats';
import { EpRatiosRow } from './EpRatiosRow';
import { EpWeightsHeader } from './EpWeightsHeader';
import { StatWeightRow } from './StatWeightRow';
import type { ComputeEpAction, EpColumn, StatsType } from './types';

export interface EpWeightsTableViewProps {
	columns: EpColumn[];
	statsType: StatsType;
	epRatios: number[];
	onEpRatioChange: (metric: EpMetric, value: number) => void;
	computeEp: ComputeEpAction;
	showThreatMetrics: boolean;
	showEpRatios: boolean;
	/** The Update column picks which stats a calculation writes. A gear planner has no calculation. */
	showUpdateColumn?: boolean;
	statAction?: ReactNode;
	children: ReactNode;
}

export const EpWeightsTableView = ({
	columns,
	statsType,
	epRatios,
	onEpRatioChange,
	computeEp,
	showThreatMetrics,
	showEpRatios,
	showUpdateColumn = true,
	statAction,
	children,
}: EpWeightsTableViewProps) => (
	<div data-testid="results-ep-table-container" className="relative flex-1 overflow-y-auto">
		<Table
			testId="results-ep-table"
			striped="solid"
			className={[showThreatMetrics && 'max-lg:pr-0', `stats-type-${statsType}`]}
			data-stats-type={statsType}>
			<thead>
				<EpWeightsHeader columns={columns} showThreatMetrics={showThreatMetrics} showUpdateColumn={showUpdateColumn} statAction={statAction} />
				{showEpRatios && (
					<EpRatiosRow
						columns={columns}
						epRatios={epRatios}
						onEpRatioChange={onEpRatioChange}
						computeEp={computeEp}
						showThreatMetrics={showThreatMetrics}
					/>
				)}
			</thead>
			<tbody>{children}</tbody>
		</Table>
	</div>
);

export interface EpWeightsTableProps {
	columns: EpColumn[];
	metrics: readonly EpMetricInfo[];
	stats: UnitStat[];
	statsType: StatsType;
	result: StatWeightsResult | null;
	epRatios: number[];
	combinedEp: CombinedEp | null;
	epWeights: Stats;
	settings: StatWeightActionSettings;
	player: Player<any>;
	epStatSet: EpStatSet;
	isReferenceStat: (stat: UnitStat) => boolean;
	isExcluded: (stat: UnitStat) => boolean;
	computeEp: ComputeEpAction;
	showThreatMetrics: boolean;
	showEpRatios: boolean;
	showUpdateColumn?: boolean;
	statAction?: ReactNode;
}

export const EpWeightsTable = ({
	columns,
	metrics,
	stats,
	statsType,
	result,
	epRatios,
	combinedEp,
	epWeights,
	settings,
	player,
	epStatSet,
	isReferenceStat,
	isExcluded,
	computeEp,
	showThreatMetrics,
	showEpRatios,
	showUpdateColumn = true,
	statAction,
}: EpWeightsTableProps) => {
	const onEpRatioChange = useCallback(
		(metric: EpMetric, value: number) => {
			const next = player.getEpRatios();
			next[metric] = value;
			player.setEpRatios(next);
		},
		[player],
	);

	return (
		<EpWeightsTableView
			columns={columns}
			statsType={statsType}
			epRatios={epRatios}
			onEpRatioChange={onEpRatioChange}
			computeEp={computeEp}
			showThreatMetrics={showThreatMetrics}
			showEpRatios={showEpRatios}
			showUpdateColumn={showUpdateColumn}
			statAction={statAction}>
			{stats.map(stat => (
				<StatWeightRow
					key={stat.getKey()}
					stat={stat}
					metrics={metrics}
					result={result}
					epRatios={epRatios}
					combinedEp={combinedEp}
					epWeights={epWeights}
					settings={settings}
					player={player}
					isReferenceStat={isReferenceStat}
					isExcluded={isExcluded}
					includable={isEpStat(stat, epStatSet)}
					showThreatMetrics={showThreatMetrics}
					showUpdateColumn={showUpdateColumn}
				/>
			))}
		</EpWeightsTableView>
	);
};
