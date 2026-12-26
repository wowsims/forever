import { RaidSimResult } from '@generated/proto/api';
import { OtherAction } from '@generated/proto/common';
import { buildCastLogs, parseAll } from '@sim/proto/combat_log';
import { MAX_MELEE_RANGE, MIN_RANGED_RANGE } from '@sim/proto/sim_tables_auto_gen';
import { describe, expect, it } from 'vitest';

import {
	buildMovementRun,
	castsGoneOff,
	castsUnderWay,
	centerLaneAt,
	fieldAt,
	type MovementRun,
	type MovementTrack,
	pathsOf,
	playerTargetAt,
	positionAt,
	rangeZone,
	walkingAt,
	yardsAt,
} from './movement';

// Lines as sim/core/movement.go prints them, for the player `p` and its pets, and as the plan prints them for each
// target. Each name is a target, Target 1 first: one that starts with `+` is an add of the plan, and one that starts
// with `-` an encounter target that starts disabled.
const runOf = async (text: string, playerStartYards = 20, duration = 30, targetNames: Array<string> = []): Promise<MovementRun | null> => {
	const logs = await parseAll(RaidSimResult.create({ logs: text.trim().replace(/^\s+/gm, '') }));
	const petNames = [...new Set(logs.filter(log => log.source?.isPet).map(log => log.source!.name))];
	const playerLogs = logs.filter(log => log.source && !log.source.isPet && !log.source.isTarget);
	const player = {
		name: 'p',
		logs: playerLogs,
		castLogs: buildCastLogs(playerLogs),
		pets: [...petNames, 'Idle'].map(name => ({ name, logs: logs.filter(log => log.source?.isPet && log.source.name === name) })),
	};
	const targets = targetNames.map((name, index) => ({
		index,
		name,
		upAtStart: !/^[+-]/.test(name),
		logs: logs.filter(log => log.source?.isTarget && log.source.index === index),
	}));
	return buildMovementRun({ player, playerStartYards, logs, duration, deadZone: true, targets });
};

// The yards from its target of a unit whose log states no spots, which lie on X.
const yardsOf = (track: MovementTrack, time: number): number => positionAt(track, time).x;

const trackOf = async (text: string): Promise<MovementTrack> => (await runOf(text))!.tracks[0];

