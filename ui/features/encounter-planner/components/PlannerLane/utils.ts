import type {
	AddWave,
	EncounterPlan,
	HealthKeyframe,
	PlanBossAbility,
	PlanDamageAmp,
	PlanDowntime,
	PlanEnemyMove,
	PlanMove,
	PlanTankSwap,
} from '@generated/proto/common';
import { PlanBossAbility_Kind, PlanTime } from '@generated/proto/common';
import type { AxisDragMode } from '@ui-kit/hooks/usePointerAxisDrag';

import type { HealthSegment, PlanEventKind, PlanEventRef, PlanLaneKind } from '../../model/lanes';
import {
	enemyMoveOrigin,
	eventsOf,
	eventWindow,
	firesAtInstants,
	getEvent,
	healthSegments,
	isBossCastArea,
	isEnvironmentArea,
	LANE_EVENT_KINDS,
	moveRunSeconds,
	moveSeconds,
	occurrences,
} from '../../model/lanes';
import type { TimeWindow } from '../../model/time';
import { clamp, fractionToSeconds, secondsToFraction } from '../../model/time';
import { editEvent, plannerText } from '../EncounterPlanner/utils/configs';
import { formatPercent } from '../EncounterPlanner/utils/tips';

export const LANE_CLASSES = 'flex min-w-full border-b border-gray-700';
const LANE_LABEL_BASE =
	'sticky left-0 z-3 box-border flex w-(--label-w) shrink-0 grow-0 basis-(--label-w) flex-col gap-1 border-r border-gray-700 bg-background';
export const LANE_LABEL_CLASSES = `${LANE_LABEL_BASE} justify-center px-2 py-1`;
// A target's row opens with its name across the whole label column, flush with the row's top, as a row heading.
export const TARGET_LABEL_CLASSES = `${LANE_LABEL_BASE} pb-1`;
export const LANE_GRID_CLASSES = 'relative grid shrink-0 grow basis-planner-total auto-rows-(--planner-lane-height) grid-cols-1';

export const refKey = (ref: PlanEventRef): string => `${ref.kind}:${ref.index}`;

const MAX_OCCURRENCES = 500;

export interface LaneEvent {
	ref: PlanEventRef;
	window: TimeWindow;
	jitter: { start: number; end: number };
	/** Every occurrence after the first, which the lane draws as ghosts. */
	repeats: ReadonlyArray<TimeWindow>;
	/** A pulse's tick interval in seconds, which its bar and ghosts draw as faded lines. It is 0 for every other event. */
	tickSeconds: number;
	/** A boss pulse's cast time in seconds, after which its first tick lands. It is 0 for every other event. */
	castSeconds: number;
	row: number;
	/** The window may run past the fight's end, as a wave's lifetime, a move's or an enemy's walk and an instant's bar do. */
	openEnd: boolean;
	/** The earliest start a drag gives: the first spawn for the move of a wave's adds, else the pull. */
	earliest: number;
	/** A spell hit, a strike, an area hit or an enemy move at run speed, whose width is only drawn: a drag moves its start alone. */
	fixedWidth: boolean;
	/** The seconds an edge drag leaves the bar at least: a move's run out and back. The other events keep the bar's own minimum. */
	minSeconds?: number;
	/** The start edge is the implied 0 s point of the boss health curve, which no drag moves. */
	startFixed: boolean;
}

const jitterOf = (plan: EncounterPlan, ref: PlanEventRef): { start: number; end: number } => {
	const event = getEvent(plan, ref);
	switch (ref.kind) {
		case 'bossHealth':
			return { start: 0, end: 0 };
		case 'move': {
			const jitter = (event as PlanMove).at?.jitter ?? 0;
			return { start: jitter, end: jitter };
		}
		case 'enemyMove': {
			// The adds move that long after a spawn that has a jitter of its own.
			const move = event as PlanEnemyMove;
			const jitter = (move.at?.jitter ?? 0) + ((move.wave && plan.addWaves[move.index]?.spawn?.jitter) || 0);
			return { start: jitter, end: jitter };
		}
		case 'ability': {
			const ability = event as PlanBossAbility;
			const start = ability.start?.jitter ?? 0;
			return { start, end: firesAtInstants(ability) ? start : (ability.end?.jitter ?? 0) };
		}
		case 'wave': {
			const wave = event as AddWave;
			const jitter = wave.spawn?.jitter ?? 0;
			return { start: jitter, end: jitter + wave.lifetimeJitter };
		}
		default: {
			const timed = event as PlanDowntime | PlanTankSwap | PlanDamageAmp | PlanBossAbility;
			return { start: timed.start?.jitter ?? 0, end: timed.end?.jitter ?? 0 };
		}
	}
};

