import { OtherAction } from '@generated/proto/common';
import type { ActionId } from '@sim/proto/action_id';
import type { CastLog, CombatLog, Spot } from '@sim/proto/combat_log';
import { isDamage, isMovement } from '@sim/proto/combat_log';
import { MAX_MELEE_RANGE, MIN_RANGED_RANGE } from '@sim/proto/sim_tables_auto_gen';

/** One stretch of a walk, in seconds from the pull, or the moment a unit stands somewhere, which starts and ends at once. */
export interface Leg {
	readonly start: number;
	readonly end: number;
	readonly from: Spot;
	readonly to: Spot;
}

interface Track {
	/** Where it stands before its first leg. */
	readonly startSpot: Spot;
	/** In time order. Each ends at or before the next one starts. */
	readonly legs: ReadonlyArray<Leg>;
}

export interface MovementTrack extends Track {
	readonly name: string;
	readonly isPet: boolean;
	/** The stretches the unit is drawn: a pet from its summon to its dismissal in a fight that states spots, and all run otherwise. */
	readonly out: ReadonlyArray<TimeSpan>;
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
	/** The player's track first, then each pet that walked or whose spot the log states. */
	readonly tracks: ReadonlyArray<MovementTrack>;
	/**
	 * The log states where everyone stands, as it does once enemies stand apart or walk. Without it each unit's yards from
	 * its target lie on X, and every target stands at 0, 0.
	 */
	readonly spots: boolean;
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

export interface TargetLane extends Track {
	/** The target's index, one less than the N of the log's Target N. */
	readonly index: number;
	readonly name: string;
	/** In time order. The gaps between them are where the target is not in the fight: not yet spawned, dead or despawned. */
	readonly spans: ReadonlyArray<LaneSpan>;
	/** The stretches the target walks while it is up or walking in. */
	readonly walks: ReadonlyArray<TimeSpan>;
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

const ORIGIN: Spot = { x: 0, y: 0 };

const yardsBetween = (a: Spot, b: Spot): number => Math.hypot(a.x - b.x, a.y - b.y);

// Where a unit stands at the pull, a spawn, a return and a walk's end, in a fight whose log states spots.
const STANDS_REGEX = /\] Stands at \((-?\d+\.?\d*), (-?\d+\.?\d*)\)/;

const standsOn = (log: CombatLog): Spot | null => {
	const stands = log.kind === 'plain' ? STANDS_REGEX.exec(log.raw) : null;
	return stands && { x: parseFloat(stands[1]), y: parseFloat(stands[2]) };
};

function legsOf(logs: ReadonlyArray<CombatLog>, spots: boolean): Array<Leg> {
	const legs: Array<Leg> = [];
	for (const log of logs) {
		const start = log.timestamp;
		const previous = legs[legs.length - 1];
		// A line that lands while the walk before it is under way ends that walk where the line starts.
		const endWalk = (to: Spot) => {
			if (previous && previous.end > start) legs[legs.length - 1] = { ...previous, end: start, to };
		};
		const stands = standsOn(log);
		if (stands) {
			endWalk(stands);
			legs.push({ start, end: start, from: stands, to: stands });
		} else if (isMovement(log) && spots && !log.spots) {
			// A stop states yards and no spot, so the walk ends where it had got to.
			if (previous) endWalk(legSpotAt(previous, start));
		} else if (isMovement(log)) {
			const { from, to } = log.spots ?? { from: { x: log.fromYards, y: 0 }, to: { x: log.toYards, y: 0 } };
			endWalk(from);
			legs.push({ start, end: start + log.duration, from, to });
		}
	}
	return legs;
}

const walks = (legs: ReadonlyArray<Leg>): boolean => legs.some(leg => leg.end > leg.start);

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

const PET_SUMMONED_TEXT = '] Pet summoned';
const PET_DISMISSED_TEXT = '] Pet dismissed';

function petOut(logs: ReadonlyArray<CombatLog>, start: number, end: number): Array<TimeSpan> {
	const out: Array<TimeSpan> = [];
	let since: number | null = null;
	for (const { raw, timestamp } of logs) {
		// A pet that is up before the fight logs its summon at 0, ahead of the prepull.
		if (raw.includes(PET_SUMMONED_TEXT)) since = timestamp === 0 ? start : timestamp;
		else if (raw.includes(PET_DISMISSED_TEXT) && since !== null) {
			out.push({ start: since, end: timestamp });
			since = null;
		}
	}
	return since === null ? out : [...out, { start: since, end }];
}

// The lines a target logs as the plan, an encounter's own adds and its death move it in and out of the fight
// (sim/core/plan_runner.go, sim/core/target_death.go, sim/encounters/umbrinoth_adds.go).
const SPAWN_REGEX = /\] Encounter plan: spawns from wave .*, walking in for (\d+\.?\d*)s/;
const ENCOUNTER_SPAWN_TEXT = '] Spawned ';
const ARRIVE_TEXTS = ['] Encounter plan: in melee reach after walking in.', '] Encounter plan: in place after walking in.'];
const DOWNTIME_START_TEXT = '] Downtime starts (';
const DOWNTIME_BACK_TEXT = '] Downtime ends (target back: true)';
const GONE_TEXTS = ['] Died (kill credited: ', '] Encounter plan: despawns from wave '];

