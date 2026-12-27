import {
	AddWave,
	DamageAmpType,
	EncounterPlan,
	EnemySide,
	HealthKeyframe,
	PlanBossAbility,
	PlanBossAbility_Kind,
	PlanBossAbility_Source,
	PlanDamageAmp,
	PlanDowntime,
	PlanEnemyMove,
	PlanMove,
	PlanRepeat,
	PlanTankSwap,
	PlanTargets,
	PlanTime,
	SpellSchool,
} from '@generated/proto/common';
import i18n from '@i18n/config';
import { planEventName } from '@sim/proto/plan_names';
import { Encounter } from '@sim/raid/encounter';
import { clamp } from '@sim/utils/math';

import type { TimeWindow } from './time';

export type PlanLaneKind = 'boss' | 'abilities' | 'waves' | 'moves' | 'amps';
export type PlanEventKind = 'downtime' | 'tankSwap' | 'bossHealth' | 'ability' | 'wave' | 'move' | 'enemyMove' | 'amp';

// Events have no ids. A list and an index identify one.
export type PlanEventRef = { kind: PlanEventKind; index: number };

// What the timeline and the panel have selected: an event of the plan, or an encounter target, which lives on the
// encounter rather than in the plan.
export type PlannerSelection = PlanEventRef | { kind: 'target'; index: number };

export const isEventRef = (selection: PlannerSelection | undefined): selection is PlanEventRef => !!selection && selection.kind !== 'target';

type PlanEventMap = {
	downtime: PlanDowntime;
	tankSwap: PlanTankSwap;
	bossHealth: HealthKeyframe;
	ability: PlanBossAbility;
	wave: AddWave;
	move: PlanMove;
	enemyMove: PlanEnemyMove;
	amp: PlanDamageAmp;
};
export type PlanEvent<K extends PlanEventKind = PlanEventKind> = PlanEventMap[K];

// A span, or a point for events that have no duration.
type PlanEventWindow = { start: number; end: number } | { at: number };

// The 'boss' lane is one row per encounter target. The 'abilities' lane holds the Environment pulses and area hits,
// which come from no target (`isEnvironmentArea`).
export const PLAN_LANES: readonly PlanLaneKind[] = ['boss', 'abilities', 'waves', 'moves', 'amps'];

// The colour of a kind wherever it shows, whichever row it is on.
export const KIND_COLORS: Record<PlannerSelection['kind'], string> = {
	target: '--planner-lane-boss-bar',
	downtime: '--planner-downtime-bar',
	tankSwap: '--planner-lane-boss-bar',
	bossHealth: '--planner-lane-boss-bar',
	ability: '--planner-lane-abilities-bar',
	wave: '--planner-lane-waves-bar',
	move: '--planner-lane-moves-bar',
	enemyMove: '--planner-lane-moves-bar',
	amp: '--planner-lane-amps-bar',
};

export const LANE_EVENT_KINDS: Record<PlanLaneKind, ReadonlyArray<PlanEventKind>> = {
	boss: ['downtime', 'tankSwap', 'bossHealth', 'ability'],
	abilities: ['ability'],
	waves: ['wave'],
	moves: ['move', 'enemyMove'],
	amps: ['amp'],
};

export const laneLabelKey = (lane: PlanLaneKind): string => `settings_tab.encounter.planner.lanes.${lane}`;
const eventKey = (kind: PlanEventKind): string => kind.replace(/[A-Z]/g, letter => `_${letter.toLowerCase()}`);
export const eventLabelKey = (kind: PlanEventKind): string => `settings_tab.encounter.planner.events.${eventKey(kind)}`;
// What adding the kind in the lane is called: an ability added in the 'abilities' lane is an Environment one.
export const addLabelKey = (lane: PlanLaneKind, kind: PlanEventKind): string =>
	lane === 'abilities' ? 'settings_tab.encounter.planner.events.environment_ability' : eventLabelKey(kind);

const time = (at: number): PlanTime => ({ at, jitter: 0 });
const noRepeat = (): PlanRepeat => ({ interval: 0, jitter: 0, count: 0 });

