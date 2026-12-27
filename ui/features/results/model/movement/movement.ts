import { OtherAction } from '@generated/proto/common';
import type { ActionId } from '@sim/proto/action_id';
import type { CastLog, CombatLog, Spot } from '@sim/proto/combat_log';
import { isMovement } from '@sim/proto/combat_log';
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
	/** The distance the chart over time has to fit: the farthest any unit is from the target, and at least the ranged breakpoint. */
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

/** Down: in a downtime of the plan. */
export type LaneState = 'up' | 'down';

export interface LaneSpan extends TimeSpan {
	readonly state: LaneState;
}

/** An add wave of the encounter plan. */
export interface LaneWave {
	/** Its place in the plan. */
	readonly index: number;
	readonly name: string;
}

export interface TargetLane extends Track {
	/** The target's index, one less than the N of the log's Target N. */
	readonly index: number;
	readonly name: string;
	/** The wave that spawns it, for an add of the plan. */
	readonly wave?: LaneWave;
	/** In time order. The gaps between them are where the target is not in the fight: not yet spawned, dead or despawned. */
	readonly spans: ReadonlyArray<LaneSpan>;
	/** The stretches the target walks while it is up. */
	readonly walks: ReadonlyArray<TimeSpan>;
}

export interface PlayerTarget extends TimeSpan {
	/** The target's index, as in the lanes. */
	readonly index: number;
}

