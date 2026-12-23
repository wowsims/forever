import type { MeleeCritCapInfo } from '@generated/proto/api';
import i18n from '@i18n/config';
import { NoticeIcon } from '@ui-kit/Notice';
import { Skeleton } from '@ui-kit/Skeleton';
import { TableCell, TableRow } from '@ui-kit/Table';
import { Tooltip } from '@ui-kit/Tooltip';
import { TooltipAnchor } from '@ui-kit/TooltipAnchor';
import { useId } from 'react';

import { TooltipRow } from './TooltipRow';
import { critCapClass, critCapState } from './utils/stat_display';

export interface CritCapRowProps {
	info: MeleeCritCapInfo;
	text: string;
	pending?: boolean;
}

const percent = (value: number): string => `${value.toFixed(2)}%`;

/** A share the sum adds or takes away. One that rounds to zero has no sign. */
const signedPercent = (value: number): string => {
	const amount = percent(Math.abs(value));
	if (amount === '0.00%') return amount;
	return `${value > 0 ? '+' : '−'}${amount}`;
};

export const CritCapRow = ({ info, text, pending }: CritCapRowProps) => {
	const id = useId();
	const state = critCapState(info.delta);
	const over = state === 'over_by';
	const distance = percent(Math.abs(info.delta));
	const canRaiseBy = info.remainingExpertise + info.remainingHit;
	return (
		<TableRow testId="character-stats-table-row" className="ui-character-stats-row">
			<TableCell className="ui-character-stats-label">
				{i18n.t('sidebar.character_stats.melee_crit_cap')}
				{over && !pending && (
					<NoticeIcon level="warning" size="1x" label={i18n.t('common.list_picker.warnings')} className="ml-1">
						{i18n.t('sidebar.character_stats.attack_table.over_cap', { amount: distance })}
					</NoticeIcon>
				)}
			</TableCell>
			<TableCell className="ui-character-stats-value">
				{pending ? (
					<Skeleton />
				) : (
					<>
						<div className="ui-stat-value-link-container" data-tone={over ? 'negative' : 'neutral'}>
							<TooltipAnchor tooltipId={id} testId="stat-value-link" className={critCapClass(info.delta)}>
								{`${text} `}
							</TooltipAnchor>
						</div>
						<Tooltip
							id={id}
							content={
								<>
									<p>{i18n.t('sidebar.character_stats.attack_table.description')}</p>
									<TooltipRow label={i18n.t('sidebar.character_stats.attack_table.all_white_hits')} value={percent(100)} />
									<TooltipRow label={i18n.t('sidebar.character_stats.attack_table.glancing')} value={signedPercent(-info.glancing)} />
									<TooltipRow label={i18n.t('sidebar.character_stats.attack_table.miss')} value={signedPercent(-info.remainingHit)} />
									<TooltipRow
										label={i18n.t('sidebar.character_stats.attack_table.dodge_parry')}
										value={signedPercent(-info.remainingExpertise)}
									/>
									{info.block > 0 && (
										<TooltipRow label={i18n.t('sidebar.character_stats.attack_table.block')} value={signedPercent(-info.block)} />
									)}
									{info.specOffset !== 0 && (
										<TooltipRow label={i18n.t('sidebar.character_stats.attack_table.proc_crit')} value={signedPercent(-info.specOffset)} />
									)}
									<TooltipRow label={i18n.t('sidebar.character_stats.attack_table.suppression')} value={signedPercent(info.suppression)} />
									<hr className="my-2" />
									<TooltipRow
										label={i18n.t('sidebar.character_stats.attack_table.cap')}
										value={percent(info.critCap)}
										className="font-bold"
									/>
									<TooltipRow label={i18n.t('sidebar.character_stats.attack_table.your_crit')} value={percent(info.critCap + info.delta)} />
									<TooltipRow
										label={i18n.t(`sidebar.character_stats.crit_cap.${state}`)}
										value={distance}
										className={critCapClass(info.delta)}
									/>
									{canRaiseBy > 0 && (
										<p className="mt-2 mb-0">
											{i18n.t('sidebar.character_stats.attack_table.can_raise_by', { amount: percent(canRaiseBy) })}
										</p>
									)}
								</>
							}
						/>
					</>
				)}
			</TableCell>
		</TableRow>
	);
};