function laneOf(target: MovementTarget, spots: boolean, start: number, end: number): TargetLane {
	const spans: Array<LaneSpan> = [];
	// Asserted, so the checks below see what enter() sets, which a narrowed type would miss.
	let state = (target.upAtStart ? 'up' : null) as LaneState | null;
	let since = start;
	let walkIn = 0;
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
	const legs = legsOf(target.logs, spots);
	const allWalks = walksOf(legs);
	const walks = spans
		.filter(span => span.state !== 'down')
		.flatMap(span => allWalks.map(walk => ({ start: Math.max(walk.start, span.start), end: Math.min(walk.end, span.end) })))
		.filter(walk => walk.start < walk.end);
	return { index: target.index, name: target.name, startSpot: legs[0]?.from ?? ORIGIN, legs, spans, walks };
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

// How far past the farthest spot the edge lies in a fight whose log states them, so that every walk-in shows.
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
	const spots = logs.some(log => (isMovement(log) ? log.spots : standsOn(log)));
	const playerLegs = legsOf(player.logs, spots);
	const pets = player.pets.map(({ name, logs }) => ({ name, logs, legs: legsOf(logs, spots) })).filter(pet => pet.legs.length > 0);

	let start = 0;
	for (const log of logs) start = Math.min(start, log.timestamp);

	const all = [{ start, end: duration }];
	const tracks: Array<MovementTrack> = [
		{ name: player.name, isPet: false, startSpot: playerLegs[0]?.from ?? { x: playerStartYards, y: 0 }, legs: playerLegs, out: all },
		...pets.map(({ name, logs, legs }) => ({ name, isPet: true, startSpot: legs[0].from, legs, out: spots ? petOut(logs, start, duration) : all })),
	];

	const lanes = targets.map(target => laneOf(target, spots, start, duration)).filter(lane => lane.spans.length > 0);
	const targetsMoved = lanes.length > 1 || lanes.some(lane => lane.spans.length > 1 || lane.spans[0].state !== 'up');
	if (![...tracks, ...lanes].some(({ legs }) => walks(legs)) && !targetsMoved) return null;

	const casts = player.castLogs.flatMap((log): Array<MovementCast> => {
		if (!log.actionId || log.actionId.otherId === OtherAction.OtherActionMove) return [];
		const completed = !log.castCancelledLog;
		const end = log.timestamp + (completed ? log.castTime : log.cancelTime);
		return [{ actionId: log.actionId, start: log.timestamp, end, castTime: log.castTime, completed }];
	});

	const run = {
		start,
		end: duration,
		tracks,
		spots,
		reach: MIN_RANGED_RANGE,
		deadZone,
		casts,
		walks: walksOf(playerLegs),
		lanes,
		playerTargets: playerTargetsOf(player.logs, lanes, duration),
	};
	return { ...run, reach: reachOf(run) };
}

