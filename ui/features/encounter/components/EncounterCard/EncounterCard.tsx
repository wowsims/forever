import { Encounter as EncounterProto, InputType, Stat, Target as TargetProto } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateMobType, translateTargetInputLabel } from '@i18n/localization';
import { targetMobType } from '@sim/proto/target';
import { formatDurationSeconds } from '@sim/utils/format';
import { Pill } from '@ui-kit/Pill';
import clsx from 'clsx';
import { Fragment } from 'react';

import { isTargetInputShown } from '../../model/target_inputs';

export interface EncounterCardProps {
	name: string;
	source: 'preset' | 'saved';
	encounter: EncounterProto;
	zoneName?: string;
}

const SECTION = clsx('border-t border-border-muted px-4 py-2');
const CELL = clsx('p-1 text-right');
const MAX_MINUTE_MARKS = 5;
const FLAGS = [
	['parry_haste', (target: TargetProto) => target.parryHaste],
	['crushes', (target: TargetProto) => target.canCrush],
	['bleed_immune', (target: TargetProto) => target.bleedImmune],
	['dual_wield', (target: TargetProto) => target.dualWield],
	['suppress_dodge', (target: TargetProto) => target.suppressDodge],
] as const;

const card = (key: string) => i18n.t(`settings_tab.encounter.card.${key}`);
const round = (value: number) => Math.round(value * 100) / 100;
const percentOf = (proportion: number) => round(Math.min(Math.max(proportion, 0), 1) * 100);
const clock = (seconds: number) => formatDurationSeconds(seconds, { separatorStyle: 'colon', minimumUnit: 'minutes' });

const targetInputsText = (target: TargetProto) =>
	target.targetInputs
		.filter(input => isTargetInputShown(target.targetInputs, input))
		.flatMap(input => {
			const label = translateTargetInputLabel(input.label);
			if (input.inputType === InputType.Bool) return input.boolValue ? [label] : [];
			if (input.inputType === InputType.Enum) return [`${label} ${input.enumOptions[input.enumValue] ?? ''}`];
			return [`${label} ${input.numberValue}`];
		})
		.join(' · ');

// A minute mark within half a step of the end would overlap the duration's label, so it is left out.
const axisTicks = (duration: number): Array<number> => {
	if (duration <= 0) return [0];
	const step = 60 * Math.max(1, Math.ceil(duration / 60 / MAX_MINUTE_MARKS));
	const marks = [];
	for (let time = step; time < duration - step / 2; time += step) marks.push(time);
	return [0, ...marks, duration];
};

export const EncounterCard = ({ name, source, encounter, zoneName }: EncounterCardProps) => {
	const { duration, targets } = encounter;
	const firstTarget = targets[0];
	const below20 = percentOf(encounter.executeProportion20);
	const below35 = percentOf(encounter.executeProportion35);
	const ticks = axisTicks(duration);
	const headline = [
		{ value: clock(duration), label: `±${encounter.durationVariation} s` },
		{ value: `${below20}%`, label: card('execute_20') },
		{ value: `${below35}%`, label: card('execute_35') },
		{ value: String(targets.length), label: i18n.t('settings_tab.encounter.card.targets', { count: targets.length }) },
	];

	return (
		<div
			data-testid="encounter-card"
			className="w-md overflow-hidden rounded-sm border border-surface-border bg-surface-raised text-left text-foreground shadow-popup">
			<div className="flex items-baseline justify-between gap-2 px-4 py-2">
				<span className="text-sm font-semibold">{name}</span>
				<Pill size="xs" testId="encounter-card-source">
					{card(source)}
				</Pill>
			</div>
			<div
				data-testid="encounter-card-headline"
				className="grid grid-cols-4 border-t border-border-muted bg-linear-to-b from-primary/10 to-transparent px-4 py-2 text-center">
				{headline.map(({ value, label }) => (
					<div key={label} className="flex flex-col p-1 not-first:border-l not-first:border-border-muted">
						<span className="text-base font-semibold tabular-nums">{value}</span>
						<span className="text-2xs tracking-wide text-muted uppercase">{label}</span>
					</div>
				))}
			</div>
			{targets.length > 0 && (
				<div className={SECTION}>
					<table className="w-full border-collapse text-xs tabular-nums">
						<thead>
							<tr className="text-2xs text-muted">
								<th className="p-1 text-left font-normal">{card('target')}</th>
								{['level', 'armor', 'swing', 'tank'].map(key => (
									<th key={key} className={clsx(CELL, 'font-normal')}>
										{card(key)}
									</th>
								))}
							</tr>
						</thead>
						<tbody>
							{targets.map((target, index) => {
								const inputs = targetInputsText(target);
								return (
									<Fragment key={index}>
										<tr data-testid="encounter-card-target" className="border-t border-border-muted">
											<td className="p-1 text-left">{target.name}</td>
											<td className={CELL}>{target.level}</td>
											<td className={CELL}>{Math.round(target.stats[Stat.StatArmor] ?? 0)}</td>
											<td className={CELL}>{`${target.swingSpeed.toFixed(1)} s · ${Math.round(target.minBaseDamage)}`}</td>
											<td className={CELL}>{target.tankIndex >= 0 ? target.tankIndex + 1 : '—'}</td>
										</tr>
										{inputs && (
											<tr>
												<td colSpan={5} data-testid="encounter-card-target-inputs" className="px-1 pb-1 text-left text-2xs text-muted">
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
					<div className="relative h-4 rounded-xs bg-surface">
						{below35 > below20 && (
							<div
								data-testid="encounter-card-window-35"
								className="absolute inset-y-0 rounded-xs bg-warning/75"
								style={{ left: `${round(100 - below35)}%`, width: `${round(below35 - below20)}%` }}
							/>
						)}
						{below20 > 0 && (
							<div
								data-testid="encounter-card-window-20"
								className="absolute inset-y-0 rounded-xs bg-danger/85"
								style={{ left: `${round(100 - below20)}%`, width: `${below20}%` }}
							/>
						)}
					</div>
					<span />
					<div className="relative h-4 tabular-nums">
						{ticks.map((time, index) => (
							<span
								key={time}
								className={clsx('absolute top-0', index > 0 && (index === ticks.length - 1 ? '-translate-x-full' : '-translate-x-1/2'))}
								style={{ left: `${duration > 0 ? round((time / duration) * 100) : 0}%` }}>
								{clock(time)}
							</span>
						))}
					</div>
				</div>
				<div className="mt-1 flex flex-wrap gap-x-4 gap-y-1 text-2xs text-muted">
					<span className="flex items-center gap-1">
						<span className="inline-block size-2 rounded-xs bg-warning/75" />
						{card('below_35')}
					</span>
					<span className="flex items-center gap-1">
						<span className="inline-block size-2 rounded-xs bg-danger/85" />
						{card('below_20')}
					</span>
				</div>
			</div>
			<div className={clsx(SECTION, 'flex flex-wrap gap-2')}>
				<Pill size="xs" testId="encounter-card-chip">
					<span className="font-normal text-muted">{card('zone')}</span>
					{zoneName ?? i18n.t('common.none')}
				</Pill>
				{firstTarget && (
					<Pill size="xs" testId="encounter-card-chip">
						{translateMobType(targetMobType(firstTarget))}
					</Pill>
				)}
				{firstTarget &&
					FLAGS.filter(([, isOn]) => isOn(firstTarget)).map(([key]) => (
						<Pill key={key} size="xs" testId="encounter-card-chip">
							{card(`flags.${key}`)}
						</Pill>
					))}
			</div>
		</div>
	);
};