// Greedy interval packing over windows sorted by start: each one takes the first row whose last window ended before it.
// Points at the same instant land on separate rows.
const packRows = (extents: ReadonlyArray<TimeWindow>): Array<number> => {
	const order = extents.map((_, index) => index).sort((a, b) => extents[a].start - extents[b].start);
	const rowEnds: Array<number> = [];
	const rows = new Array<number>(extents.length);
	for (const index of order) {
		const { start, end } = extents[index];
		let row = rowEnds.findIndex(rowEnd => rowEnd < start);
		if (row < 0) row = rowEnds.length;
		rowEnds[row] = end;
		rows[index] = row;
	}
	return rows;
};

// The seconds a spell hit's, a strike's or an area hit's bar and each of its ghosts are drawn wide, enough for a short
// name at the fit-to-width zoom of a three-minute fight. An enemy move at run speed takes them too, since how long it
// lasts depends on where the player stands.
const INSTANT_SECONDS = 10;

// The window an event covers on the axis. A boss health keyframe covers the segment that ends at it. A move covers
// the run out, the stay and the run back. An enemy move covers the seconds it is given.
// A spell hit, a strike, an area hit or an enemy move with none covers INSTANT_SECONDS.
const windowOf = (plan: EncounterPlan, ref: PlanEventRef, baseSeconds: number): TimeWindow => {
	if (ref.kind === 'bossHealth') {
		const segment = healthSegments(plan).find(found => found.index === ref.index);
		return { start: segment?.start ?? 0, end: segment?.end ?? 0 };
	}
	const found = eventWindow(plan, ref);
	if (!found) return { start: 0, end: 0 };
	if (!('at' in found)) return found;
	if (ref.kind === 'move') return { start: found.at, end: found.at + secondsToFraction(moveSeconds(getEvent(plan, ref) as PlanMove), baseSeconds) };
	if (ref.kind === 'ability' || ref.kind === 'enemyMove') {
		const seconds = ref.kind === 'enemyMove' ? (getEvent(plan, ref) as PlanEnemyMove).seconds : 0;
		return { start: found.at, end: found.at + secondsToFraction(seconds > 0 ? seconds : INSTANT_SECONDS, baseSeconds) };
	}
	return { start: found.at, end: found.at };
};

// Whether a downtime, a tank swap or an ability sits on one target's row: its own, and on the first target every one
// that names no target of the `count` the encounter has, which validation flags.
const onTargetRow = (plan: EncounterPlan, ref: PlanEventRef, target: { index: number; count: number }): boolean => {
	const named = (getEvent(plan, ref) as PlanDowntime | PlanTankSwap | PlanBossAbility).targetIndex;
	return named === target.index || (target.index === 0 && (named < 0 || named >= target.count));
};

// Whether the event belongs in the lane: an Environment pulse or area hit in the 'abilities' lane, and every other
// ability on its target's row.
const inLane = (plan: EncounterPlan, lane: PlanLaneKind, ref: PlanEventRef): boolean =>
	ref.kind !== 'ability' || isEnvironmentArea(getEvent(plan, ref) as PlanBossAbility) === (lane === 'abilities');

// The event kinds a row can add. The boss health shapes the first target alone.
export const rowKinds = (lane: PlanLaneKind, targetIndex?: number): ReadonlyArray<PlanEventKind> =>
	targetIndex ? LANE_EVENT_KINDS[lane].filter(kind => kind !== 'bossHealth') : LANE_EVENT_KINDS[lane];