describe('buildMovementRun', () => {
	it('moves a unit along its walk and leaves it where the walk ended, the prepull included', async () => {
		const track = await trackOf(`
			[-19.00] [p (#1)] Walking from 12.00 to 25.00 yards over 2.000s
			[-17.00] [p (#1)] Stopped walking at 25.00 yards
		`);
		expect(yardsOf(track, -19)).toBe(12);
		expect(yardsOf(track, -18)).toBeCloseTo(18.5);
		expect(yardsOf(track, -17)).toBe(25);
		expect(yardsOf(track, 10)).toBe(25);
	});

	it('stands a unit where its first walk sets off until that walk starts', async () => {
		const track = await trackOf('[3.00] [p (#1)] Walking from 12.00 to 4.00 yards over 1.000s');
		expect(yardsOf(track, -5)).toBe(12);
		expect(yardsOf(track, 3)).toBe(12);
	});

	it('takes a replaced walk over from where the unit is when the new walk starts', async () => {
		// A speed change mid-walk: the second line walks on from the current position to the same spot, slower.
		const track = await trackOf(`
			[0.00] [p (#1)] Walking from 4.00 to 12.00 yards over 1.000s
			[0.50] [p (#1)] Walking from 8.00 to 12.00 yards over 0.800s
			[1.30] [p (#1)] Stopped walking at 12.00 yards
		`);
		expect(yardsOf(track, 0.25)).toBeCloseTo(6);
		expect(yardsOf(track, 1)).toBeCloseTo(10.5);
		expect(yardsOf(track, 1.3)).toBe(12);
	});

	it('leaves a unit where an early stop catches it', async () => {
		const track = await trackOf(`
			[2.00] [p (#1)] Walking from 12.00 to 4.00 yards over 1.000s
			[2.25] [p (#1)] Stopped walking at 10.00 yards
		`);
		expect(yardsOf(track, 2.1)).toBeCloseTo(11.2);
		expect(yardsOf(track, 2.25)).toBe(10);
		expect(yardsOf(track, 2.9)).toBe(10);
	});

	it('keeps a unit on the spot through a timed walk in place', async () => {
		const track = await trackOf(`
			[5.00] [p (#1)] Walking from 10.00 to 10.00 yards over 2.000s
			[7.00] [p (#1)] Stopped walking at 10.00 yards
		`);
		expect(yardsOf(track, 6)).toBe(10);
	});

	it('starts the run at its first line and ends it with the fight', async () => {
		const run = (await runOf('[-19.00] [p (#1)] Walking from 12.00 to 25.00 yards over 1.857s', 12, 180))!;
		expect(run.start).toBe(-19);
		expect(run.end).toBe(180);
		expect((await runOf('[2.00] [p (#1)] Walking from 12.00 to 4.00 yards over 1.000s'))!.start).toBe(0);
	});

	it('tracks each pet that walked on its own, after the player', async () => {
		const run = (await runOf(`
			[-1.00] [p (#1)] Walking from 12.00 to 25.00 yards over 1.000s
			[0.00] [p (#1) - Cat] Walking from 12.00 to 4.00 yards over 0.555s
			[0.56] [p (#1) - Cat] Stopped walking at 4.00 yards
		`))!;
		expect(run.tracks.map(track => [track.name, track.isPet])).toEqual([
			['p', false],
			['Cat', true],
		]);
		const [player, cat] = run.tracks;
		expect(yardsOf(player, 1)).toBe(25);
		expect(yardsOf(cat, -1)).toBe(12);
		expect(yardsOf(cat, 1)).toBe(4);
	});

	it('stands a player who never walks at its start distance while a pet walks', async () => {
		const run = (await runOf('[0.00] [p (#1) - Cat] Walking from 25.00 to 4.00 yards over 3.000s', 25))!;
		expect(run.tracks.map(track => track.name)).toEqual(['p', 'Cat']);
		expect(run.tracks[0].legs).toEqual([]);
		expect(yardsOf(run.tracks[0], 10)).toBe(25);
	});

	it('has nothing to draw when no unit walked', async () => {
		expect(await runOf('[1.00] [p (#1)] Dynamic stat change: {"DodgeRating": 12.000,}')).toBeNull();
	});

	it('reaches the farthest any unit stands, and never short of the ranged breakpoint', async () => {
		expect((await runOf('[0.00] [p (#1)] Walking from 30.00 to 4.00 yards over 3.000s'))!.reach).toBe(30);
		expect((await runOf('[0.00] [p (#1)] Walking from 4.00 to 3.00 yards over 0.100s'))!.reach).toBe(MIN_RANGED_RANGE);
	});
});

describe('pathsOf', () => {
	it('runs flat while a unit stands and along each walk while it moves', async () => {
		const run = (await runOf(`
			[-5.00] [p (#1)] Dynamic stat change: {"DodgeRating": 12.000,}
			[2.00] [p (#1)] Walking from 12.00 to 4.00 yards over 1.000s
			[2.25] [p (#1)] Stopped walking at 10.00 yards
		`))!;
		expect(pathsOf(run)).toEqual([
			[
				[
					{ time: -5, yards: 12 },
					{ time: 2, yards: 12 },
					{ time: 2.25, yards: 10 },
					{ time: 30, yards: 10 },
				],
			],
		]);
	});

	it('follows the distance to a target that walks away and to the next one the player attacks', async () => {
		const run = (await runOf(
			`
				[0.00] [p (#1)] Stands at (5.00, 0.00)
				[0.00] [Target 2] Stands at (5.00, 30.00)
				[5.00] [Target 1] Walking from 5.00 to 20.00 yards over 2.000s, (0.00, 0.00) to (-15.00, 0.00)
				[5.00] [p (#1)] [Target 1] {OtherID: 3, Tag: 1} Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)
				[20.00] [p (#1)] [Target 2] {OtherID: 3, Tag: 1} Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)
			`,
			5,
			30,
			['Boss', 'Guard'],
		))!;
		const yardsNear = (time: number) => pathsOf(run)[0][0].find(point => point.time >= time - 0.01)!.yards;
		expect([1, 6, 10, 25].map(yardsNear)).toEqual([5, 12.5, 20, 30].map(yards => expect.closeTo(yards)));
	});
});

