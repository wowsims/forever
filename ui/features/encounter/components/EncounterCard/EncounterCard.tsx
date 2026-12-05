import { Encounter as EncounterProto, Stat, Target as TargetProto } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateMobType } from '@i18n/localization';
import { targetMobType } from '@sim/proto/target';
import { formatToNumber, formatToPercent } from '@sim/utils/format';
import { InfoCard } from '@ui-kit/InfoCard';
import { Pill } from '@ui-kit/Pill';
import { SegmentBar, type SegmentBarLegendEntry, type SegmentBarSegment } from '@ui-kit/SegmentBar';

import { axisTicks, executeWindows, fightClock, targetInputsText } from '../../model/encounter_card';

export interface EncounterCardProps {
	name: string;
	source: 'preset' | 'saved';
	encounter: EncounterProto;
	zoneName?: string;
}

const FLAGS = [
	['parry_haste', (target: TargetProto) => target.parryHaste],
	['crushes', (target: TargetProto) => target.canCrush],
	['bleed_immune', (target: TargetProto) => target.bleedImmune],
	['dual_wield', (target: TargetProto) => target.dualWield],
	['suppress_dodge', (target: TargetProto) => target.suppressDodge],
] as const;

const card = (key: string, options: Record<string, unknown> = {}) => i18n.t(`settings_tab.encounter.card.${key}`, options);
const wholeNumber = (value: number) => formatToNumber(value, { maximumFractionDigits: 0 });

const targetStatsText = (target: TargetProto) =>
	[
		target.level,
		card('armor', { value: wholeNumber(target.stats[Stat.StatArmor] ?? 0) }),
		card('seconds', { seconds: target.swingSpeed.toFixed(1) }),
		wholeNumber(target.minBaseDamage),
	].join(' · ');

export const EncounterCard = ({ name, source, encounter, zoneName }: EncounterCardProps) => {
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
	const facts = [
		`${i18n.t('settings_tab.encounter.zone.label')} ${zoneName ?? i18n.t('common.none')}`,
		...(mobTypes.length > 0 ? [`${card('mob_type')} ${mobTypes.map(translateMobType).join(', ')}`] : []),
		...flags.map(([key]) => card(`flags.${key}`)),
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
				<InfoCard.Section>
					<div className="flex flex-col gap-2 text-xs">
						{targets.map((target, index) => {
							const inputs = targetInputsText(target);
							return (
								<div key={index} className="flex items-baseline gap-2">
									<Pill size="xs" rounded="xs" className="min-w-4 shrink-0 justify-center tabular-nums">
										{target.tankIndex >= 0 ? target.tankIndex + 1 : '—'}
									</Pill>
									<div className="min-w-0 flex-1">
										<div className="flex flex-wrap items-baseline justify-between gap-x-2">
											<span className="min-w-0 font-semibold wrap-break-word">{target.name}</span>
											<span className="ml-auto text-2xs text-muted tabular-nums">{targetStatsText(target)}</span>
										</div>
										{inputs && <div className="text-2xs text-muted">{inputs}</div>}
									</div>
								</div>
							);
						})}
					</div>
				</InfoCard.Section>
			)}
			<InfoCard.Section className="text-2xs text-muted">{facts.join(' · ')}</InfoCard.Section>
		</InfoCard>
	);
};