const DEFAULT_WIDTH = 0.1;

export const defaultEvent = <K extends PlanEventKind>(kind: K): PlanEvent<K> => {
	const start = 0.4;
	const end = start + DEFAULT_WIDTH;
	const events: PlanEventMap = {
		downtime: { name: '', targetIndex: 0, start: time(start), end: time(end), clearDebuffs: true },
		tankSwap: { name: '', targetIndex: 0, start: time(start), end: time(end), repeat: noRepeat() },
		bossHealth: { name: '', at: start, healthPercent: 50 },
		ability: {
			name: '',
			kind: PlanBossAbility_Kind.SpellHit,
			targetIndex: 0,
			start: time(start),
			end: time(end),
			repeat: noRepeat(),
			school: SpellSchool.SpellSchoolPhysical,
			minDamage: 0,
			maxDamage: 0,
			castTime: 2,
			weaponPercent: 150,
			procChance: 20,
			extraAttacks: 1,
			icd: 0,
			swingSpeedMultiplier: 1,
			// A pulse's and an area hit's own fields, which withAbilityKind fills.
			tickInterval: 0,
			tickJitter: 0,
			resistible: false,
			avoidable: false,
			source: PlanBossAbility_Source.Environment,
			keepsSwingTimer: false,
			spareChance: 0,
			fearDuration: 0,
		},
		wave: {
			name: '',
			adds: [Encounter.defaultTargetProto()],
			spawn: time(start),
			lifetime: DEFAULT_WIDTH,
			repeat: noRepeat(),
			executeProportion20: 0.2,
			executeProportion35: 0.35,
			killShare: 0.25,
			holdDebuffs: false,
			debuffDelay: 0,
			debuffJitter: 0,
			walkInYards: 0,
			walkInSeconds: 0,
			standsAt: 0,
			side: EnemySide.EnemySideLeft,
			lifetimeJitter: 0,
			attackFirst: false,
		},
		move: { name: '', at: time(start), yards: 5, seconds: 0, repeat: noRepeat() },
		enemyMove: { name: '', index: 0, wave: false, at: time(start), yards: 20, seconds: 0, repeat: noRepeat() },
		amp: {
			name: '',
			type: DamageAmpType.DamageAmpTypeCasterBuff,
			percent: 10,
			start: time(start),
			end: time(end),
			repeat: noRepeat(),
			targets: PlanTargets.create(),
		},
	};
	return events[kind] as PlanEvent<K>;
};

export const eventsOf = <K extends PlanEventKind>(plan: EncounterPlan, kind: K): PlanEvent<K>[] => {
	const lists: { [P in PlanEventKind]: PlanEvent<P>[] } = {
		downtime: plan.downtimes,
		tankSwap: plan.tankSwaps,
		bossHealth: plan.bossHealth,
		ability: plan.bossAbilities,
		wave: plan.addWaves,
		move: plan.moves,
		enemyMove: plan.enemyMoves,
		amp: plan.damageAmps,
	};
	return lists[kind] as PlanEvent<K>[];
};

export const getEvent = (plan: EncounterPlan, ref: PlanEventRef): PlanEvent | undefined => eventsOf(plan, ref.kind)[ref.index];

export const eventName = (plan: EncounterPlan, ref: PlanEventRef): string => planEventName(getEvent(plan, ref)?.name, eventKey(ref.kind), ref.index);

// Without a targetIndex, a downtime or a tank swap takes the first target, and an ability is an Environment pulse, which
// the 'abilities' lane holds. Mutates the plan.
export const addEvent = (plan: EncounterPlan, kind: PlanEventKind, targetIndex?: number): PlanEventRef => {
	const list: PlanEvent[] = eventsOf(plan, kind);
	const event = defaultEvent(kind);
	if (kind === 'downtime' || kind === 'tankSwap') (event as PlanDowntime | PlanTankSwap).targetIndex = targetIndex ?? 0;
	if (kind === 'ability' && targetIndex !== undefined) (event as PlanBossAbility).targetIndex = targetIndex;
	else if (kind === 'ability') {
		withAbilityKind(event as PlanBossAbility, PlanBossAbility_Kind.Pulse);
		(event as PlanBossAbility).source = PlanBossAbility_Source.Environment;
	}
	list.push(event);
	return { kind, index: list.length - 1 };
};