describe('rangeZone', () => {
	it('puts a unit in melee range up to the melee breakpoint, at range from the ranged one, and in the dead zone between', () => {
		expect(rangeZone(MAX_MELEE_RANGE, true)).toBe('melee');
		expect(rangeZone(MAX_MELEE_RANGE + 0.01, true)).toBe('dead_zone');
		expect(rangeZone(MIN_RANGED_RANGE - 0.01, true)).toBe('dead_zone');
		expect(rangeZone(MIN_RANGED_RANGE, true)).toBe('ranged');
	});

	it('has no dead zone for a player whose weapon fires from anywhere', () => {
		expect(rangeZone(MAX_MELEE_RANGE, false)).toBe('melee');
		expect(rangeZone(MAX_MELEE_RANGE + 0.01, false)).toBe('ranged');
	});
});

describe('the casts', () => {
	// A walk so the run builds, the walk's own Move cast, which is no cast the player sees, an Auto Shot windup that goes
	// off, one a move cancels, and an instant melee swing.
	const CASTS = `
		[0.00] [p (#1)] Walking from 20.00 to 13.00 yards over 1.000s
		[0.00] [p (#1)] Casting {OtherID: 20} (Cost = 0.000, Cast Time = 0s, GCD = 0s, Effective Time = 0s)
		[0.00] [p (#1)] Completed cast {OtherID: 20}
		[1.00] [p (#1)] Stopped walking at 13.00 yards
		[2.00] [p (#1)] Casting {OtherID: 4} (Cost = 0.000, Cast Time = 500ms, GCD = 0s, Effective Time = 500ms)
		[2.50] [p (#1)] Completed cast {OtherID: 4}
		[3.00] [p (#1)] Casting {OtherID: 4} (Cost = 0.000, Cast Time = 434ms, GCD = 0s, Effective Time = 434ms)
		[3.20] [p (#1)] Cancelled {OtherID: 4} after 200ms
		[4.00] [p (#1)] Casting {OtherID: 3, Tag: 1} (Cost = 0.000, Cast Time = 0s, GCD = 0s, Effective Time = 0s)
		[4.00] [p (#1)] Completed cast {OtherID: 3, Tag: 1}
	`;

	it('keeps the player casts but its walks, a cancelled one ending where it stopped', async () => {
		const run = (await runOf(CASTS))!;
		expect(run.casts.map(cast => [cast.actionId.otherId, cast.start, cast.end, cast.completed])).toEqual([
			[OtherAction.OtherActionShoot, 2, 2.5, true],
			[OtherAction.OtherActionShoot, 3, 3.2, false],
			[OtherAction.OtherActionAttack, 4, 4, true],
		]);
	});

	it('shows a cast under way from its start until it goes off or stops, and never an instant', async () => {
		const run = (await runOf(CASTS))!;
		expect(castsUnderWay(run, 2.25).map(cast => cast.start)).toEqual([2]);
		expect(castsUnderWay(run, 2.5)).toEqual([]);
		expect(castsUnderWay(run, 3.1).map(cast => cast.start)).toEqual([3]);
		expect(castsUnderWay(run, 3.2)).toEqual([]);
		expect(castsUnderWay(run, 4)).toEqual([]);
	});

	it('lists the casts that went off within the span, the latest first, and never a cancelled one', async () => {
		const run = (await runOf(CASTS))!;
		expect(castsGoneOff(run, 4.5, 3).map(cast => cast.end)).toEqual([4, 2.5]);
		expect(castsGoneOff(run, 4.5, 1).map(cast => cast.end)).toEqual([4]);
		expect(castsGoneOff(run, 1.5, 3)).toEqual([]);
	});
});

