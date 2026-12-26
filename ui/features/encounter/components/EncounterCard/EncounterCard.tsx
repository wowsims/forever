import { eventName } from '@features/encounter-planner/components/EncounterPlanner/utils/tips';
import { fractionToSeconds } from '@features/encounter-planner/model/time';
import { AreaType, Encounter as EncounterProto, type EncounterPlan, Stat, Target as TargetProto } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateAreaType, translateMobType, translateStat, translateTankIndex } from '@i18n/localization';
import { useSim } from '@sim/context/SimHostContext';
import { useDisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import { targetMobType } from '@sim/proto/target';
import { formatToNumber, formatToPercent } from '@sim/utils/format';
import { InfoCard } from '@ui-kit/InfoCard';
import { Pill } from '@ui-kit/Pill';
import { SegmentBar, type SegmentBarSegment } from '@ui-kit/SegmentBar';
import { Table, TableCell, TableHeaderCell, TableRow } from '@ui-kit/Table';
import type { ReactNode } from 'react';

import { axisTicks, executeProportions, executeWindows, fightClock, fightSpan, waveSummary, zoneNameOf } from '../../model/encounter_card';
import { TARGET_FLAGS } from '../../model/target_flags';

export interface EncounterCardProps {
	name: string;
	/** The header badge. The current encounter has no source and shows none. */
	source?: 'preset' | 'my_encounter' | 'saved';
	encounter: EncounterProto;
	zoneName?: string;
	/** Swing and Damage columns, which only matter to a tank. */
	showAttacks?: boolean;
}

interface Column {
	label: string;
	className: string;
	cell: (target: TargetProto) => ReactNode;
}

const card = (key: string, options: Record<string, unknown> = {}) => i18n.t(`settings_tab.encounter.card.${key}`, options);
const wholeNumber = (value: number) => formatToNumber(value, { maximumFractionDigits: 0, useGrouping: false });
const NUMBER = 'text-right whitespace-nowrap';
// A pill's muted label stays on the first line of a value that wraps.
const LABELLED = 'items-baseline';

const columns = (showAttacks: boolean): Array<Column> => [
	{
		label: i18n.t('settings_tab.encounter.target'),
		className: 'w-full text-left',
		cell: target => (
			<>
				<span className="font-semibold">{target.name}</span>
				{target.tankIndex >= 0 && (
					<Pill size="xs" rounded="xs" className="ml-2 align-baseline text-2xs whitespace-nowrap">
						{translateTankIndex(target.tankIndex)}
					</Pill>
				)}
			</>
		),
	},
	{ label: i18n.t('settings_tab.encounter.level'), className: NUMBER, cell: target => target.level },
	{ label: translateStat(Stat.StatArmor), className: NUMBER, cell: target => wholeNumber(target.stats[Stat.StatArmor] ?? 0) },
	...(showAttacks
		? [
				{ label: card('swing'), className: NUMBER, cell: (target: TargetProto) => card('seconds', { seconds: target.swingSpeed.toFixed(1) }) },
				{ label: card('damage'), className: NUMBER, cell: (target: TargetProto) => wholeNumber(target.minBaseDamage) },
			]
		: []),
];

const waveAdds = ({ adds, spawns, everySeconds }: ReturnType<typeof waveSummary>) => {
	if (spawns === 1) return adds;
	if (spawns === 0) return card('plan.adds_every', { adds, seconds: everySeconds });
	return card('plan.adds_repeat', { adds, spawns, seconds: everySeconds });
};

const downtimeSegments = (plan: EncounterPlan, duration: number): Array<SegmentBarSegment> =>
	plan.downtimes.flatMap((downtime, index) => {
		const start = downtime.start?.at ?? 0;
		const end = downtime.end?.at ?? 0;
		const span = fightSpan(start, end);
		if (!span) return [];
		const clock = (at: number) => fightClock(fractionToSeconds(at, duration));
		const label = (
			<>
				{card('plan.downtime')}{' '}
				<span className="text-foreground">
					{eventName(plan, { kind: 'downtime', index })} {clock(start)}–{clock(end)}
				</span>
			</>
		);
		return [{ ...span, tone: 'neutral' as const, label }];
	});

// The plan's add waves as a table, then its boss abilities by name and how many moves the player and the enemies make.
const PlanSections = ({ plan, duration }: { plan: EncounterPlan; duration: number }) => {
	const abilities = [...new Set(plan.bossAbilities.map((_, index) => eventName(plan, { kind: 'ability', index })))];
	return (
		<>
			{plan.addWaves.length > 0 && (
				<InfoCard.Section dense>
					<Table size="xs" variant="muted" dense className="tabular-nums">
						<thead>
							<TableRow>
								<TableHeaderCell className="w-full text-left align-baseline">{card('plan.wave')}</TableHeaderCell>
								<TableHeaderCell className={['align-baseline', NUMBER]}>{card('plan.adds')}</TableHeaderCell>
								<TableHeaderCell className={['align-baseline', NUMBER]}>{i18n.t('settings_tab.encounter.level')}</TableHeaderCell>
								<TableHeaderCell className={['align-baseline', NUMBER]}>{translateStat(Stat.StatArmor)}</TableHeaderCell>
							</TableRow>
						</thead>
						<tbody>
							{plan.addWaves.map((wave, index) => {
								const summary = waveSummary(wave, duration, wholeNumber);
								return (
									<TableRow key={index}>
										<TableCell className="text-left align-baseline font-semibold">{eventName(plan, { kind: 'wave', index })}</TableCell>
										<TableCell className={['align-baseline', NUMBER]}>{waveAdds(summary)}</TableCell>
										<TableCell className={['align-baseline', NUMBER]}>{summary.level}</TableCell>
										<TableCell className={['align-baseline', NUMBER]}>{summary.armor}</TableCell>
									</TableRow>
								);
							})}
						</tbody>
					</Table>
				</InfoCard.Section>
			)}
			{abilities.length + plan.moves.length + plan.enemyMoves.length > 0 && (
				<InfoCard.Section className="flex flex-wrap gap-2">
					{abilities.length > 0 && (
						<Pill size="xs" rounded="xs" className={LABELLED}>
							<span className="font-normal text-muted">{card('plan.abilities')}</span>
							{abilities.join(', ')}
						</Pill>
					)}
					{plan.moves.length > 0 && (
						<Pill size="xs" rounded="xs">
							{card('plan.moves', { count: plan.moves.length })}
						</Pill>
					)}
					{plan.enemyMoves.length > 0 && (
						<Pill size="xs" rounded="xs">
							{card('plan.enemy_moves', { count: plan.enemyMoves.length })}
						</Pill>
					)}
				</InfoCard.Section>
			)}
		</>
	);
};

export const EncounterCard = ({ name, source, encounter, zoneName, showAttacks = false }: EncounterCardProps) => {
	const { duration, targets } = encounter;
	const mobTypes = [...new Set(targets.map(targetMobType))];
	const conditions = [
		{ key: 'time_of_day', value: encounter.timeOfDay },
		{ key: 'season', value: encounter.season },
	].filter(({ value }) => value !== AreaType.AreaTypeUnknown);
	const flags = TARGET_FLAGS.filter(flag => targets.some(flag.get));
	const { proportion20, proportion35 } = executeProportions(encounter);
	const { below20, below35, window20, window35 } = executeWindows(proportion20, proportion35);
	const segments: Array<SegmentBarSegment> = [
		...(encounter.plan ? downtimeSegments(encounter.plan, duration) : []),
		...(window35 ? [{ ...window35, tone: 'warning' as const, label: formatToPercent(below35) }] : []),
		...(window20 ? [{ ...window20, tone: 'danger' as const, label: formatToPercent(below20) }] : []),
	];
	const ticks = axisTicks(duration).map(({ time, left }) => ({ left, label: fightClock(time) }));
	const tableColumns = columns(showAttacks);

	return (
		<InfoCard testId="encounter-card">
			<InfoCard.Header
				title={name}
				badge={
					source && (
						<Pill size="xs" rounded="xs" testId="encounter-card-source">
							{card(source)}
						</Pill>
					)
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
				/>
			</InfoCard.Section>
			{targets.length > 0 && (
				<InfoCard.Section dense>
					<Table size="xs" variant="muted" dense className="tabular-nums">
						<thead>
							<TableRow>
								{tableColumns.map(column => (
									<TableHeaderCell key={column.label} className={['align-baseline', column.className]}>
										{column.label}
									</TableHeaderCell>
								))}
							</TableRow>
						</thead>
						<tbody>
							{targets.map((target, index) => (
								<TableRow key={index}>
									{tableColumns.map(column => (
										<TableCell key={column.label} className={['align-baseline', column.className]}>
											{column.cell(target)}
										</TableCell>
									))}
								</TableRow>
							))}
						</tbody>
					</Table>
				</InfoCard.Section>
			)}
			{encounter.plan && <PlanSections plan={encounter.plan} duration={duration} />}
			<InfoCard.Section className="flex flex-wrap gap-2">
				<Pill size="xs" rounded="xs" className={LABELLED}>
					<span className="font-normal text-muted">{i18n.t('settings_tab.encounter.zone.label')}</span>
					{zoneName ?? i18n.t('common.none')}
				</Pill>
				{conditions.map(({ key, value }) => (
					<Pill key={key} size="xs" rounded="xs" className={LABELLED}>
						<span className="font-normal text-muted">{i18n.t(`settings_tab.encounter.${key}.label`)}</span>
						{translateAreaType(value)}
					</Pill>
				))}
				{encounter.inWater && (
					<Pill size="xs" rounded="xs">
						{i18n.t('settings_tab.encounter.in_water.label')}
					</Pill>
				)}
				{mobTypes.map(mobType => (
					<Pill key={mobType} size="xs" rounded="xs" className={LABELLED}>
						<span className="font-normal text-muted">{card('mob_type')}</span>
						{translateMobType(mobType)}
					</Pill>
				))}
				{flags.map(({ key }) => (
					<Pill key={key} size="xs" rounded="xs">
						{card(`flags.${key}`)}
					</Pill>
				))}
			</InfoCard.Section>
		</InfoCard>
	);
};

interface ConnectedEncounterCardProps extends Pick<EncounterCardProps, 'name' | 'encounter'> {
	/** True for a preset, false for a saved encounter or an entry of My encounters, which `myEncounter` tells apart. Left out for the current encounter, whose card has no badge. */
	preset?: boolean;
	/** The card of an entry of My encounters, which is no preset. */
	myEncounter?: boolean;
}

export const ConnectedEncounterCard = ({ name, preset, myEncounter, encounter }: ConnectedEncounterCardProps) => {
	const sim = useSim();
	const { threat } = useDisplayMetrics(sim);
	const source = preset === undefined ? undefined : preset ? 'preset' : myEncounter ? 'my_encounter' : 'saved';
	return <EncounterCard name={name} source={source} encounter={encounter} zoneName={zoneNameOf(sim.db, encounter)} showAttacks={threat} />;
};
