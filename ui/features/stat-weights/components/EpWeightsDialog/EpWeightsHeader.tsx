import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { Menu, MenuItem } from '@ui-kit/Menu';
import { Pill } from '@ui-kit/Pill';
import { TableHeaderCell, TableRow } from '@ui-kit/Table';
import { tooltipAnchorProps } from '@ui-kit/Tooltip';
import { Fragment, type ReactNode } from 'react';

import type { EpColumn, EpReferencePick } from './types';
import { EP_TOOLTIP_ID, modalText } from './utils';

export interface EpWeightsHeaderProps {
	columns: EpColumn[];
	showThreatMetrics: boolean;
	showUpdateColumn?: boolean;
	showNewEp?: boolean;
	statAction?: ReactNode;
}

const ReferenceMenu = ({ pick }: { pick: EpReferencePick }) => (
	<div className="text-xs font-normal">
		<Menu
			surface="menu"
			align="end"
			triggerRender={<Button variant="link" size="none" className="inline-flex items-center gap-1" data-testid="ref-stat-select" />}
			trigger={
				<>
					{pick.label}
					<Icon name="chevron-down" />
				</>
			}>
			<li role="none" className="px-2 py-1 text-xs text-muted">
				{pick.heading}
			</li>
			{pick.choices.map(({ stat, name }) => (
				<MenuItem
					key={stat}
					layout="block"
					role="menuitemradio"
					aria-checked={stat === pick.stat}
					data-checked={stat === pick.stat ? '' : undefined}
					onClick={() => pick.onPick(stat)}>
					{name}
					{stat === pick.stat && <Icon name="check" className="ml-2" />}
				</MenuItem>
			))}
		</Menu>
	</div>
);

// Every label wraps: with threat metrics on, fourteen metric columns share the dialog's width.
// The sticky cells draw the row's bottom rule themselves, in its transparent border's place: a
// collapsed row border stays with the scrolled table, not with the header.
export const EpWeightsHeader = ({ columns, showThreatMetrics, showUpdateColumn = true, showNewEp = false, statAction }: EpWeightsHeaderProps) => (
	<TableRow className="border-b-transparent">
		<TableHeaderCell wrap className={['ui-ep-weights-table-header-cell', showThreatMetrics && 'lg:max-xl:pr-0']}>
			<span className="inline-flex items-center gap-1">
				{modalText('column_headers.stat')}
				{statAction}
			</span>
		</TableHeaderCell>
		{showUpdateColumn && (
			<TableHeaderCell wrap className={['ui-ep-weights-table-header-cell', showThreatMetrics && 'lg:max-xl:pr-0']}>
				{modalText('column_headers.weigh')}
			</TableHeaderCell>
		)}
		{columns.map(column => {
			const isAction = column.type === 'action';
			return (
				<Fragment key={column.id}>
					{isAction && showNewEp && (
						<TableHeaderCell
							wrap
							className={[
								'ui-ep-weights-table-header-cell ui-ep-weights-new-ep text-right',
								showThreatMetrics && 'max-lg:text-center lg:max-xl:pr-0',
							]}>
							<span {...tooltipAnchorProps(EP_TOOLTIP_ID, modalText('new_ep.tooltip'))}>{modalText('new_ep.label')}</span>
						</TableHeaderCell>
					)}
					<TableHeaderCell
						wrap
						data-column-type={isAction ? undefined : column.type}
						className={[
							'ui-ep-weights-table-header-cell',
							showThreatMetrics && 'lg:max-xl:pr-0',
							isAction
								? 'text-center'
								: [
										'text-right',
										column.type === 'weight' ? 'in-data-[stats-type=ep]:hidden' : 'in-data-[stats-type=weight]:hidden',
										showThreatMetrics && 'max-lg:text-center',
									],
						]}>
						<span {...tooltipAnchorProps(EP_TOOLTIP_ID, column.labelTooltip)}>{column.label}</span>
						{column.notice &&
							(column.notice.tooltip ? (
								<Button
									variant="unstyled"
									className="ml-1"
									aria-label={column.notice.tooltip ?? column.notice.label}
									{...tooltipAnchorProps(EP_TOOLTIP_ID, column.notice.tooltip)}>
									<Pill tone={column.notice.tone} size="xs" className="font-normal" testId="col-notice">
										{column.notice.label}
									</Pill>
								</Button>
							) : (
								<Pill tone={column.notice.tone} size="xs" className="ml-1 font-normal" testId="col-notice">
									{column.notice.label}
								</Pill>
							))}
						<Button
							variant="unstyled"
							data-testid="col-action"
							className="ml-1 data-disabled:cursor-default data-disabled:text-foreground-disabled"
							disabled={!!column.copyBlockedReason}
							focusableWhenDisabled
							onClick={column.onCopy}
							{...tooltipAnchorProps(EP_TOOLTIP_ID, column.copyBlockedReason ?? column.actionTooltip)}>
							<Icon name={isAction ? 'arrows-rotate' : 'copy'} />
						</Button>
						{column.reference && <ReferenceMenu pick={column.reference} />}
					</TableHeaderCell>
				</Fragment>
			);
		})}
	</TableRow>
);
