import { OtherAction } from '@generated/proto/common';
import type { ActionId } from '@sim/proto/action_id';
import type { CastLog, CombatLog } from '@sim/proto/combat_log';
import { isDamage, isMovement } from '@sim/proto/combat_log';
import { MAX_MELEE_RANGE, MIN_RANGED_RANGE } from '@sim/proto/sim_tables_auto_gen';

/** One stretch of a walk, in seconds from the pull and in yards from the unit's target. */
export interface Leg {
	readonly start: number;
	readonly end: number;
	readonly from: number;
	readonly to: number;
}

export interface MovementTrack {
	readonly name: string;
	readonly isPet: boolean;
	/** Where the unit stands before its first leg. */
	readonly startYards: number;
	/** In time order. Each ends at or before the next one starts. */
	readonly legs: ReadonlyArray<Leg>;
}

/** One of the player's casts: when it began, when it went off or was cancelled, and the spell it shows. */
export interface MovementCast {
	readonly actionId: ActionId;
	readonly start: number;
	readonly end: number;
	/** Seconds the cast takes to go off, a hardcast's or Auto Shot's windup, or 0 for an instant. */
	readonly castTime: number;
	/** It went off at `end`, and a cancelled cast stopped there instead. */
	readonly completed: boolean;
}

export interface MovementRun {
	/** The first line of the run, in seconds from the pull: the prepull's start, or 0 without one. */
	readonly start: number;
	/** The end of the fight. */
	readonly end: number;
	/** The player's track first, then each pet that walked. */
	readonly tracks: ReadonlyArray<MovementTrack>;
	/** The distance a view has to fit: the farthest any unit or add stands or an add walks in from, and at least the ranged breakpoint. */
	readonly reach: number;
	/** The player's ranged weapon fires only from MIN_RANGED_RANGE out, so the yards between the breakpoints are a dead zone. */
	readonly deadZone: boolean;
	/** The player's casts but its walks, in the order they began. */
	readonly casts: ReadonlyArray<MovementCast>;
	/** The stretches the player walks, each walk in place included, which leaves its distance flat. */
	readonly walks: ReadonlyArray<TimeSpan>;
	/** One for each target in the fight at some point, in target order. */
	readonly lanes: ReadonlyArray<TargetLane>;
	/** The target the player attacks over each stretch, in time order. */
	readonly playerTargets: ReadonlyArray<PlayerTarget>;
}

export interface TimeSpan {
	readonly start: number;
	readonly end: number;
}

/** Walking in: spawned but out of melee reach. Down: in a downtime of the plan. */
export type LaneState = 'walking_in' | 'up' | 'down';

export interface LaneSpan extends TimeSpan {
	readonly state: LaneState;
	/** On a span walking in, the seconds the walk-in takes from the span's start, which a death can cut short. */
	readonly walkIn: number;
}

export interface TargetLane {
	/** The target's index, one less than the N of the log's Target N. */
	readonly index: number;
	readonly name: string;
	/** The yards the target stands from the player wherever the player walks, or 0 for a target at the player's own distance. */
	readonly standsAt: number;
	/** In time order. The gaps between them are where the target is not in the fight: not yet spawned, dead or despawned. */
	readonly spans: ReadonlyArray<LaneSpan>;
}

export interface PlayerTarget extends TimeSpan {
	/** The target's index, as in the lanes. */
	readonly index: number;
}

export interface MovementTarget {
	readonly index: number;
	readonly name: string;
	/** In the fight from the start: an encounter target that does not start disabled. */
	readonly upAtStart: boolean;
	/** Its own yards from the player, 0 at the player's own distance. An add's spawn line states an add's. */
	readonly standsAt: number;
	readonly logs: ReadonlyArray<CombatLog>;
}

export interface MovementUnit {
	readonly name: string;
	readonly logs: ReadonlyArray<CombatLog>;
}

export interface MovementPlayer extends MovementUnit {
	readonly castLogs: ReadonlyArray<CastLog>;
	readonly pets: ReadonlyArray<MovementUnit>;
}

export interface MovementRunParams {
	player: MovementPlayer;
	/** Where the player stands until its first walk, and all run when it never walks. */
	playerStartYards: number;
	/** Every line of the run, which says where the prepull starts. */
	logs: ReadonlyArray<CombatLog>;
	/** Seconds from the pull to the end of the fight. */
	duration: number;
	/** The player's ranged weapon fires only from MIN_RANGED_RANGE out. */
	deadZone: boolean;
	/** The encounter's targets and every add slot of its plan's waves. */
	targets: ReadonlyArray<MovementTarget>;
}

