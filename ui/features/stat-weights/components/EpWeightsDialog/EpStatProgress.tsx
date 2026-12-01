import type { StatWeightsStatProgress } from '@generated/proto/api';
import i18n from '@i18n/config';
import { Icon } from '@ui-kit/Icon';
import { ProgressTrackerBar } from '@ui-kit/ProgressTrackerDialog';
import { Spinner } from '@ui-kit/Spinner';
import { Table, TableCell, TableHeaderCell, TableRow } from '@ui-kit/Table';
import { type Ref, useImperativeHandle, useState } from 'react';

export interface EpStatProgressRow {
	name: string;
	done: boolean;
	/** How far the stat is toward leaving the run, 0 to 1. */
	progress: number;
}

export interface EpStatProgressProps {
	rows: readonly EpStatProgressRow[];
}

const text = (key: string, options: Record<string, string> = {}) => i18n.t(`sidebar.buttons.stat_weights.modal.progress.${key}`, options);

/**
 * A Target ± run's stats, which all run in the same rounds until each is within the target and leaves the run. A row
 * reads as a Batch step does: a spinner while it runs, a mark once it is done, and its own progress as a hairline over
 * its bottom border.
 */
export const EpStatProgress = ({ rows }: EpStatProgressProps) =>
	rows.length ? (
		<div className="w-full overflow-clip text-left">
			<Table dense flush size="sm" variant="rows" testId="ep-stat-progress">
				<thead>
					<TableRow>
						<TableHeaderCell scope="col" className="text-left">
							{i18n.t('sidebar.buttons.stat_weights.modal.column_headers.stat')}
						</TableHeaderCell>
						<TableHeaderCell scope="col">
							<span className="sr-only">{text('status')}</span>
						</TableHeaderCell>
					</TableRow>
				</thead>
				<tbody>
					{rows.map(({ name, done, progress }) => (
						<TableRow key={name} className="relative" data-state={done ? 'done' : 'running'} testId="ep-stat-progress-row">
							<TableCell>{name}</TableCell>
							<TableCell className="w-6 text-right">
								{done ? (
									<Icon name="circle-check" className="text-success" title={text('done')} testId="ep-stat-progress-done" />
								) : (
									<Spinner size="xs" tone="strong" className="ml-auto" label={text('running')} testId="ep-stat-progress-spinner" />
								)}
								<ProgressTrackerBar
									running
									variant="line"
									progress={progress}
									label={text('stat_progress', { stat: name })}
									className="absolute inset-x-0 -bottom-px"
									testId="ep-stat-progress-line"
								/>
							</TableCell>
						</TableRow>
					))}
				</tbody>
			</Table>
		</div>
	) : null;

export interface EpStatProgressHandle {
	setStats: (stats: readonly StatWeightsStatProgress[], target: number) => void;
}

// The share of the iterations a stat needs that it has run: a ± falls with the square root of the count.
const shareRun = (epCi: number, target: number) => (epCi > 0 ? Math.min(1, (target / epCi) ** 2) : 0);

/** Takes the run's stats through `ref`, so a progress tick renders this leaf and never the dialog. */
export const HandleEpStatProgress = ({ nameOf, ref }: { nameOf: (unitStat: number) => string; ref?: Ref<EpStatProgressHandle> }) => {
	const [rows, setRows] = useState<readonly EpStatProgressRow[]>([]);
	useImperativeHandle(
		ref,
		() => ({
			setStats: (stats, target) =>
				// A ± is an estimate and can rise from one round to the next; a row's line holds what it has shown.
				setRows(last =>
					stats.map(({ unitStat, epCi, done }, stat) => ({
						name: nameOf(unitStat),
						done,
						progress: done ? 1 : Math.max(last[stat]?.progress ?? 0, shareRun(epCi, target)),
					})),
				),
		}),
		[nameOf],
	);
	return <EpStatProgress rows={rows} />;
};
