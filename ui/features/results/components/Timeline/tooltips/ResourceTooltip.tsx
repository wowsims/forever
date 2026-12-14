import i18n from '@i18n/config';
import type { ResourceGroupLog, ResourceLog } from '@sim/proto/combat_log';
import { resourceCssName } from '@sim/proto/names';
import { TIMELINE_SERIES_TEXT } from '@ui-kit/utils/colors';
import clsx from 'clsx';
import { Fragment } from 'react';

import { percentageResources } from '../../../model/timeline/constants';
import { TooltipAuras } from './TooltipAuras';
import { TooltipLogItem } from './TooltipLogItem';

export interface ResourceTooltipProps {
	log: ResourceGroupLog;
	maxValue: number;
	includeAuras: boolean;
}

const signed = (change: number): string => (change < 0 ? change.toFixed(1) : `+${change.toFixed(1)}`);

// The share of a gain that regen buffs add, the same for every tick of its stretch.
const buffedShare = ({ regen }: ResourceLog): number => (regen?.buffed ? regen.buffed / regen.amount : 0);

export const ResourceTooltip = ({ log, maxValue, includeAuras }: ResourceTooltipProps) => {
	const seriesColorClass = TIMELINE_SERIES_TEXT[resourceCssName(log.resourceType)];
	const asPercent = percentageResources.includes(log.resourceType);
	const display = (value: number) => (asPercent ? `${value.toFixed(1)} (${((value / maxValue) * 100).toFixed(0)}%)` : `${value.toFixed(1)}`);

	return (
		<div data-resource={resourceCssName(log.resourceType)} className="ui-timeline-tooltip">
			<div data-testid="timeline-tooltip-header" className="ui-timeline-tooltip-header">
				<span className="font-bold">{log.timestamp.toFixed(2)}s</span>
			</div>
			<div className="ui-timeline-tooltip-body">
				<div data-testid="timeline-tooltip-body-row" className="ui-timeline-tooltip-body-row">
					<span data-testid="series-color" className={clsx('font-bold', seriesColorClass)}>
						{i18n.t('results_tab.details.timeline.tooltips.before')}: {display(log.valueBefore)}
					</span>
				</div>
				<ul data-testid="timeline-mana-events">
					{log.logs.map((resourceLog, index) => {
						const change = resourceLog.valueAfter - resourceLog.valueBefore;
						const buffed = change * buffedShare(resourceLog);
						return (
							<Fragment key={index}>
								<TooltipLogItem log={resourceLog} seriesColorClass={seriesColorClass}>
									{signed(change - buffed)}
								</TooltipLogItem>
								{buffed > 0 && (
									<li>
										<span>{i18n.t('results_tab.details.timeline.tooltips.regen_buffs')}</span>
										<span data-testid="series-color" className={clsx('font-bold', seriesColorClass)}>
											{signed(buffed)}
										</span>
									</li>
								)}
							</Fragment>
						);
					})}
				</ul>
				<div data-testid="timeline-tooltip-body-row" className="ui-timeline-tooltip-body-row">
					<span data-testid="series-color" className={clsx('font-bold', seriesColorClass)}>
						{i18n.t('results_tab.details.timeline.tooltips.after')}: {display(log.valueAfter)}
					</span>
				</div>
			</div>
			{includeAuras && <TooltipAuras log={log} />}
		</div>
	);
};
