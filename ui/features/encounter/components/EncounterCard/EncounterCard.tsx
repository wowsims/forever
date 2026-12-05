import { Encounter as EncounterProto, Stat, Target as TargetProto } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateMobType, translateStat } from '@i18n/localization';
import { targetMobType } from '@sim/proto/target';
import { formatToNumber, formatToPercent } from '@sim/utils/format';
import { InfoCard } from '@ui-kit/InfoCard';
import { Pill } from '@ui-kit/Pill';
import { SegmentBar, type SegmentBarLegendEntry, type SegmentBarSegment } from '@ui-kit/SegmentBar';
import clsx from 'clsx';
import { Fragment } from 'react';

import { axisTicks, executeWindows, fightClock, targetInputsText } from '../../model/encounter_card';

export interface EncounterCardProps {
	name: string;
	source: 'preset' | 'saved';
	encounter: EncounterProto;
	zoneName?: string;
	/** Swing and Damage columns, which only matter to a tank. */
	showAttacks?: boolean;
}

const FLAGS = [
	['parry_haste', (target: TargetProto) => target.parryHaste],
	['crushes', (target: TargetProto) => target.canCrush],
	['bleed_immune', (target: TargetProto) => target.bleedImmune],
	['dual_wield', (target: TargetProto) => target.dualWield],
	['suppress_dodge', (target: TargetProto) => target.suppressDodge],
] as const;

const card = (key: string, options: Record<string, unknown> = {}) => i18n.t(`settings_tab.encounter.card.${key}`, options);
const wholeNumber = (value: number) => formatToNumber(value, { maximumFractionDigits: 0, useGrouping: false });
const CELL = clsx('p-1 text-right align-baseline whitespace-nowrap');
const tankName = (tankIndex: number) => i18n.t(tankIndex === 0 ? 'common.tanks.main_tank' : `common.tanks.tank_${tankIndex + 1}`);

export const EncounterCard = ({ name, source, encounter, zoneName, showAttacks = false }: EncounterCardProps) => {
	const { duration, targets } = encounter;
	const mobTypes = [...new Set(targets.map(targetMobType))];
	const flags = FLAGS.filter(([, isOn]) => targets.some(isOn));
	const { below20, below35, window20, window35 } = executeWindows(encounter.executeProportion20, encounter.executeProportion35);
	const segments: Array<SegmentBarSegment> = [
		...(window35 ? [{ ...window35, tone: 'warning' as const }] : []),
		...(window20 ? [{ ...window20, tone: 'danger' as const }] : []),
	];
	const legend: Array<SegmentBarLegendEntry> = [
		...(window35 ? [{ tone: 'warning' as const, label: formatToPercent(below35) }] : []),
		...(window20 ? [{ tone: 'danger' as const, label: formatToPercent(below20) }] : []),
	];
	const ticks = axisTicks(duration).map(({ time, left }) => ({ left, label: fightClock(time) }));

	return (
		<InfoCard testId="encounter-card">
			<InfoCard.Header
				title={name}
				badge={
					<Pill size="xs" rounded="xs" testId="encounter-card-source">
						{card(source)}
					</Pill>
				}
			/>
			<InfoCard.Section rule={false}>
				<SegmentBar
					summary={
						<>
							<span className="text-xs font-semibold text-foreground">{fightClock(duration)}</span>{' '}
							{card('variation', { seconds: encounter.durationVariation })}
						</>
					}
					segments={segments}
					ticks={ticks}
					legend={legend}
				/>
			</InfoCard.Section>
			{targets.length > 0 && (
				<InfoCard.Section dense>
					<table className="w-full border-collapse text-xs tabular-nums">
						<thead>
							<tr className="text-2xs text-muted">
								<th className="w-full p-1 text-left font-normal">{i18n.t('settings_tab.encounter.target')}</th>
								{[card('level'), translateStat(Stat.StatArmor), ...(showAttacks ? [card('swing'), card('damage')] : [])].map(label => (
									<th key={label} className={clsx(CELL, 'font-normal')}>
										{label}
									</th>
								))}
							</tr>
						</thead>
						<tbody>
							{targets.map((target, index) => {
								const inputs = targetInputsText(target);
								return (
									<Fragment key={index}>
										<tr className="border-t border-border-muted">
											<td className="p-1 text-left align-baseline">
												<span className="font-semibold">{target.name}</span>
												{target.tankIndex >= 0 && (
													<Pill size="xs" rounded="xs" className="ml-2 align-baseline text-2xs whitespace-nowrap">
														{tankName(target.tankIndex)}
													</Pill>
												)}
											</td>
											<td className={CELL}>{target.level}</td>
											<td className={CELL}>{wholeNumber(target.stats[Stat.StatArmor] ?? 0)}</td>
											{showAttacks && <td className={CELL}>{card('seconds', { seconds: target.swingSpeed.toFixed(1) })}</td>}
											{showAttacks && <td className={CELL}>{wholeNumber(target.minBaseDamage)}</td>}
										</tr>
										{inputs && (
											<tr>
												<td colSpan={showAttacks ? 5 : 3} className="px-1 pb-1 text-left text-2xs text-muted">
													{inputs}
												</td>
											</tr>
										)}
									</Fragment>
								);
							})}
						</tbody>
					</table>
				</InfoCard.Section>
			)}
			<InfoCard.Section className="flex flex-wrap gap-2">
				<Pill size="xs" rounded="xs">
					<span className="font-normal text-muted">{i18n.t('settings_tab.encounter.zone.label')}</span>
					{zoneName ?? i18n.t('common.none')}
				</Pill>
				{mobTypes.map(mobType => (
					<Pill key={mobType} size="xs" rounded="xs">
						<span className="font-normal text-muted">{card('mob_type')}</span>
						{translateMobType(mobType)}
					</Pill>
				))}
				{flags.map(([key]) => (
					<Pill key={key} size="xs" rounded="xs">
						{card(`flags.${key}`)}
					</Pill>
				))}
			</InfoCard.Section>
		</InfoCard>
	);
};