// Onyxia's air phase in short: she goes down at 10 s and is back at 20 s, two whelps spawn at 10 s, the first walking in
// for 4 s and despawning at 18 s, the second in reach at once and killed at 15 s, then spawning again at 16 s to walk in
// past the fight's end. A third slot never spawns, and a fourth target starts disabled.
const AIR_PHASE = `
	[10.00] [Target 1] Downtime starts (debuffs cleared: true).
	[10.00] [Target 2] Encounter plan: spawns from wave Whelps, walking in for 4.000s.
	[10.00] [Target 3] Encounter plan: spawns from wave Whelps, walking in for 0.000s.
	[10.00] Encounter plan: wave Whelps spawned 2 adds.
	[14.00] [Target 2] Encounter plan: in melee reach after walking in.
	[15.00] [Target 3] Died (kill credited: true)
	[16.00] [Target 3] Encounter plan: spawns from wave Whelps, walking in for 20.000s.
	[18.00] [Target 2] Encounter plan: despawns from wave Whelps.
	[18.00] [Target 2] Died (kill credited: false)
	[20.00] [Target 1] Downtime ends (target back: true).
`;
const TARGETS = ['Onyxia', '+Whelp 1', '+Whelp 2', '+Whelp 3', '-Guard'];
const airPhaseOf = async (text = ''): Promise<MovementRun> => (await runOf(AIR_PHASE + text, 20, 30, TARGETS))!;

describe('the target lanes', () => {
	// The other targets at `time` with the first lane in the middle, at their yards from it.
	const targetsOf = (run: MovementRun, time: number) =>
		fieldAt(run, time, run.lanes[0]).targets.map(({ lane, state, x, y }) => ({ lane, state, yards: Math.hypot(x, y) }));
	const spansOf = (run: MovementRun, name: string) => run.lanes.find(lane => lane.name === name)?.spans.map(span => [span.start, span.end, span.state]);

	it('keeps a lane for each target in the fight at some point, in target order', async () => {
		const run = await airPhaseOf();
		expect(run.lanes.map(lane => [lane.index, lane.name])).toEqual([
			[0, 'Onyxia'],
			[1, '+Whelp 1'],
			[2, '+Whelp 2'],
		]);
	});

	it('puts an encounter target down through its downtime and up from the start until then', async () => {
		expect(spansOf(await airPhaseOf(), 'Onyxia')).toEqual([
			[0, 10, 'up'],
			[10, 20, 'down'],
			[20, 30, 'up'],
		]);
	});

	it('keeps a target down until the last of its downtimes that run at once ends', async () => {
		const run = (await runOf(
			`
				[5.00] [Target 1] Downtime starts (debuffs cleared: false).
				[8.00] [Target 1] Downtime starts (debuffs cleared: false).
				[9.00] [Target 1] Downtime ends (target back: false).
				[12.00] [Target 1] Downtime ends (target back: true).
			`,
			20,
			30,
			['Boss'],
		))!;
		expect(spansOf(run, 'Boss')).toEqual([
			[0, 5, 'up'],
			[5, 12, 'down'],
			[12, 30, 'up'],
		]);
	});

	it('walks an add in from its spawn to melee reach, then holds it up until it despawns', async () => {
		expect(spansOf(await airPhaseOf(), '+Whelp 1')).toEqual([
			[10, 14, 'walking_in'],
			[14, 18, 'up'],
		]);
	});

	it('gives each life of a slot its own spans, one with no walk-in up from its spawn, and the last cut at the end of the fight', async () => {
		expect(spansOf(await airPhaseOf(), '+Whelp 2')).toEqual([
			[10, 15, 'up'],
			[16, 30, 'walking_in'],
		]);
	});

	it('draws an add walking in from the edge of the field to its spot, and one in reach at its spot', async () => {
		const run = await airPhaseOf();
		expect(targetsOf(run, 12).map(target => [target.lane, target.state, target.yards])).toEqual([
			[1, 'walking_in', expect.closeTo((run.reach + MAX_MELEE_RANGE) / 2)],
			[2, 'up', expect.closeTo(MAX_MELEE_RANGE)],
		]);
		expect(targetsOf(run, 15.5).map(target => target.lane)).toEqual([1]);
		// The second life's walk-in outlasts the fight, so it is still on its way at the end.
		expect(targetsOf(run, 26).map(target => target.yards)).toEqual([expect.closeTo((run.reach + MAX_MELEE_RANGE) / 2)]);
	});

	it("brings an encounter's own add in on its spawn and out on its death, each time", async () => {
		const run = (await runOf(
			`
				[5.00] [Target 2] Spawned Remnant of Umbrinoth
				[9.00] [Target 2] Died (kill credited: false)
				[12.00] [Target 2] Spawned Remnant of Umbrinoth
			`,
			20,
			30,
			['Umbrinoth', '-Remnant'],
		))!;
		expect(spansOf(run, '-Remnant')).toEqual([
			[5, 9, 'up'],
			[12, 30, 'up'],
		]);
	});

	it('has something to draw with no walk when a target comes, goes or goes down', async () => {
		expect(await runOf('[5.00] [Target 1] Downtime starts (debuffs cleared: false).', 20, 30, ['Boss'])).not.toBeNull();
		expect(await runOf('[30.00] [Target 1] Died (kill credited: true)', 20, 30, ['Boss'])).toBeNull();
	});
});