function reachOf(run: MovementRun): number {
	let reach = run.reach;
	if (!run.spots) {
		for (const track of run.tracks) {
			reach = Math.max(reach, track.startSpot.x);
			for (const leg of track.legs) reach = Math.max(reach, leg.from.x, leg.to.x);
		}
		return reach;
	}
	for (const sample of sampleTimes(run)) {
		const time = momentAt(run, sample);
		const center = centerLaneAt(run, time);
		const outYards = yardsAt(run, time, center).filter((_, index) => within(run.tracks[index].out, time));
		const inFight = run.lanes.filter(lane => laneSpanAt(lane, time));
		reach = Math.max(reach, ...outYards, ...inFight.map(lane => yardsBetween(positionAt(lane, time), middleAt(center, time))));
	}
	const walksIn = run.lanes.some(lane => lane.spans.some(span => span.state === 'walking_in'));
	return reach + (walksIn ? WALK_IN_YARDS : 0);
}

// Seconds between two looks at a run whose targets walk too, where the distance between two units has no corners to go by.
const SAMPLE_SECONDS = 0.1;

const sampleTimes = (run: MovementRun): Array<number> => [
	...Array.from({ length: Math.ceil((run.end - run.start) / SAMPLE_SECONDS) }, (_, index) => run.start + index * SAMPLE_SECONDS),
	run.end,
];

// The log's times have two decimals, so this long before the end is before any line of the last moment.
const LAST_MOMENT_SECONDS = 0.01;

/** The moment to show for `time`: the last one of the fight in place of its end, where every target and every span is over. */
export const momentAt = (run: MovementRun, time: number): number => Math.min(time, run.end - LAST_MOMENT_SECONDS);

const within = (spans: ReadonlyArray<TimeSpan>, time: number): boolean => spans.some(span => span.start <= time && time < span.end);

function legSpotAt(leg: Leg, time: number): Spot {
	if (time >= leg.end) return leg.to;
	const share = (time - leg.start) / (leg.end - leg.start);
	return { x: leg.from.x + (leg.to.x - leg.from.x) * share, y: leg.from.y + (leg.to.y - leg.from.y) * share };
}

/** Where the unit or target is at `time`: along a walk under way, else where the last walk ended. */
export function positionAt(track: Track, time: number): Spot {
	const { legs } = track;
	// The number of legs that have started by `time`.
	let lo = 0;
	let hi = legs.length;
	while (lo < hi) {
		const mid = (lo + hi) >> 1;
		if (legs[mid].start <= time) lo = mid + 1;
		else hi = mid;
	}
	return lo === 0 ? track.startSpot : legSpotAt(legs[lo - 1], time);
}

export interface PathPoint {
	readonly time: number;
	readonly yards: number;
}

// The corners of a track's distance over `start` to `end`, in a run whose targets all stand at 0, 0.
function pathOf(track: MovementTrack, start: number, end: number): Array<PathPoint> {
	const points: Array<PathPoint> = [{ time: start, yards: track.startSpot.x }];
	const add = (time: number, yards: number) => {
		const last = points[points.length - 1];
		if (last.time !== time || last.yards !== yards) points.push({ time, yards });
	};
	for (const leg of track.legs) {
		add(leg.start, points[points.length - 1].yards);
		add(leg.start, leg.from.x);
		add(leg.end, leg.to.x);
	}
	add(end, points[points.length - 1].yards);
	return points;
}