export const removeEvent = (plan: EncounterPlan, ref: PlanEventRef): void => {
	const list = eventsOf(plan, ref.kind);
	if (ref.index < 0 || ref.index >= list.length) return;
	list.splice(ref.index, 1);
	if (ref.kind !== 'wave') return;
	// Amps and enemy moves name waves by index: a later wave moves down one, and a removed one becomes -1 so validation flags it.
	const remap = (wave: number) => (wave === ref.index ? -1 : wave > ref.index ? wave - 1 : wave);
	for (const amp of plan.damageAmps) {
		if (amp.targets) amp.targets.waveIndices = amp.targets.waveIndices.map(remap);
	}
	for (const move of plan.enemyMoves) {
		if (move.wave) move.index = remap(move.index);
	}
};

// A spell hit, a strike or an area hit fires at its start and at each repeat, and has no end. A thrash, swing timing or
// pulse window lasts from its start to its end.
export const firesAtInstants = (ability: PlanBossAbility): boolean =>
	ability.kind === PlanBossAbility_Kind.SpellHit || ability.kind === PlanBossAbility_Kind.Strike || ability.kind === PlanBossAbility_Kind.AreaHit;

// A pulse or an area hit: area damage, which hits the player and every pet.
export const isAreaAbility = (ability: PlanBossAbility): boolean =>
	ability.kind === PlanBossAbility_Kind.Pulse || ability.kind === PlanBossAbility_Kind.AreaHit;

// An area ability its target casts, as `targetless` in sim/core/plan_boss_abilities.go reads it: its target index,
// cast time and Stops swing count. An Environment one comes from no target and ignores all three.
export const isBossCastArea = (ability: PlanBossAbility): boolean => isAreaAbility(ability) && ability.source === PlanBossAbility_Source.Boss;

// An area ability that comes from no target: the 'abilities' lane holds it, and its target's row every other ability.
export const isEnvironmentArea = (ability: PlanBossAbility): boolean => isAreaAbility(ability) && ability.source === PlanBossAbility_Source.Environment;

// The kinds an Environment ability can take. One on a target's row takes any.
export const ENVIRONMENT_KINDS: ReadonlyArray<PlanBossAbility_Kind> = [PlanBossAbility_Kind.Pulse, PlanBossAbility_Kind.AreaHit];

const AREA_DAMAGE_DEFAULTS: Partial<Record<PlanBossAbility_Kind, { min: number; max: number }>> = {
	[PlanBossAbility_Kind.Pulse]: { min: 500, max: 700 },
	[PlanBossAbility_Kind.AreaHit]: { min: 1500, max: 2000 },
};

// Sets the ability's kind. A switch to a kind other than a pulse or an area hit sets the source back to Environment,
// which only those two read. A switch between the two keeps it. A pulse or an area hit from another kind, which sits on
// its target's row, becomes that target's cast (Boss) and turns Resistible on. Mutates the ability.
export const withAbilityKind = (ability: PlanBossAbility, kind: PlanBossAbility_Kind): void => {
	const wasArea = isAreaAbility(ability);
	ability.kind = kind;
	const start = ability.start?.at ?? 0;
	if (!firesAtInstants(ability) && (ability.end?.at ?? 0) <= start) (ability.end ??= time(0)).at = start + DEFAULT_WIDTH;
	const damage = AREA_DAMAGE_DEFAULTS[kind];
	if (!damage) {
		ability.source = PlanBossAbility_Source.Environment;
		return;
	}
	if (ability.maxDamage <= 0 && ability.fearDuration <= 0) {
		ability.minDamage = damage.min;
		ability.maxDamage = damage.max;
		ability.school = SpellSchool.SpellSchoolFire;
	}
	if (kind === PlanBossAbility_Kind.Pulse && ability.tickInterval <= 0) {
		ability.tickInterval = 1;
		ability.tickJitter = 0.2;
	}
	if (wasArea) return;
	ability.resistible = true;
	ability.source = PlanBossAbility_Source.Boss;
};