function legsOf(logs: ReadonlyArray<CombatLog>): Array<Leg> {
	const legs: Array<Leg> = [];
	for (const log of logs) {
		if (!isMovement(log)) continue;
		const previous = legs[legs.length - 1];
		// A line that lands while the walk before it is under way ends that walk where the line starts.
		if (previous && previous.end > log.timestamp) legs[legs.length - 1] = { ...previous, end: log.timestamp, to: log.fromYards };
		legs.push({ start: log.timestamp, end: log.timestamp + log.duration, from: log.fromYards, to: log.toYards });
	}
	return legs;
}

// The stretches the legs walk, with legs that follow on without a pause joined into one.
function walksOf(legs: ReadonlyArray<Leg>): Array<TimeSpan> {
	const walks: Array<TimeSpan> = [];
	for (const leg of legs) {
		if (leg.end <= leg.start) continue;
		const previous = walks[walks.length - 1];
		if (previous && previous.end >= leg.start) walks[walks.length - 1] = { start: previous.start, end: Math.max(previous.end, leg.end) };
		else walks.push({ start: leg.start, end: leg.end });
	}
	return walks;
}

// The lines a target logs as the plan, an encounter's own adds and its death move it in and out of the fight
// (sim/core/plan_runner.go, sim/core/target_death.go, sim/encounters/umbrinoth_adds.go).
const SPAWN_REGEX = /\] Encounter plan: spawns from wave .*, walking in for (\d+\.?\d*)s(?:, standing at (\d+\.?\d*) yards)?\./;
const ENCOUNTER_SPAWN_TEXT = '] Spawned ';
const ARRIVE_TEXTS = ['] Encounter plan: in melee reach after walking in.', '] Encounter plan: in place after walking in.'];
const DOWNTIME_START_TEXT = '] Downtime starts (';
const DOWNTIME_BACK_TEXT = '] Downtime ends (target back: true)';
const GONE_TEXTS = ['] Died (kill credited: ', '] Encounter plan: despawns from wave '];

function laneOf(target: MovementTarget, start: number, end: number): TargetLane {
	const spans: Array<LaneSpan> = [];
	// Asserted, so the checks below see what enter() sets, which a narrowed type would miss.
	let state = (target.upAtStart ? 'up' : null) as LaneState | null;
	let since = start;
	let walkIn = 0;
	let { standsAt } = target;
	const enter = (time: number, next: LaneState | null, nextWalkIn = 0) => {
		if (state && time > since) spans.push({ start: since, end: time, state, walkIn });
		state = next;
		since = time;
		walkIn = nextWalkIn;
	};
	for (const log of target.logs) {
		const spawn = SPAWN_REGEX.exec(log.raw);
		if (spawn) {
			const seconds = parseFloat(spawn[1]);
			standsAt = parseFloat(spawn[2] ?? '0');
			enter(log.timestamp, seconds > 0 ? 'walking_in' : 'up', seconds);
		} else if (log.raw.includes(ENCOUNTER_SPAWN_TEXT)) {
			enter(log.timestamp, 'up');
		} else if (ARRIVE_TEXTS.some(text => log.raw.includes(text))) {
			if (state === 'walking_in') enter(log.timestamp, 'up');
		} else if (log.raw.includes(DOWNTIME_START_TEXT)) {
			// A downtime of a target out of the fight leaves it out. Downtimes can run at once, and only the end
			// of the last one brings the target back.
			if (state && state !== 'down') enter(log.timestamp, 'down');
		} else if (log.raw.includes(DOWNTIME_BACK_TEXT)) {
			enter(log.timestamp, 'up');
		} else if (GONE_TEXTS.some(text => log.raw.includes(text))) {
			if (state) enter(log.timestamp, null);
		}
	}
	enter(end, null);
	return { index: target.index, name: target.name, standsAt, spans };
}

/** The lane's span at `time`, or undefined while the target is out of the fight. */
export const laneSpanAt = (lane: TargetLane, time: number): LaneSpan | undefined => lane.spans.find(span => span.start <= time && time < span.end);

// A moment where the player's direct damage lands on one target alone names the target it attacks. A moment that
// hits several, a cleave or an area, names none, and a periodic tick can land on any target.
function namedTargets(logs: ReadonlyArray<CombatLog>): Array<{ time: number; index: number }> {
	const moments: Array<{ time: number; indexes: Set<number> }> = [];
	for (const log of logs) {
		if (!isDamage(log) || log.tick || !log.target?.isTarget || log.source?.isPet) continue;
		const last = moments[moments.length - 1];
		if (last && last.time === log.timestamp) last.indexes.add(log.target.index);
		else moments.push({ time: log.timestamp, indexes: new Set([log.target.index]) });
	}
	return moments.flatMap(({ time, indexes }) => (indexes.size === 1 ? [{ time, index: [...indexes][0] }] : []));
}

