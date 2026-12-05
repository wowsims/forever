import { Encounter as EncounterProto, Stat, Target as TargetProto } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateMobType, translateStat } from '@i18n/localization';
import { targetMobType } from '@sim/proto/target';
import { formatToNumber, formatToPercent } from '@sim/utils/format';
import { Pill } from '@ui-kit/Pill';
import clsx from 'clsx';
import { Fragment } from 'react';

import { axisTicks, executeWindows, fightClock, targetInputsText } from '../../model/encounter_card';

export interface EncounterCardProps {
	name: string;
	source: 'preset' | 'saved';
	encounter: EncounterProto;
	zoneName?: string;
}

const SECTION = clsx('border-t border-border-muted px-2 py-2');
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
	const ticks = axisTicks(duration);
	const headline = [
		{ value: fightClock(duration), label: card('variation', { seconds: encounter.durationVariation }) },
		{ value: formatToPercent(below20), label: card('execute_20') },
		{ value: formatToPercent(below35), label: card('execute_35') },
		{ value: String(targets.length), label: card('targets', { count: targets.length }) },
	];

	return (
		<div data-testid="encounter-card" className="w-md max-w-tooltip-sm overflow-hidden text-left text-foreground">
			<div className="flex items-baseline justify-between gap-2 px-2 py-2">
				<span className="text-sm font-semibold">{name}</span>
				<Pill size="xs" rounded="xs" testId="encounter-card-source">
					{card(source)}
				</Pill>
			</div>
			<div className="grid grid-cols-4 border-t border-border-muted px-2 py-2 text-center">
				{headline.map(({ value, label }) => (
					<div key={label} className="flex flex-col p-1 not-first:border-l not-first:border-border-muted">
						<span className="text-base font-semibold tabular-nums">{value}</span>
						<span className="text-2xs tracking-wide text-muted uppercase">{label}</span>
					</div>
				))}
			</div>
			{targets.length > 0 && (
				<div className="border-t border-border-muted p-1">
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
				</div>
			)}
			<div className={SECTION}>
				<div className="grid grid-cols-label-value items-center gap-x-2 gap-y-1 text-2xs text-muted">
					<span>{card('all_targets')}</span>
					<div className="relative h-4 bg-surface">
						{window35 && <div className="absolute inset-y-0 bg-warning/75" style={{ left: `${window35.left}%`, width: `${window35.width}%` }} />}
						{window20 && <div className="absolute inset-y-0 bg-danger/85" style={{ left: `${window20.left}%`, width: `${window20.width}%` }} />}
					</div>
					<span />
					<div className="relative h-4 tabular-nums">
						{ticks.map(({ time, left }, index) => (
							<span
								key={time}
								className={clsx('absolute top-0', index > 0 && (index === ticks.length - 1 ? '-translate-x-full' : '-translate-x-1/2'))}
								style={{ left: `${left}%` }}>
								{fightClock(time)}
							</span>
						))}
					</div>
				</div>
				<div className="mt-1 flex flex-wrap gap-x-4 gap-y-1 text-2xs text-muted">
					<span className="flex items-center gap-1">
						<span className="inline-block size-2 bg-warning/75" />
						{card('below_35')}
					</span>
					<span className="flex items-center gap-1">
						<span className="inline-block size-2 bg-danger/85" />
						{card('below_20')}
					</span>
				</div>
			</div>
			<div className={clsx(SECTION, 'flex flex-wrap gap-2')}>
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
			</div>
		</div>
	);
};