// Fights whose enemies stand apart or walk: each unit's lines state its spots.
describe('a fight that states its spots', () => {
	const near = (x: number, y: number) => ({ x: expect.closeTo(x), y: expect.closeTo(y) });
	const spotsOf = (run: MovementRun, time: number, center = run.lanes[0]) => {
		const { units, targets } = fieldAt(run, time, center);
		return { units, targets: targets.map(({ x, y }) => ({ x, y })) };
	};

	it('stands an enemy on its first spot from the prepull on', async () => {
		const run = (await runOf(
			`
				[-5.00] [p (#1)] Walking from 12.00 to 5.00 yards over 1.000s, (12.00, 0.00) to (5.00, 0.00)
				[0.00] [Target 2] Stands at (5.00, 30.00)
			`,
			12,
			30,
			['Boss', 'Guard'],
		))!;
		expect(spotsOf(run, -5).targets).toEqual([near(30, -5)]);
	});

	it('draws a pet and its line while it is out: one up at the pull from the prepull on, one summoned later until it is dismissed', async () => {
		const run = (await runOf(
			`
				[-5.00] [p (#1)] Walking from 12.00 to 5.00 yards over 1.000s, (12.00, 0.00) to (5.00, 0.00)
				[0.00] [p (#1) - Cat] Stands at (4.00, 0.00)
				[0.00] [p (#1) - Cat] Pet summoned
				[10.00] [p (#1) - Hawk] Stands at (3.00, 0.00)
				[10.00] [p (#1) - Hawk] Pet summoned
				[15.00] [p (#1) - Hawk] Pet dismissed
				[20.00] [p (#1) - Hawk] Stands at (3.00, 0.00)
				[20.00] [p (#1) - Hawk] Pet summoned
			`,
			12,
			30,
			['Boss'],
		))!;
		const drawn = (time: number) => fieldAt(run, time, run.lanes[0]).units.map(unit => unit !== null);
		expect([-5, 5, 12, 17, 25].map(drawn)).toEqual([
			[true, true, false],
			[true, true, false],
			[true, true, true],
			[true, true, false],
			[true, true, true],
		]);
		const [player, cat, hawk] = pathsOf(run).map(stretches => stretches.map(points => [points[0].time, points[points.length - 1].time]));
		expect([player, cat]).toEqual([[[-5, 30]], [[-5, 30]]]);
		expect(hawk).toEqual([
			[expect.closeTo(10, 0), expect.closeTo(15, 0)],
			[expect.closeTo(20, 0), 30],
		]);
	});

	it('draws everyone where they stand, with the player straight up from the middle, and an enemy stays put as the player walks', async () => {
		const run = (await runOf(
			`
				[0.00] [p (#1)] Stands at (5.00, 0.00)
				[0.00] [p (#1) - Cat] Stands at (4.00, 0.00)
				[0.00] [p (#1) - Cat] Pet summoned
				[0.00] [Target 1] Stands at (0.00, 0.00)
				[0.00] [Target 2] Stands at (5.00, 30.00)
				[10.00] [p (#1)] Walking from 5.00 to 20.00 yards over 2.143s, (5.00, 0.00) to (20.00, 0.00)
				[12.14] [p (#1)] Stopped walking at 20.00 yards
				[12.14] [p (#1)] Stands at (20.00, 0.00)
			`,
			5,
			30,
			['Boss', 'Guard'],
		))!;
		expect(spotsOf(run, 5)).toEqual({ units: [near(0, -5), near(0, -4)], targets: [near(30, -5)] });
		expect(spotsOf(run, 20)).toEqual({ units: [near(0, -20), near(0, -4)], targets: [near(30, -5)] });
		// The same spots seen from the guard, whom the boss stands behind on the player's left.
		expect(spotsOf(run, 5, run.lanes[1])).toEqual({ units: [near(0, -30), near(-1, -30)], targets: [near(-5, -30)] });
		expect(yardsAt(run, 20, run.lanes[1])[0]).toBeCloseTo(Math.hypot(15, 30));
	});

	it('walks an enemy along its way, the one in the middle included, and shows a fight where only an enemy walks', async () => {
		const run = (await runOf(
			`
				[0.00] [p (#1)] Stands at (5.00, 0.00)
				[5.00] [Target 1] Walking from 5.00 to 20.00 yards over 2.000s, (0.00, 0.00) to (-15.00, 0.00)
				[7.00] [Target 1] Stands at (-15.00, 0.00)
			`,
			5,
			30,
			['Boss'],
		))!;
		expect([5, 6, 7, 20].map(time => yardsAt(run, time, run.lanes[0])[0])).toEqual([5, 12.5, 20, 20]);
		expect(run.reach).toBeCloseTo(20);
	});

	it("marks a target's walks in its lane while it is in the fight, and not past its death or into its next life", async () => {
		const run = (await runOf(
			`
				[5.00] [Target 2] Encounter plan: spawns from wave Archers, walking in for 0.000s.
				[5.00] [Target 2] Stands at (5.00, 30.00)
				[6.00] [Target 2] Walking from 30.00 to 14.00 yards over 2.000s, (5.00, 30.00) to (5.00, 14.00)
				[8.00] [Target 2] Stands at (5.00, 14.00)
				[10.00] [Target 2] Walking from 14.00 to 30.00 yards over 2.000s, (5.00, 14.00) to (5.00, 30.00)
				[11.00] [Target 2] Died (kill credited: true)
				[11.50] [Target 2] Encounter plan: spawns from wave Archers, walking in for 0.000s.
				[11.50] [Target 2] Stands at (5.00, 30.00)
			`,
			5,
			30,
			['Boss', '+Archer'],
		))!;
		expect(run.lanes.map(lane => lane.walks)).toEqual([
			[],
			[
				{ start: 6, end: 8 },
				{ start: 10, end: 11 },
			],
		]);
	});

	it('leaves an enemy where a stop catches it, off the line of the player, and puts it where it stands on a new life', async () => {
		const run = (await runOf(
			`
				[0.00] [Target 2] Stands at (5.00, 30.00)
				[10.00] [Target 2] Walking from 30.00 to 5.00 yards over 3.125s, (5.00, 30.00) to (5.00, 5.00)
				[11.00] [Target 2] Stopped walking at 22.00 yards
				[20.00] [Target 2] Stands at (13.00, 12.00)
			`,
			5,
			30,
			['Boss', 'Guard'],
		))!;
		expect(positionAt(run.lanes[1], 15)).toEqual(near(5, 22));
		expect(positionAt(run.lanes[1], 25)).toEqual({ x: 13, y: 12 });
	});

	it('fans enemies on one spot out around it, and draws one that stands alone on its own', async () => {
		const adds = [2, 3, 4].map(target => `[5.00] [Target ${target}] Encounter plan: spawns from wave Archers, walking in for 0.000s.`);
		const stands = [2, 3, 4].map(target => `[5.00] [Target ${target}] Stands at (5.00, ${target === 4 ? '20.00' : '30.00'})`);
		const run = (await runOf(['[0.00] [p (#1)] Stands at (5.00, 0.00)', ...adds, ...stands].join('\n'), 5, 30, ['Boss', '+A', '+B', '+C']))!;
		const [first, second, alone] = spotsOf(run, 6).targets;
		expect(alone).toEqual(near(20, -5));
		for (const { x, y } of [first, second]) expect(Math.hypot(x - 30, y + 5)).toBeCloseTo(MAX_MELEE_RANGE);
		expect(Math.hypot(first.x - second.x, first.y - second.y)).toBeGreaterThan(1);
	});

	it('brings an add that walks in from the edge of the field to its spot', async () => {
		const run = (await runOf(
			`
				[0.00] [p (#1)] Stands at (5.00, 0.00)
				[5.00] [Target 2] Encounter plan: spawns from wave Archers, walking in for 4.000s.
				[5.00] [Target 2] Stands at (0.00, 30.00)
				[9.00] [Target 2] Encounter plan: in place after walking in.
			`,
			5,
			30,
			['Boss', '+Archer'],
		))!;
		expect(run.reach).toBeGreaterThan(30);
		expect(spotsOf(run, 5).targets).toEqual([near(run.reach, 0)]);
		expect(spotsOf(run, 7).targets).toEqual([near((run.reach + 30) / 2, 0)]);
		expect(spotsOf(run, 9).targets).toEqual([near(30, 0)]);
	});
});