// The lane's events in time order, each with the row that keeps it clear of the others, its repeats and jitter included.
// The boss health segments share the lane's first row, which no other event takes. With a target, the 'boss' lane holds
// only that target's row. `target` means nothing in the other lanes.
export const laneEvents = (plan: EncounterPlan, lane: PlanLaneKind, baseSeconds: number, target?: { index: number; count: number }): Array<LaneEvent> => {
	const segments = healthSegments(plan);
	const events = rowKinds(lane, target?.index).flatMap(kind =>
		eventsOf(plan, kind).flatMap((_, index) => {
			const ref: PlanEventRef = { kind, index };
			if (!inLane(plan, lane, ref)) return [];
			if (target && kind !== 'bossHealth' && !onTargetRow(plan, ref, target)) return [];
			const window = windowOf(plan, ref, baseSeconds);
			const all = occurrences(plan, ref, MAX_OCCURRENCES);
			const ability = kind === 'ability' ? (getEvent(plan, ref) as PlanBossAbility) : undefined;
			const enemyMove = kind === 'enemyMove' ? (getEvent(plan, ref) as PlanEnemyMove) : undefined;
			const instants = !!ability && firesAtInstants(ability);
			const pulse = ability?.kind === PlanBossAbility_Kind.Pulse;
			// A boss pulse ticks from its cast's end, and not at all when the cast outlasts the window.
			const castSeconds = pulse && isBossCastArea(ability) ? Math.max(ability.castTime, 0) : 0;
			const ticks = pulse && castSeconds < fractionToSeconds(window.end - window.start, baseSeconds);
			return [
				{
					ref,
					window,
					jitter: jitterOf(plan, ref),
					repeats: all.slice(1).map(repeat => ({ start: repeat.start, end: repeat.start + window.end - window.start })),
					tickSeconds: ticks ? ability.tickInterval : 0,
					castSeconds: ticks ? castSeconds : 0,
					row: 0,
					openEnd: kind === 'wave' || kind === 'move' || kind === 'enemyMove' || instants,
					earliest: enemyMove ? enemyMoveOrigin(plan, enemyMove) : 0,
					fixedWidth: instants || (!!enemyMove && enemyMove.seconds <= 0),
					minSeconds: kind === 'move' ? moveRunSeconds(getEvent(plan, ref) as PlanMove) : undefined,
					startFixed: kind === 'bossHealth' && segments.find(segment => segment.index === index)?.previous === undefined,
				},
			];
		}),
	);
	const packed = events.filter(event => event.ref.kind !== 'bossHealth');
	const rows = packRows(
		packed.map(event => ({
			start: event.window.start - event.jitter.start,
			end: Math.max(event.window.end, ...event.repeats.map(repeat => repeat.end)) + event.jitter.end,
		})),
	);
	const offset = events.length > packed.length ? 1 : 0;
	packed.forEach((event, index) => (event.row = rows[index] + offset));
	return events.sort((a, b) => a.window.start - b.window.start || a.row - b.row);
};

// The seconds each ghost's label may take: up to the next ghost's start, which draws over it, and the fight's end, where
// the lane stops. A ghost that starts under the event's own bar gets none.
export const repeatLabelSeconds = (event: LaneEvent, baseSeconds: number): Array<number> =>
	event.repeats.map((repeat, index) =>
		repeat.start < event.window.end ? 0 : fractionToSeconds(Math.min(repeat.end, event.repeats[index + 1]?.start ?? 1) - repeat.start, baseSeconds),
	);

const EPSILON = 1e-9;

// Both edges of a boss health segment stay between its neighbours in time.
const boundedStart = (segments: ReadonlyArray<HealthSegment>, position: number, at: number) =>
	clamp(at, segments[position - 1]?.start ?? 0, segments[position].end);
const boundedEnd = (segments: ReadonlyArray<HealthSegment>, position: number, at: number) =>
	clamp(at, segments[position].start, segments[position + 1]?.end ?? 1);

// A drag on a boss health segment moves the keyframe at its end, and its start handle moves the keyframe before it, the
// boundary they share.
const withHealthWindow = (plan: EncounterPlan, ref: PlanEventRef, window: TimeWindow): EncounterPlan => {
	const segments = healthSegments(plan);
	const position = segments.findIndex(segment => segment.index === ref.index);
	const segment = segments[position];
	if (!segment) return editEvent(plan, ref, () => {});
	if (Math.abs(window.end - segment.end) > EPSILON) {
		const at = boundedEnd(segments, position, window.end);
		return editEvent(plan, ref, event => ((event as HealthKeyframe).at = at));
	}
	if (segment.previous === undefined || Math.abs(window.start - segment.start) <= EPSILON) return editEvent(plan, ref, () => {});
	const at = boundedStart(segments, position, window.start);
	return editEvent(plan, { kind: 'bossHealth', index: segment.previous }, event => ((event as HealthKeyframe).at = at));
};