// The player run speed the sim runs a move's yards at (`GetMovementSpeed` in sim/core/movement.go), in yards per second.
const PLAYER_RUN_SPEED = 7;

// The speed at which an enemy given no time for its walk runs, in yards per second.
const CREATURE_RUN_SPEED = 8;

// The seconds a move takes to run out and back, without the time the player stays out.
export const moveRunSeconds = (move: PlanMove): number => (2 * move.yards) / PLAYER_RUN_SPEED;

// A move's whole length, from when the player sets off until he is back.
export const moveSeconds = (move: PlanMove): number => moveRunSeconds(move) + move.seconds;

// The seconds a wave's adds take to walk in: their own, or at run speed when they have none.
export const walkInSeconds = (wave: AddWave): number => (wave.walkInSeconds > 0 ? wave.walkInSeconds : wave.walkInYards / CREATURE_RUN_SPEED);

// The spawn a wave's enemy move counts its time from, and the pull for a target's.
export const enemyMoveOrigin = (plan: EncounterPlan, move: PlanEnemyMove): number => (move.wave && plan.addWaves[move.index]?.spawn?.at) || 0;

type TimedEvent = Exclude<PlanEvent, HealthKeyframe>;
type SpanEvent = PlanDowntime | PlanTankSwap | PlanBossAbility | PlanDamageAmp;

// The time an event starts at, under the name its kind has for it. A boss health keyframe has a plain fraction instead.
export const startTime = (event: TimedEvent): PlanTime | undefined => {
	const { start, spawn, at } = event as { start?: PlanTime; spawn?: PlanTime; at?: PlanTime };
	return start ?? spawn ?? at;
};

// A start and an end as fractions of the fight, 0 for one that is not set.
export const spanOf = ({ start, end }: { start?: PlanTime; end?: PlanTime }): TimeWindow => ({ start: start?.at ?? 0, end: end?.at ?? 0 });

// The repeat that spaces an event's occurrences. A wave's enemy move comes back with each spawn, so the wave's own.
export const repeatOf = (plan: EncounterPlan, ref: PlanEventRef): PlanRepeat | undefined => {
	const event = getEvent(plan, ref);
	if (ref.kind === 'enemyMove' && (event as PlanEnemyMove | undefined)?.wave) return plan.addWaves[(event as PlanEnemyMove).index]?.repeat;
	return event && 'repeat' in event ? event.repeat : undefined;
};

export const eventWindow = (plan: EncounterPlan, ref: PlanEventRef): PlanEventWindow | undefined => {
	const event = getEvent(plan, ref);
	if (!event) return undefined;
	if (ref.kind === 'bossHealth') return { at: (event as HealthKeyframe).at };
	const start = startTime(event as TimedEvent)?.at ?? 0;
	if (ref.kind === 'enemyMove') return { at: enemyMoveOrigin(plan, event as PlanEnemyMove) + start };
	if (ref.kind === 'move' || (ref.kind === 'ability' && firesAtInstants(event as PlanBossAbility))) return { at: start };
	return { start, end: ref.kind === 'wave' ? start + (event as AddWave).lifetime : ((event as SpanEvent).end?.at ?? start) };
};

