import { type Encounter as EncounterProto, InputType, Target as TargetProto } from '@generated/proto/common';
import { translateTargetInputLabel } from '@i18n/localization';
import type { Database } from '@sim/proto/database';
import { formatDurationSeconds } from '@sim/utils/format';

import { isTargetInputShown } from './target_inputs';

export interface ExecuteWindow {
	left: number;
	width: number;
}

export interface ExecuteWindows {
	below20: number;
	below35: number;
	window20: ExecuteWindow | null;
	window35: ExecuteWindow | null;
}

export interface AxisTick {
	time: number;
	left: number;
}

const MAX_MINUTE_MARKS = 5;

const round = (value: number) => Math.round(value * 100) / 100;
const percentOf = (proportion: number) => round(Math.min(Math.max(proportion, 0), 1) * 100);

export const zoneNameOf = (db: Database, proto: EncounterProto): string | undefined => db.getZone(proto.zoneId)?.name;

export const fightClock = (seconds: number): string => formatDurationSeconds(seconds, { separatorStyle: 'colon', minimumUnit: 'minutes' });

// Both windows sit at the fight's end, the 35% one before the 20% one; a window with no width is left out.
export const executeWindows = (proportion20: number, proportion35: number): ExecuteWindows => {
	const below20 = percentOf(proportion20);
	const below35 = percentOf(proportion35);
	return {
		below20,
		below35,
		window20: below20 > 0 ? { left: round(100 - below20), width: below20 } : null,
		window35: below35 > below20 ? { left: round(100 - below35), width: round(below35 - below20) } : null,
	};
};

// A minute mark within half a step of the end would overlap the duration's label, so it is left out.
export const axisTicks = (duration: number): Array<AxisTick> => {
	if (duration <= 0) return [{ time: 0, left: 0 }];
	const step = 60 * Math.max(1, Math.ceil(duration / 60 / MAX_MINUTE_MARKS));
	const times = [0];
	for (let time = step; time < duration - step / 2; time += step) times.push(time);
	times.push(duration);
	return times.map(time => ({ time, left: round((time / duration) * 100) }));
};

export const targetInputsText = (target: TargetProto): string =>
	target.targetInputs
		.filter(input => isTargetInputShown(target.targetInputs, input))
		.flatMap(input => {
			const label = translateTargetInputLabel(input.label);
			if (input.inputType === InputType.Bool) return input.boolValue ? [label] : [];
			if (input.inputType === InputType.Enum) return [[label, input.enumOptions[input.enumValue]].filter(Boolean).join(' ')];
			return [`${label} ${input.numberValue}`];
		})
		.join(' · ');
