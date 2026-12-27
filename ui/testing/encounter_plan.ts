import { addEvent, defaultEvent, getEvent, type PlanEvent, type PlanEventKind, type PlanEventRef } from '@features/encounter-planner/model/lanes';
import { EncounterPlan, type PlanMove, Stat } from '@generated/proto/common';

const DEFAULT_WIDTH = 0.1;

const place = (event: PlanEvent, at: number) => {
	if ('healthPercent' in event) event.at = at;
	else if ('spawn' in event) event.spawn!.at = at;
	else if ('start' in event) {
		event.start!.at = at;
		event.end!.at = at + DEFAULT_WIDTH;
	} else (event as PlanMove).at!.at = at;
};

export const eventAt = <K extends PlanEventKind>(kind: K, at: number): PlanEvent<K> => {
	const event = defaultEvent(kind);
	place(event, at);
	return event;
};

export const addEventAt = (plan: EncounterPlan, kind: PlanEventKind, at: number): PlanEventRef => {
	const ref = addEvent(plan, kind);
	place(getEvent(plan, ref)!, at);
	return ref;
};

export const downtimeAt = (start: number, end: number, targetIndex = 0): PlanEvent<'downtime'> => ({
	...eventAt('downtime', start),
	end: { at: end, jitter: 0 },
	targetIndex,
});

/** A plan of boss health keyframes alone, each a time and its percent. */
export const bossHealthPlan = (...points: Array<[at: number, healthPercent: number]>): EncounterPlan =>
	EncounterPlan.create({ bossHealth: points.map(([at, healthPercent]) => ({ ...eventAt('bossHealth', at), healthPercent })) });

/** A target from the database carries a value for every stat. */
export const fullStats = (): Array<number> => Array.from({ length: Math.max(...Object.values(Stat).filter(value => typeof value === 'number')) + 1 }, () => 0);