// Every occurrence a repeat produces, the first included, spaced by the interval with jitter ignored. The count is the
// number of repeats after the first and 0 runs to the end of the fight.
export const occurrences = (plan: EncounterPlan, ref: PlanEventRef, maxCount: number): { start: number; end: number }[] => {
	const window = eventWindow(plan, ref);
	if (!window || maxCount <= 0) return [];
	const start = 'at' in window ? window.at : window.start;
	const width = 'at' in window ? 0 : window.end - window.start;
	const repeat = repeatOf(plan, ref);
	const interval = repeat?.interval ?? 0;
	const total = interval > 0 ? (repeat!.count > 0 ? repeat!.count + 1 : Infinity) : 1;
	const result: { start: number; end: number }[] = [];
	for (let i = 0; i < total && result.length < maxCount; i++) {
		const from = start + i * interval;
		if (i > 0 && from > 1) break;
		result.push({ start: from, end: from + width });
	}
	return result;
};

export interface HealthSegment {
	/** The keyframe the segment ends at. */
	index: number;
	/** The keyframe the segment starts at, or undefined when the sim adds the pull's 100% start point. */
	previous: number | undefined;
	fromPercent: number;
	toPercent: number;
	start: number;
	end: number;
}

// The curve's knots as the sim builds them (`bossHealthKnots` in sim/core/plan_runner.go): clamped, in time order
// (stable), never rising.
export const healthKnots = (plan: EncounterPlan): Array<{ index: number; at: number; percent: number }> => {
	const knots = plan.bossHealth
		.map((keyframe, index) => ({ index, at: clamp(keyframe.at, 0, 1), percent: clamp(keyframe.healthPercent, 0, 100) }))
		.sort((a, b) => a.at - b.at || a.index - b.index);
	for (let i = 1; i < knots.length; i++) knots[i].percent = Math.min(knots[i].percent, knots[i - 1].percent);
	return knots;
};

// One segment per keyframe, from the keyframe before it in time (or the implied 0 s, 100% start) to the keyframe.
export const healthSegments = (plan: EncounterPlan): Array<HealthSegment> =>
	healthKnots(plan).map((knot, i, knots) => ({
		index: knot.index,
		previous: i > 0 ? knots[i - 1].index : undefined,
		fromPercent: i > 0 ? knots[i - 1].percent : 100,
		toPercent: knot.percent,
		start: i > 0 ? knots[i - 1].at : 0,
		end: knot.at,
	}));

// The segment the sim appends when the last keyframe is before the fight's end and above 0%: it falls to 0% at the end.
export const healthEndSegment = (plan: EncounterPlan): { start: number; end: number; fromPercent: number } | undefined => {
	const last = healthKnots(plan).at(-1);
	return last && last.at < 1 && last.percent > 0 ? { start: last.at, end: 1, fromPercent: last.percent } : undefined;
};

const shiftTime = (time: PlanTime | undefined, delta: number) => {
	if (time) time.at += delta;
};

// Appends a copy of the event to its list and returns its ref. The shift keeps it inside the fight, and a wave's enemy move
// from before the spawn. A named event's copy is named "<name> (copy)". Mutates the plan.
export const duplicateEvent = (plan: EncounterPlan, ref: PlanEventRef, deltaFraction: number): PlanEventRef => {
	const copy = getEvent(EncounterPlan.clone(plan), ref);
	if (!copy) return ref;
	const window = eventWindow(plan, ref)!;
	const [from, to] = 'at' in window ? [window.at, window.at] : [window.start, ref.kind === 'wave' ? window.start : window.end];
	const earliest = ref.kind === 'enemyMove' ? enemyMoveOrigin(plan, copy as PlanEnemyMove) : 0;
	const delta = clamp(deltaFraction, earliest - from, 1 - to);
	if (ref.kind === 'bossHealth') (copy as HealthKeyframe).at += delta;
	else {
		shiftTime(startTime(copy as TimedEvent), delta);
		shiftTime((copy as SpanEvent).end, delta);
	}
	if (copy.name) copy.name = i18n.t('settings_tab.encounter.planner.copy_name', { name: copy.name });
	const list: PlanEvent[] = eventsOf(plan, ref.kind);
	list.push(copy);
	return { kind: ref.kind, index: list.length - 1 };
};

/** The longest flat stretch `holdSegment` cuts off a segment's start. */
const HOLD_SECONDS = 10;