/** Each track's distance from the target in the middle over each stretch it is out, for a line drawn through its points in order. */
export function pathsOf(run: MovementRun): Array<Array<Array<PathPoint>>> {
	if (!run.spots) return run.tracks.map(track => [pathOf(track, run.start, run.end)]);
	const samples = sampleTimes(run).map(time => {
		const moment = momentAt(run, time);
		return { time, moment, yards: yardsAt(run, moment, centerLaneAt(run, moment)) };
	});
	return run.tracks.map((track, index) =>
		track.out.map(span => samples.filter(({ moment }) => within([span], moment)).map(({ time, yards }) => ({ time, yards: yards[index] }))),
	);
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

/** Whether the run's player, a walk in place included, or a lane's target is walking at `time`. */
export const walkingAt = ({ walks }: Pick<MovementRun | TargetLane, 'walks'>, time: number): boolean => within(walks, time);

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

const middleAt = (center: TargetLane | undefined, time: number): Spot => (center ? positionAt(center, time) : ORIGIN);

/** Each track's yards from the target in the middle at `time`. */
export const yardsAt = (run: MovementRun, time: number, center: TargetLane | undefined): Array<number> =>
	run.tracks.map(track => yardsBetween(positionAt(track, time), middleAt(center, time)));

/** Yards to the right of the target in the middle and down from it. */
interface FieldSpot {
	readonly x: number;
	readonly y: number;
}

interface FieldTarget extends FieldSpot {
	/** The target's place in the run's lanes. */
	readonly lane: number;
	readonly state: LaneState;
}

export interface Field {
	/** The run's tracks, in the same order, null for a pet that is not out. */
	readonly units: ReadonlyArray<FieldSpot | null>;
	/** The targets in the fight but the one in the middle. */
	readonly targets: ReadonlyArray<FieldTarget>;
}

const fieldSpot = (angle: number, yards: number): FieldSpot => ({ x: Math.cos(angle) * yards, y: Math.sin(angle) * yards });

// Without spots the player points straight up and the pets fan out to either side of it, a fifth of a half turn apart.
const unitBearing = (index: number): number => -Math.PI / 2 + (index % 2 === 1 ? 1 : -1) * Math.ceil(index / 2) * (Math.PI / 5);

// Targets on one spot spread evenly around it in lane order, but for the sixth of a turn above it that the player points
// into when that spot is the middle.
const targetBearing = (lane: number, lanes: number): number => Math.PI / 2 + (lanes > 1 ? lane / (lanes - 1) - 0.5 : 0) * ((5 * Math.PI) / 3);

// Targets this near each other would cover one another. The nearer they are, the farther out of their spot they are drawn.
const FAN_YARDS = 1;

/**
 * Where everyone is drawn at `time`: where they stand, turned so that the player points straight up from the middle, with
 * the targets on one spot fanned out on a melee ring around it. The sim gives an add a walk-in time and no position on the
 * way, so one walking in comes in from `run.reach` at an even pace.
 */
export function fieldAt(run: MovementRun, time: number, center: TargetLane | undefined): Field {
	const middle = middleAt(center, time);
	const player = positionAt(run.tracks[0], time);
	const playerYards = yardsBetween(player, middle);
	// The way from the middle to the player, or along X when the player stands in the middle.
	const up = playerYards > 0 ? { x: (player.x - middle.x) / playerYards, y: (player.y - middle.y) / playerYards } : { x: 1, y: 0 };
	const onField = ({ x, y }: Spot): FieldSpot => ({
		x: (y - middle.y) * up.x - (x - middle.x) * up.y,
		y: -(x - middle.x) * up.x - (y - middle.y) * up.y,
	});

	const inFight = run.lanes.flatMap((lane, index) => {
		const span = laneSpanAt(lane, time);
		return span || lane === center ? [{ lane, index, span, spot: positionAt(lane, time) }] : [];
	});
	const targets = inFight.flatMap((target): Array<FieldTarget> => {
		const { lane, index, span, spot } = target;
		if (!span || lane === center) return [];
		const nearest = Math.min(...inFight.filter(other => other !== target).map(other => yardsBetween(other.spot, spot)));
		const fan = fieldSpot(targetBearing(index, run.lanes.length), MAX_MELEE_RANGE * Math.max(0, 1 - nearest / FAN_YARDS));
		const at = onField(spot);
		const [x, y] = [at.x + fan.x, at.y + fan.y];
		const yards = Math.hypot(x, y);
		const share = span.state === 'walking_in' ? (run.reach - (run.reach - yards) * walkInDone(span, time)) / yards : 1;
		return [{ lane: index, state: span.state, x: x * share, y: y * share }];
	});
	return {
		units: run.spots
			? run.tracks.map(track => (within(track.out, time) ? onField(positionAt(track, time)) : null))
			: yardsAt(run, time, center).map((yards, index) => fieldSpot(unitBearing(index), yards)),
		targets,
	};
}