// The window a boss health edit stores: the keyframe at the segment's end between its neighbours, or the one before the segment.
export const adjustHealth =
	(segments: ReadonlyArray<HealthSegment>, ref: PlanEventRef) =>
	(next: TimeWindow, mode: AxisDragMode, from: TimeWindow): TimeWindow => {
		const position = segments.findIndex(found => found.index === ref.index);
		const segment = segments[position];
		if (!segment) return from;
		if (mode === 'start') return segment.previous === undefined ? from : { start: boundedStart(segments, position, next.start), end: from.end };
		return { start: from.start, end: boundedEnd(segments, position, next.end) };
	};

export const healthLabel = (plan: EncounterPlan, segments: ReadonlyArray<HealthSegment>, ref: PlanEventRef): string => {
	const segment = segments.find(found => found.index === ref.index);
	const [from, to] = [segment?.fromPercent ?? 100, segment?.toPercent ?? 100];
	const curve =
		from === to
			? plannerText('health_hold', { percent: formatPercent(from) })
			: plannerText('health_label', { from: formatPercent(from), to: formatPercent(to) });
	const named = getEvent(plan, ref)?.name;
	return named ? `${named}: ${curve}` : curve;
};

// A segment dragged by its end, or its start handle, moves the edge it shares with its neighbour, which follows it.
export const followed = (segments: ReadonlyArray<HealthSegment>, dragging: { index: number; window: TimeWindow } | null, event: LaneEvent): TimeWindow => {
	if (event.ref.kind !== 'bossHealth' || !dragging) return event.window;
	const dragged = segments.find(found => found.index === dragging.index);
	const mine = segments.find(found => found.index === event.ref.index);
	if (!dragged || !mine || dragged === mine) return event.window;
	if (mine.previous === dragged.index) return { start: dragging.window.end, end: event.window.end };
	if (dragged.previous === mine.index) return { start: event.window.start, end: dragging.window.start };
	return event.window;
};

export const isHold = (segments: ReadonlyArray<HealthSegment>, ref: PlanEventRef): boolean => {
	const segment = ref.kind === 'bossHealth' ? segments.find(found => found.index === ref.index) : undefined;
	return !!segment && segment.fromPercent === segment.toPercent;
};

export const withWindow = (plan: EncounterPlan, ref: PlanEventRef, window: TimeWindow, baseSeconds: number): EncounterPlan => {
	if (ref.kind === 'bossHealth') return withHealthWindow(plan, ref, window);
	return editEvent(plan, ref, event => {
		switch (ref.kind) {
			case 'move': {
				const move = event as PlanMove;
				(move.at ??= PlanTime.create()).at = window.start;
				const seconds = (window.end - window.start) * baseSeconds;
				// To the millisecond, so a bar dragged down to the run out and back stays out for 0 s.
				if (Math.abs(seconds - moveSeconds(move)) > EPSILON) move.seconds = Math.max(0, Math.round((seconds - moveRunSeconds(move)) * 1000) / 1000);
				return;
			}
			case 'enemyMove': {
				const move = event as PlanEnemyMove;
				(move.at ??= PlanTime.create()).at = window.start - enemyMoveOrigin(plan, move);
				const seconds = (window.end - window.start) * baseSeconds;
				if (move.seconds > 0 && Math.abs(seconds - move.seconds) > EPSILON) move.seconds = seconds;
				return;
			}
			case 'wave': {
				const wave = event as AddWave;
				(wave.spawn ??= PlanTime.create()).at = window.start;
				wave.lifetime = window.end - window.start;
				return;
			}
			default: {
				const timed = event as PlanDowntime | PlanTankSwap | PlanDamageAmp | PlanBossAbility;
				(timed.start ??= PlanTime.create()).at = window.start;
				// A spell hit's, a strike's or an area hit's width is only drawn, so its end stays as stored.
				if (ref.kind !== 'ability' || !firesAtInstants(timed as PlanBossAbility)) (timed.end ??= PlanTime.create()).at = window.end;
			}
		}
	});
};
