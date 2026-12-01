import { precisionErrorText } from '@features/results/model/target_precision';
import type { StatWeightsStatProgress } from '@generated/proto/api';
import i18n from '@i18n/config';
import { Icon } from '@ui-kit/Icon';
import { Spinner } from '@ui-kit/Spinner';
import { Table, TableCell, TableHeaderCell, TableRow } from '@ui-kit/Table';
import { type Ref, useImperativeHandle, useState } from 'react';

export interface EpStatProgressRow {
	name: string;
	/** The widest ± of its EP among the targeted metrics; 0 before the run has one. */
	epCi: number;
	done: boolean;
}

export interface EpStatProgressProps {
	rows: readonly EpStatProgressRow[];
	/** The run's Target ±, which sets the decimals of every row's ±. */
	target: number;
}

const text = (key: string) => i18n.t(`sidebar.buttons.stat_weights.modal.progress.${key}`);

/**
 * A Target ± run's stats, which all run in the same rounds: each shows its ± until it is within the target and leaves
 * the run.
 */
export const EpStatProgress = ({ rows, target }: EpStatProgressProps) =>
	rows.length ? (
		<div className="w-full overflow-clip text-left">
			<Table dense flush size="sm" variant="rows" testId="ep-stat-progress">
				<thead>
					<TableRow>
						<TableHeaderCell scope="col" className="text-left">
							{i18n.t('sidebar.buttons.stat_weights.modal.column_headers.stat')}
						</TableHeaderCell>
						<TableHeaderCell scope="col" className="text-right">
							{text('error')}
						</TableHeaderCell>
					</TableRow>
				</thead>
				<tbody>
					{rows.map(({ name, epCi, done }) => (
						<TableRow key={name} data-state={done ? 'done' : 'running'} testId="ep-stat-progress-row">
							<TableCell className={['transition-opacity duration-200 ease-out motion-reduce:transition-none', done && 'opacity-50']}>
								{name}
							</TableCell>
							<TableCell className="text-right tabular-nums">
								{done ? (
									<Icon name="circle-check" className="text-success" title={text('done')} testId="ep-stat-progress-done" />
								) : epCi > 0 ? (
									i18n.t('sidebar.precision.error', { error: precisionErrorText(epCi, target) })
								) : (
									<Spinner size="xs" className="ml-auto" label={text('running')} testId="ep-stat-progress-pending" />
								)}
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

/** Takes the run's stats through `ref`, so a progress tick renders this leaf and never the dialog. */
export const HandleEpStatProgress = ({ nameOf, ref }: { nameOf: (unitStat: number) => string; ref?: Ref<EpStatProgressHandle> }) => {
	const [{ stats, target }, setRun] = useState<{ stats: readonly StatWeightsStatProgress[]; target: number }>({ stats: [], target: 0 });
	useImperativeHandle(ref, () => ({ setStats: (next, nextTarget) => setRun({ stats: next, target: nextTarget }) }), []);
	return <EpStatProgress target={target} rows={stats.map(({ unitStat, epCi, done }) => ({ name: nameOf(unitStat), epCi, done }))} />;
};
