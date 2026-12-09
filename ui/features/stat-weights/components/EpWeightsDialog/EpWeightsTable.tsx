import type { StatWeightsResult } from '@generated/proto/api';
import type { Player } from '@sim/player/player';
import type { Stats, UnitStat } from '@sim/proto/stats';
import type { StatWeightActionSettings } from '@sim/settings/stat_weight_settings';
import { Table } from '@ui-kit/Table';
import type { ReactNode } from 'react';

import type { EpMetricInfo } from '../../model/ep_plan';
import type { CombinedEp, EpEntry } from '../../model/ep_result';
import type { EpStatSet } from '../../model/ep_unit_stats';
import { isEpStat } from '../../model/ep_unit_stats';
import { EpWeightsHeader } from './EpWeightsHeader';
import { StatWeightRow } from './StatWeightRow';
import type { EpColumn, EpReferenceTag, StatsType } from './types';

export interface EpWeightsTableViewProps {
	columns: EpColumn[];
	statsType: StatsType;
	showThreatMetrics: boolean;
	/** The Weigh column picks which stats a calculation weighs and Apply writes. A gear planner has no calculation. */
	showUpdateColumn?: boolean;
	showNewEp?: boolean;
	statAction?: ReactNode;
	children: ReactNode;
}

export const EpWeightsTableView = ({
	columns,
	statsType,
	showThreatMetrics,
	showUpdateColumn = true,
	showNewEp = false,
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
				<EpWeightsHeader
					columns={columns}
					showThreatMetrics={showThreatMetrics}
					showUpdateColumn={showUpdateColumn}
					showNewEp={showNewEp}
					statAction={statAction}
				/>
			</thead>
			<tbody>{children}</tbody>
		</Table>
	</div>
);

export interface EpWeightsTableProps {
	columns: EpColumn[];
	/** The metrics with a column in the table. */
	metrics: readonly EpMetricInfo[];
	stats: UnitStat[];
	referenceTags: (stat: UnitStat) => EpReferenceTag[];
	statsType: StatsType;
	result: StatWeightsResult | null;
	epRatios: number[];
	combinedEp: CombinedEp | null;
	newEpEntries?: readonly EpEntry[];
	epWeights: Stats;
	settings: StatWeightActionSettings;
	player: Player<any>;
	epStatSet: EpStatSet;
	lockedReason: (stat: UnitStat) => string | undefined;
	isExcluded: (stat: UnitStat) => boolean;
	showThreatMetrics: boolean;
	showUpdateColumn?: boolean;
	showNewEp?: boolean;
	statAction?: ReactNode;
}

export const EpWeightsTable = ({
	columns,
	metrics,
	stats,
	referenceTags,
	statsType,
	result,
	epRatios,
	combinedEp,
	newEpEntries,
	epWeights,
	settings,
	player,
	epStatSet,
	lockedReason,
	isExcluded,
	showThreatMetrics,
	showUpdateColumn = true,
	showNewEp = false,
	statAction,
}: EpWeightsTableProps) => (
	<EpWeightsTableView
		columns={columns}
		statsType={statsType}
		showThreatMetrics={showThreatMetrics}
		showUpdateColumn={showUpdateColumn}
		showNewEp={showNewEp}
		statAction={statAction}>
		{stats.map(stat => (
			<StatWeightRow
				key={stat.getKey()}
				stat={stat}
				metrics={metrics}
				referenceTags={referenceTags(stat)}
				result={result}
				epRatios={epRatios}
				combinedEp={combinedEp}
				newEpEntries={newEpEntries}
				showNewEp={showNewEp}
				epWeights={epWeights}
				settings={settings}
				player={player}
				lockedReason={lockedReason}
				isExcluded={isExcluded}
				includable={isEpStat(stat, epStatSet)}
				showThreatMetrics={showThreatMetrics}
				showUpdateColumn={showUpdateColumn}
			/>
		))}
	</EpWeightsTableView>
);
