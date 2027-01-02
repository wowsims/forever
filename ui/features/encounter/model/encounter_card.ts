import { healthCrossing } from '@features/encounter-planner/model/lanes';
import { fractionToSeconds } from '@features/encounter-planner/model/time';
import { type AddWave, type Encounter as EncounterProto, Stat, type Target as TargetProto } from '@generated/proto/common';
import i18n from '@i18n/config';
import type { Database } from '@sim/proto/database';
import { formatDurationSeconds } from '@sim/utils/format';
import { clamp } from '@sim/utils/math';

const MAX_MINUTE_MARKS = 5;
const SUMMARY_NAMES = 3;

const round = (value: number) => Math.round(value * 100) / 100;
const percentOf = (proportion: number) => round(clamp(proportion, 0, 1) * 100);

export const zoneNameOf = (db: Database, proto: EncounterProto): string | undefined => db.getZone(proto.zoneId)?.name;

export const fightClock = (seconds: number): string => formatDurationSeconds(seconds, { separatorStyle: 'colon', minimumUnit: 'minutes' });

// Both windows sit at the fight's end, the 35% one before the 20% one. A window with no width is left out.
export const executeWindows = (proportion20: number, proportion35: number) => {
	const below20 = percentOf(proportion20);
	const below35 = percentOf(proportion35);
	return {
		below20,
		below35,
		window20: below20 > 0 ? { left: round(100 - below20), width: below20 } : null,
		window35: below35 > below20 ? { left: round(100 - below35), width: round(below35 - below20) } : null,
	};
};

// A span between two fractions of the fight, kept inside the fight. A span with no width is left out.
export const fightSpan = (start: number, end: number) => {
	const left = percentOf(start);
	const width = round(percentOf(end) - left);
	return width > 0 ? { left, width } : null;
};

// The proportions of the fight at or below 20% and 35% health. A plan with boss health keyframes sets them from its
// curve, which the sim reads in place of the encounter's fields.
export const executeProportions = ({ plan, executeProportion20, executeProportion35 }: EncounterProto) => {
	if (!plan?.bossHealth.length) return { proportion20: executeProportion20, proportion35: executeProportion35 };
	const below = (percent: number) => 1 - (healthCrossing(plan, percent) ?? 1);
	return { proportion20: below(20), proportion35: below(35) };
};

// The lowest and highest value, as one number when they are the same. Empty without a value.
const valueRange = (values: ReadonlyArray<number>, format: (value: number) => string) => {
	if (values.length === 0) return '';
	const low = Math.min(...values);
	const high = Math.max(...values);
	return low === high ? format(low) : `${format(low)}–${format(high)}`;
};

// A wave's adds each spawn, its spawns and the seconds between them, and the adds' level and armor. A repeat
// count of 0 spawns until the fight ends, which `spawns` gives as 0.
export const waveSummary = (wave: AddWave, duration: number, formatArmor: (armor: number) => string) => {
	const interval = wave.repeat?.interval ?? 0;
	const count = wave.repeat?.count ?? 0;
	return {
		adds: wave.adds.length,
		spawns: interval > 0 ? (count > 0 ? count + 1 : 0) : 1,
		everySeconds: Number(fractionToSeconds(interval, duration).toFixed(1)),
		level: valueRange(
			wave.adds.map(add => add.level),
			String,
		),
		armor: valueRange(
			wave.adds.map(add => add.stats[Stat.StatArmor] ?? 0),
			formatArmor,
		),
	};
};

// A minute mark within half a step of the end would overlap the duration's label, so it is left out.
export const axisTicks = (duration: number) => {
	if (duration <= 0) return [{ time: 0, left: 0 }];
	const step = 60 * Math.max(1, Math.ceil(duration / 60 / MAX_MINUTE_MARKS));
	const times = [0];
	for (let time = step; time < duration - step / 2; time += step) times.push(time);
	times.push(duration);
	return times.map(time => ({ time, left: round((time / duration) * 100) }));
};

// Past the first names the rest are counted, so the line stays short on a phone.
export const targetsSummaryText = (targets: ReadonlyArray<TargetProto>): string => {
	const names = targets.slice(0, SUMMARY_NAMES).map(target => target.name);
	const more = targets.length - names.length;
	return [i18n.t('settings_tab.encounter.summary_targets', { count: targets.length }), ...names, ...(more > 0 ? [`+${more}`] : [])].join(' · ');
};