describe("the player's target", () => {
	// The player's melee swing on a target, and Whirlwind on several at once.
	const swing = (time: number, target: number) =>
		`[${time.toFixed(2)}] [p (#1)] [Target ${target}] {OtherID: 3, Tag: 1} Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)`;
	const area = (time: number, targets: Array<number>) =>
		targets
			.map(target => `[${time.toFixed(2)}] [p (#1)] [Target ${target}] {OtherID: 3, Tag: 2} Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)`)
			.join('\n');

	it('follows the target the player hits alone, and marks each switch', async () => {
		const run = await airPhaseOf([swing(1, 1), swing(3, 1), swing(11, 3), swing(12, 3), swing(14.5, 2)].join('\n'));
		expect(run.playerTargets.map(stretch => [stretch.start, stretch.end, stretch.index])).toEqual([
			[1, 10, 0],
			[11, 14.5, 2],
			[14.5, 18, 1],
		]);
		expect(playerTargetAt(run, 0.5)).toBeNull();
		expect(playerTargetAt(run, 5)).toBe(0);
		expect(playerTargetAt(run, 10.5)).toBeNull();
		expect(playerTargetAt(run, 13)).toBe(2);
		expect(playerTargetAt(run, 20)).toBeNull();
	});

	it('learns nothing from a moment that hits several targets, a periodic tick or a pet', async () => {
		const run = await airPhaseOf(
			[
				swing(11, 2),
				area(12, [2, 3]),
				'[13.00] [p (#1)] [Target 3] {OtherID: 3, Tag: 3} tick Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)',
				'[13.50] [p (#1) - Cat] [Target 3] {OtherID: 3, Tag: 1} Hit for 10.000 damage (SpellSchool: 1). (Threat: 10.000)',
			].join('\n'),
		);
		expect(run.playerTargets.map(stretch => [stretch.start, stretch.end, stretch.index])).toEqual([[11, 18, 1]]);
	});

	it("draws the player's target in the middle, else the first target in the fight", async () => {
		const run = await airPhaseOf(swing(11, 3));
		expect(centerLaneAt(run, 5)?.name).toBe('Onyxia');
		expect(centerLaneAt(run, 12)?.name).toBe('+Whelp 2');
		expect(centerLaneAt(run, 15.5)?.name).toBe('+Whelp 1');
		expect(fieldAt(run, 12, centerLaneAt(run, 12)).targets.map(target => target.lane)).toEqual([0, 1]);
	});
});

describe("the player's walks", () => {
	it('shades every walk, a walk in place included, and joins walks that follow on', async () => {
		const run = (await runOf(`
			[2.00] [p (#1)] Walking from 20.00 to 20.00 yards over 3.000s
			[5.00] [p (#1)] Stopped walking at 20.00 yards
			[8.00] [p (#1)] Walking from 20.00 to 13.00 yards over 1.000s
			[8.50] [p (#1)] Walking from 16.50 to 13.00 yards over 1.000s
			[9.50] [p (#1)] Stopped walking at 13.00 yards
		`))!;
		expect(run.walks).toEqual([
			{ start: 2, end: 5 },
			{ start: 8, end: 9.5 },
		]);
		expect(yardsOf(run.tracks[0], 3)).toBe(20);
		expect(walkingAt(run, 3)).toBe(true);
		expect(walkingAt(run, 5)).toBe(false);
		expect(walkingAt(run, 9)).toBe(true);
	});
});