// How far past the farthest target with a distance of its own the edge lies, so that every walk-in shows.
const WALK_IN_YARDS = 10;

// Each named target holds from where it is named until the next named one, or until it goes down or leaves the fight.
function playerTargetsOf(logs: ReadonlyArray<CombatLog>, lanes: ReadonlyArray<TargetLane>, end: number): Array<PlayerTarget> {
	const named = namedTargets(logs);
	const stretches: Array<PlayerTarget> = [];
	named.forEach(({ time, index }, i) => {
		let until = i + 1 < named.length ? named[i + 1].time : end;
		const lane = lanes.find(lane => lane.index === index);
		if (lane) {
			const span = laneSpanAt(lane, time);
			if (!span || span.state === 'down') return;
			until = Math.min(until, liveEnd(lane, span));
		}
		const previous = stretches[stretches.length - 1];
		if (previous?.index === index && previous.end >= time) stretches[stretches.length - 1] = { ...previous, end: until };
		else stretches.push({ start: time, end: until, index });
	});
	return stretches;
}

// Where the target goes down or leaves the fight, from a span it is in the fight on: walking in runs on into up.
function liveEnd(lane: TargetLane, from: LaneSpan): number {
	let end = from.end;
	for (const span of lane.spans) {
		if (span.start === end && span.state !== 'down') end = span.end;
	}
	return end;
}

/** The run's movement, or null when no unit walked in it and its one target stayed up. */
export function buildMovementRun({ player, playerStartYards, logs, duration, deadZone, targets }: MovementRunParams): MovementRun | null {
	const playerLegs = legsOf(player.logs);
	const pets = player.pets.map(pet => ({ name: pet.name, legs: legsOf(pet.logs) })).filter(pet => pet.legs.length > 0);

	const tracks: Array<MovementTrack> = [
		{ name: player.name, isPet: false, startYards: playerLegs[0]?.from ?? playerStartYards, legs: playerLegs },
		...pets.map(pet => ({ name: pet.name, isPet: true, startYards: pet.legs[0].from, legs: pet.legs })),
	];

	let start = 0;
	for (const log of logs) start = Math.min(start, log.timestamp);

	const lanes = targets.map(target => laneOf(target, start, duration)).filter(lane => lane.spans.length > 0);
	const targetsMoved = lanes.length > 1 || lanes.some(lane => lane.spans.length > 1 || lane.spans[0].state !== 'up');
	if (playerLegs.length === 0 && pets.length === 0 && !targetsMoved) return null;

	let reach = MIN_RANGED_RANGE;
	for (const track of tracks) {
		reach = Math.max(reach, track.startYards);
		for (const leg of track.legs) reach = Math.max(reach, leg.from, leg.to);
	}
	const farthestTarget = Math.max(0, ...lanes.map(lane => lane.standsAt));
	const walksIn = lanes.some(lane => lane.spans.some(span => span.state === 'walking_in'));
	if (farthestTarget > 0) reach = Math.max(reach, farthestTarget + (walksIn ? WALK_IN_YARDS : 0));

	const casts = player.castLogs.flatMap((log): Array<MovementCast> => {
		if (!log.actionId || log.actionId.otherId === OtherAction.OtherActionMove) return [];
		const completed = !log.castCancelledLog;
		const end = log.timestamp + (completed ? log.castTime : log.cancelTime);
		return [{ actionId: log.actionId, start: log.timestamp, end, castTime: log.castTime, completed }];
	});

	return {
		start,
		end: duration,
		tracks,
		reach,
		deadZone,
		casts,
		walks: walksOf(playerLegs),
		lanes,
		playerTargets: playerTargetsOf(player.logs, lanes, duration),
	};
}

/** Yards from the target at `time`: along a walk under way, else where the last walk ended. */
export function positionAt(track: MovementTrack, time: number): number {
	const { legs } = track;
	// The number of legs that have started by `time`.
	let lo = 0;
	let hi = legs.length;
	while (lo < hi) {
		const mid = (lo + hi) >> 1;
		if (legs[mid].start <= time) lo = mid + 1;
		else hi = mid;
	}
	if (lo === 0) return track.startYards;
	const leg = legs[lo - 1];
	if (time >= leg.end) return leg.to;
	return leg.from + ((leg.to - leg.from) * (time - leg.start)) / (leg.end - leg.start);
}