export interface MovementTarget {
	readonly index: number;
	readonly name: string;
	readonly wave?: LaneWave;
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
const SPAWN_TEXTS = ['] Encounter plan: spawns from wave ', '] Spawned '];
const DOWNTIME_START_TEXT = '] Downtime starts (';
const DOWNTIME_BACK_TEXT = '] Downtime ends (target back: true)';
const GONE_TEXTS = ['] Died (kill credited: ', '] Encounter plan: despawns from wave '];

function laneOf(target: MovementTarget, spots: boolean, start: number, end: number): TargetLane {
	const spans: Array<LaneSpan> = [];
	// Asserted, so the checks below see what enter() sets, which a narrowed type would miss.
	let state = (target.upAtStart ? 'up' : null) as LaneState | null;
	let since = start;
	const enter = (time: number, next: LaneState | null) => {
		if (state && time > since) spans.push({ start: since, end: time, state });
		state = next;
		since = time;
	};
	for (const log of target.logs) {
		if (SPAWN_TEXTS.some(text => log.raw.includes(text))) {
			enter(log.timestamp, 'up');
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
	return { index: target.index, name: target.name, wave: target.wave, startSpot: legs[0]?.from ?? ORIGIN, legs, spans, walks };
}

/** The lane's span at `time`, or undefined while the target is out of the fight. */
export const laneSpanAt = (lane: TargetLane, time: number): LaneSpan | undefined => lane.spans.find(span => span.start <= time && time < span.end);

// Whom the player is on from here on: Target N, or a friend, who has no number.
const TARGETS_REGEX = /\] Targets (?:Target (\d+))?/;

// Each of those lines holds until the next one, and the first one before it too, while its target is up. A player with no
// other target keeps his own through its downtime, and no line tells of its return.
function playerTargetsOf(logs: ReadonlyArray<CombatLog>, lanes: ReadonlyArray<TargetLane>, start: number, end: number): Array<PlayerTarget> {
	const switches = logs.flatMap(log => {
		const targets = log.kind === 'plain' ? TARGETS_REGEX.exec(log.raw) : null;
		return targets ? [{ time: log.timestamp, index: Number(targets[1]) - 1 }] : [];
	});
	return switches.flatMap(({ time, index }, i): Array<PlayerTarget> => {
		const from = i === 0 ? start : time;
		const until = switches[i + 1]?.time ?? end;
		const up = lanes.find(lane => lane.index === index)?.spans.filter(span => span.state === 'up') ?? [];
		return up.map(span => ({ start: Math.max(span.start, from), end: Math.min(span.end, until), index })).filter(stretch => stretch.start < stretch.end);
	});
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
		playerTargets: playerTargetsOf(player.logs, lanes, start, duration),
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
		const outYards = yardsAt(run, time, targetLaneAt(run, time)).filter((_, index) => within(run.tracks[index].out, time));
		reach = Math.max(reach, ...outYards);
	}
	return reach;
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

/** Each track's distance from the target over each stretch it is out, for a line drawn through its points in order. */
export function pathsOf(run: MovementRun): Array<Array<Array<PathPoint>>> {
	if (!run.spots) return run.tracks.map(track => [pathOf(track, run.start, run.end)]);
	const samples = sampleTimes(run).map(time => {
		const moment = momentAt(run, time);
		return { time, moment, yards: yardsAt(run, moment, targetLaneAt(run, moment)) };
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

/** The target distances are to at `time`: the player's, else the first one up, else the first in the fight, else the first of all. */
export function targetLaneAt(run: MovementRun, time: number): TargetLane | undefined {
	const index = playerTargetAt(run, time);
	return (
		run.lanes.find(lane => lane.index === index) ??
		run.lanes.find(lane => laneSpanAt(lane, time)?.state === 'up') ??
		run.lanes.find(lane => laneSpanAt(lane, time)) ??
		run.lanes[0]
	);
}

const spotOf = (target: TargetLane | undefined, time: number): Spot => (target ? positionAt(target, time) : ORIGIN);

/** Each track's yards from the target at `time`. */
export const yardsAt = (run: MovementRun, time: number, target: TargetLane | undefined): Array<number> =>
	run.tracks.map(track => yardsBetween(positionAt(track, time), spotOf(target, time)));

/** Yards to the right of the boss's first place and down from it. */
export interface FieldSpot {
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
	/** The target distances are to. */
	readonly target: FieldSpot;
	/** The middle of the rings, which is where that target stands. */
	readonly rings: FieldSpot;
	/** The other targets in the fight. */
	readonly others: ReadonlyArray<FieldTarget>;
}

// The player starts straight up from the boss.
const onField = ({ x, y }: Spot): FieldSpot => ({ x: y, y: -x });

const fieldSpot = (angle: number, yards: number): FieldSpot => ({ x: Math.cos(angle) * yards, y: Math.sin(angle) * yards });

// Without spots the player points straight up and the pets fan out to either side of it, a fifth of a half turn apart.
const unitBearing = (index: number): number => -Math.PI / 2 + (index % 2 === 1 ? 1 : -1) * Math.ceil(index / 2) * (Math.PI / 5);

// How far beside its spot a target is drawn at most, so that those on one spot do not cover one another.
const HEAP_YARDS = 3;
const GOLDEN_ANGLE = Math.PI * (3 - Math.sqrt(5));

// Beside its spot by the same yards all run long, so it never jumps. A golden angle from one lane to the next fills the disc
// evenly, whichever of them are in the fight, and leaves the first target on its spot.
const beside = ({ x, y }: FieldSpot, lane: number, lanes: number): FieldSpot => {
	const offset = fieldSpot(Math.PI / 2 + lane * GOLDEN_ANGLE, HEAP_YARDS * Math.sqrt(Math.max(lane, 0) / Math.max(lanes, 1)));
	return { x: x + offset.x, y: y + offset.y };
};

/** A name on the map: one for the adds of a wave together, and one for any other target. */
export interface FieldName {
	readonly name: string;
	readonly count: number;
	/** The one of them farthest down, for the name to go under. */
	readonly spot: FieldSpot;
}

/**
 * The names of the targets up beside the player's own, whose name the rings carry for its whole wave. The waves come first,
 * so a map with no room for every name has theirs.
 */
export function namesOn(run: MovementRun, field: Field, target: TargetLane | undefined): Array<FieldName> {
	const waves = new Map<number, FieldName>();
	const others: Array<FieldName> = [];
	for (const other of field.others) {
		const { name, wave } = run.lanes[other.lane];
		if (other.state !== 'up' || (wave && wave.index === target?.wave?.index)) continue;
		const spot = { x: other.x, y: other.y };
		if (!wave) {
			others.push({ name, count: 1, spot });
			continue;
		}
		const group = waves.get(wave.index);
		waves.set(wave.index, { name: wave.name, count: (group?.count ?? 0) + 1, spot: !group || spot.y > group.spot.y ? spot : group.spot });
	}
	return [...waves.values(), ...others];
}

/** The edges of the field in yards, as FieldSpot counts them. */
export interface FieldBounds {
	readonly left: number;
	readonly right: number;
	readonly top: number;
	readonly bottom: number;
}

/** What the field has to fit over the whole run: everyone, and the rings around each target the distances are to. */
export function boundsOf(run: MovementRun): FieldBounds {
	if (!run.spots) return { left: -run.reach, right: run.reach, top: -run.reach, bottom: run.reach };
	const ring = run.deadZone ? MIN_RANGED_RANGE : MAX_MELEE_RANGE;
	// A walk is straight, so the ends of the legs are the farthest anyone gets.
	const places = ({ startSpot, legs }: Track, pad: number) => [startSpot, ...legs.flatMap(({ from, to }) => [from, to])].map(spot => ({ spot, pad }));
	const ringed = sampleTimes(run).map(time => ({ spot: spotOf(targetLaneAt(run, time), momentAt(run, time)), pad: ring }));
	const bounds = { left: Infinity, right: -Infinity, top: Infinity, bottom: -Infinity };
	for (const { spot, pad } of [...run.tracks.flatMap(track => places(track, 0)), ...run.lanes.flatMap(lane => places(lane, HEAP_YARDS)), ...ringed]) {
		const { x, y } = onField(spot);
		bounds.left = Math.min(bounds.left, x - pad);
		bounds.right = Math.max(bounds.right, x + pad);
		bounds.top = Math.min(bounds.top, y - pad);
		bounds.bottom = Math.max(bounds.bottom, y + pad);
	}
	return bounds;
}

/** Where everyone is drawn at `time` on a map that stays put: on their spots, with each target a little beside its own. */
export function fieldAt(run: MovementRun, time: number, target: TargetLane | undefined): Field {
	const drawn = (lane: TargetLane, index: number) => beside(onField(positionAt(lane, time)), index, run.lanes.length);
	return {
		units: run.spots
			? run.tracks.map(track => (within(track.out, time) ? onField(positionAt(track, time)) : null))
			: yardsAt(run, time, target).map((yards, index) => fieldSpot(unitBearing(index), yards)),
		target: target ? drawn(target, run.lanes.indexOf(target)) : ORIGIN,
		rings: onField(spotOf(target, time)),
		others: run.lanes.flatMap((lane, index) => {
			const span = laneSpanAt(lane, time);
			return span && lane !== target ? [{ lane: index, state: span.state, ...drawn(lane, index) }] : [];
		}),
	};
}