// Splits a boss health segment at its start into a flat part, held at the segment's start percent, and the rest, by a
// keyframe at most HOLD_SECONDS in, or half the segment. Mutates the plan.
export const holdSegment = (plan: EncounterPlan, ref: PlanEventRef, baseSeconds: number): PlanEventRef | undefined => {
	const segment = healthSegments(plan).find(found => found.index === ref.index);
	if (!segment || segment.end <= segment.start) return undefined;
	const at = segment.start + Math.min(HOLD_SECONDS / baseSeconds, (segment.end - segment.start) / 2);
	plan.bossHealth.push(HealthKeyframe.create({ at, healthPercent: segment.fromPercent }));
	return { kind: 'bossHealth', index: plan.bossHealth.length - 1 };
};

// The sim's knots plus its own start (0 s, 100%) and end (the fight's end, 0%) points. Empty without a keyframe.
const healthCurve = (plan: EncounterPlan): Array<{ at: number; percent: number }> => {
	const knots: Array<{ at: number; percent: number }> = healthKnots(plan);
	if (knots.length === 0) return knots;
	if (knots[0].at > 0) knots.unshift({ at: 0, percent: 100 });
	const last = knots[knots.length - 1];
	if (last.at < 1 && last.percent > 0) knots.push({ at: 1, percent: 0 });
	return knots;
};

// The boss health the curve gives at a fraction of the fight, on the line between the knots around it. 100% without
// a keyframe.
const healthAt = (plan: EncounterPlan, at: number): number => {
	const knots = healthCurve(plan);
	if (knots.length === 0) return 100;
	if (at <= knots[0].at) return knots[0].percent;
	for (let i = 1; i < knots.length; i++) {
		const after = knots[i];
		if (at > after.at) continue;
		const before = knots[i - 1];
		return after.at === before.at ? after.percent : before.percent + ((at - before.at) / (after.at - before.at)) * (after.percent - before.percent);
	}
	return knots[knots.length - 1].percent;
};

// The first fraction of the fight at which the curve is at or below the percent, as `crossing` in
// sim/core/target_health.go reads it. Undefined without a keyframe.
export const healthCrossing = (plan: EncounterPlan, percent: number): number | undefined => {
	const knots = healthCurve(plan);
	const index = knots.findIndex(knot => knot.percent <= percent);
	if (index < 0) return undefined;
	const knot = knots[index];
	if (index === 0 || knot.percent === percent) return knot.at;
	const before = knots[index - 1];
	return before.at + ((before.percent - percent) / (before.percent - knot.percent)) * (knot.at - before.at);
};

// The keyframe a hold across the downtime would cross, if there is one: inside its window, or on its end and lower than
// the health held, which the curve then falls to by the end.
export const holdBlocker = (plan: EncounterPlan, downtimeIndex: number): PlanEventRef | undefined => {
	const downtime = plan.downtimes[downtimeIndex];
	if (!downtime) return undefined;
	const { start: from, end: to } = spanOf(downtime);
	const held = healthAt(plan, from);
	const inside = healthKnots(plan).find(knot => knot.at > from && (knot.at < to || (knot.at === to && knot.percent < held)));
	return inside && { kind: 'bossHealth', index: inside.index };
};

// Holds the boss's health at what the curve gives at the downtime's start, by keyframes at its start and its end.
// Mutates the plan.
export const holdDuringDowntime = (plan: EncounterPlan, downtimeIndex: number): Array<PlanEventRef> => {
	const downtime = plan.downtimes[downtimeIndex];
	if (!downtime || downtime.targetIndex !== 0 || holdBlocker(plan, downtimeIndex)) return [];
	const { start: from, end: to } = spanOf(downtime);
	const healthPercent = healthAt(plan, from);
	plan.bossHealth.push(HealthKeyframe.create({ at: from, healthPercent }), HealthKeyframe.create({ at: to, healthPercent }));
	const last = plan.bossHealth.length - 1;
	return [
		{ kind: 'bossHealth', index: last - 1 },
		{ kind: 'bossHealth', index: last },
	];
};