export interface PathPoint {
	readonly time: number;
	readonly yards: number;
}

/** The corners of a track's distance over `start` to `end`, for a line drawn through them in order. */
export function pathOf(track: MovementTrack, start: number, end: number): Array<PathPoint> {
	const points: Array<PathPoint> = [{ time: start, yards: track.startYards }];
	const add = (time: number, yards: number) => {
		const last = points[points.length - 1];
		if (last.time !== time || last.yards !== yards) points.push({ time, yards });
	};
	for (const leg of track.legs) {
		add(leg.start, points[points.length - 1].yards);
		add(leg.start, leg.from);
		add(leg.end, leg.to);
	}
	add(end, points[points.length - 1].yards);
	return points;
}

export type RangeZone = 'melee' | 'dead_zone' | 'ranged';

/** In melee range out to the melee breakpoint, and at range past it, but for a weapon with a dead zone only from the ranged breakpoint out. */
export const rangeZone = (yards: number, deadZone: boolean): RangeZone =>
	yards <= MAX_MELEE_RANGE ? 'melee' : deadZone && yards < MIN_RANGED_RANGE ? 'dead_zone' : 'ranged';

/** The casts under way at `time`, hardcasts and Auto Shot's windup alike, in the order they began. */
export const castsUnderWay = (run: MovementRun, time: number): Array<MovementCast> =>
	run.casts.filter(cast => cast.castTime > 0 && cast.start <= time && time < cast.end);

/** The casts that went off in the `span` seconds up to `time`, the latest first. */
export const castsGoneOff = (run: MovementRun, time: number, span: number): Array<MovementCast> =>
	run.casts.filter(cast => cast.completed && cast.end <= time && time - cast.end < span).sort((a, b) => b.end - a.end);

/** Whether the player is walking at `time`, a walk in place included. */
export const walkingAt = (run: MovementRun, time: number): boolean => run.walks.some(walk => walk.start <= time && time < walk.end);

/** The index of the target the player attacks at `time`, or null when it attacks none. */
export const playerTargetAt = (run: MovementRun, time: number): number | null =>
	run.playerTargets.find(stretch => stretch.start <= time && time < stretch.end)?.index ?? null;

// The share of its walk-in a span walking in has done at `time`, from 0 at the spawn to 1 at its spot.
const walkInDone = (span: LaneSpan, time: number): number => (span.walkIn > 0 ? Math.min(1, Math.max(0, (time - span.start) / span.walkIn)) : 1);

/** The target drawn in the middle at `time`: the player's, else the first one up, else the first in the fight, else the first of all. */
export function centerLaneAt(run: MovementRun, time: number): TargetLane | undefined {
	const index = playerTargetAt(run, time);
	return (
		run.lanes.find(lane => lane.index === index) ??
		run.lanes.find(lane => laneSpanAt(lane, time)?.state === 'up') ??
		run.lanes.find(lane => laneSpanAt(lane, time)) ??
		run.lanes[0]
	);
}

/** Each track's yards from the target in the middle at `time`. The player is as far from a target with a distance of its own as that target stands. */
export const yardsAt = (run: MovementRun, time: number, center: TargetLane | undefined): Array<number> =>
	run.tracks.map(track => (!track.isPet && center?.standsAt) || positionAt(track, time));

// Where a target is drawn from the one in the middle: on the melee ring when both stand equally far from the player,
// else as far out as the farther of the two stands.
const spotYards = (lane: TargetLane, center: TargetLane | undefined): number => {
	const centerStandsAt = center?.standsAt ?? 0;
	return lane.standsAt === centerStandsAt ? MAX_MELEE_RANGE : Math.max(MAX_MELEE_RANGE, lane.standsAt, centerStandsAt);
};

export interface FieldTarget {
	/** The target's place in the run's lanes, which keeps it on one bearing. */
	readonly lane: number;
	readonly state: LaneState;
	readonly yards: number;
}

/**
 * The targets in the fight at `time` but the one in the middle, each at a drawn distance from it: the sim gives
 * an add a walk-in time and a distance from the player but no position, so one walking in comes in from `run.reach` at
 * an even pace.
 */
export function fieldTargetsAt(run: MovementRun, time: number, center: TargetLane | undefined): Array<FieldTarget> {
	return run.lanes.flatMap((lane, index): Array<FieldTarget> => {
		const span = lane === center ? undefined : laneSpanAt(lane, time);
		if (!span) return [];
		const spot = spotYards(lane, center);
		const yards = span.state === 'walking_in' ? run.reach - (run.reach - spot) * walkInDone(span, time) : spot;
		return [{ lane: index, state: span.state, yards }];
	});
}
