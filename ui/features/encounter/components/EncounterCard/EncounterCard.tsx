import { Encounter as EncounterProto, Stat, Target as TargetProto } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateMobType, translateStat } from '@i18n/localization';
import { targetMobType } from '@sim/proto/target';
import { formatToNumber, formatToPercent } from '@sim/utils/format';
import { InfoCard } from '@ui-kit/InfoCard';
import { Pill } from '@ui-kit/Pill';
import { SegmentBar, type SegmentBarSegment } from '@ui-kit/SegmentBar';
import { StatTiles } from '@ui-kit/StatTiles';
import clsx from 'clsx';
import { Fragment } from 'react';

import { axisTicks, executeWindows, fightClock, targetInputsText } from '../../model/encounter_card';

export interface EncounterCardProps {
	name: string;
	source: 'preset' | 'saved';
	encounter: EncounterProto;
	zoneName?: string;
}

const CELL = clsx('p-1 text-right whitespace-nowrap');
const FLAGS = [
	['parry_haste', (target: TargetProto) => target.parryHaste],
	['crushes', (target: TargetProto) => target.canCrush],
	['bleed_immune', (target: TargetProto) => target.bleedImmune],
	['dual_wield', (target: TargetProto) => target.dualWield],
	['suppress_dodge', (target: TargetProto) => target.suppressDodge],
] as const;

const card = (key: string, options: Record<string, unknown> = {}) => i18n.t(`settings_tab.encounter.card.${key}`, options);

export const EncounterCard = ({ name, source, encounter, zoneName }: EncounterCardProps) => {
	const { duration, targets } = encounter;
	const mobTypes = [...new Set(targets.map(targetMobType))];
	const flags = FLAGS.filter(([, isOn]) => targets.some(isOn));
	const { below20, below35, window20, window35 } = executeWindows(encounter.executeProportion20, encounter.executeProportion35);
	const segments: Array<SegmentBarSegment> = [
		...(window35 ? [{ ...window35, tone: 'warning' as const }] : []),
		...(window20 ? [{ ...window20, tone: 'danger' as const }] : []),
	];
	const ticks = axisTicks(duration).map(({ time, left }) => ({ left, label: fightClock(time) }));
	const headline = [
		{ value: fightClock(duration), label: card('variation', { seconds: encounter.durationVariation }) },
		{ value: formatToPercent(below20), label: card('execute_20') },
		{ value: formatToPercent(below35), label: card('execute_35') },
		{ value: String(targets.length), label: card('targets', { count: targets.length }) },
	];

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
			<InfoCard.Section>
				<StatTiles items={headline} />
			</InfoCard.Section>
			{targets.length > 0 && (
				<InfoCard.Section dense>
					<table className="w-full border-collapse text-xs tabular-nums">
						<thead>
							<tr className="text-2xs text-muted">
								<th className="p-1 text-left font-normal">{i18n.t('settings_tab.encounter.target')}</th>
								{[card('level'), translateStat(Stat.StatArmor), card('swing'), card('tank')].map(label => (
									<th key={label} className={clsx(CELL, 'font-normal')}>
										{label}
									</th>
								))}
							</tr>
						</thead>
						<tbody>
							{targets.map((target, index) => {
								const inputs = targetInputsText(target);
								const swing = `${card('seconds', { seconds: target.swingSpeed.toFixed(1) })} · ${formatToNumber(target.minBaseDamage, { maximumFractionDigits: 0 })}`;
								return (
									<Fragment key={index}>
										<tr className="border-t border-border-muted">
											<td className="p-1 text-left">{target.name}</td>
											<td className={CELL}>{target.level}</td>
											<td className={CELL}>{formatToNumber(target.stats[Stat.StatArmor] ?? 0, { maximumFractionDigits: 0 })}</td>
											<td className={CELL}>{swing}</td>
											<td className={CELL}>{target.tankIndex >= 0 ? target.tankIndex + 1 : '—'}</td>
										</tr>
										{inputs && (
											<tr>
												<td colSpan={5} className="px-1 pb-1 text-left text-2xs text-muted">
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
			<InfoCard.Section>
				<SegmentBar
					label={card('all_targets')}
					segments={segments}
					ticks={ticks}
					legend={[
						{ tone: 'warning', label: card('below_35') },
						{ tone: 'danger', label: card('below_20') },
					]}
				/>
			</InfoCard.Section>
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
