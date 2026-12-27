import { RaidSimResult } from '@generated/proto/api';
import { OtherAction } from '@generated/proto/common';
import { buildCastLogs, parseAll } from '@sim/proto/combat_log';
import { MAX_MELEE_RANGE, MIN_RANGED_RANGE } from '@sim/proto/sim_tables_auto_gen';
import { describe, expect, it } from 'vitest';

import {
	boundsOf,
	buildMovementRun,
	castsGoneOff,
	castsUnderWay,
	fieldAt,
	type MovementRun,
	type MovementTrack,
	namesOn,
	pathsOf,
	playerTargetAt,
	positionAt,
	rangeZone,
	targetLaneAt,
	walkingAt,
	yardsAt,
} from './movement';

// Lines as sim/core/movement.go prints them, for the player `p` and its pets, and as the plan prints them for each
// target. Each name is a target, Target 1 first: one that starts with `+` is an add of the plan, and one that starts
// with `-` an encounter target that starts disabled. An add's name opens with its wave's, before a `·`.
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
	const waveNames = [...new Set(targetNames.filter(name => name.includes(' · ')).map(name => name.split(' · ')[0]))];
	const targets = targetNames.map((name, index) => ({
		index,
		name,
		wave: name.includes(' · ') ? { index: waveNames.indexOf(name.split(' · ')[0]), name: name.split(' · ')[0] } : undefined,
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
				[0.00] [p (#1)] Targets Target 1
				[5.00] [Target 1] Walking from 5.00 to 20.00 yards over 2.000s, (0.00, 0.00) to (-15.00, 0.00)
				[20.00] [p (#1)] Targets Target 2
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

// Onyxia's air phase in short: she goes down at 10 s and is back at 20 s, two whelps spawn at 10 s, the first despawning at
// 18 s and the second killed at 15 s, then spawning again at 16 s. A third slot never spawns, and a fourth target starts
// disabled.
const AIR_PHASE = `
	[10.00] [Target 1] Downtime starts (debuffs cleared: true).
	[10.00] [Target 2] Encounter plan: spawns from wave Whelps.
	[10.00] [Target 3] Encounter plan: spawns from wave Whelps.
	[10.00] Encounter plan: wave Whelps spawned 2 adds.
	[15.00] [Target 3] Died (kill credited: true)
	[16.00] [Target 3] Encounter plan: spawns from wave Whelps.
	[18.00] [Target 2] Encounter plan: despawns from wave Whelps.
	[18.00] [Target 2] Died (kill credited: false)
	[20.00] [Target 1] Downtime ends (target back: true).
`;
const TARGETS = ['Onyxia', '+Whelp 1', '+Whelp 2', '+Whelp 3', '-Guard'];
const airPhaseOf = async (text = ''): Promise<MovementRun> => (await runOf(AIR_PHASE + text, 20, 30, TARGETS))!;

describe('the target lanes', () => {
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

	it('holds an add up from its spawn until it despawns or dies, each life of a slot on its own and the last cut at the end of the fight', async () => {
		const run = await airPhaseOf();
		expect(spansOf(run, '+Whelp 1')).toEqual([[10, 18, 'up']]);
		expect(spansOf(run, '+Whelp 2')).toEqual([
			[10, 15, 'up'],
			[16, 30, 'up'],
		]);
		expect(fieldAt(run, 15.5, run.lanes[0]).others.map(({ lane }) => lane)).toEqual([1]);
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
	// Within the 3 yards beside its spot that a target is drawn at most.
	const expectBeside = (spot: { x: number; y: number }, x: number, y: number) => expect(Math.hypot(spot.x - x, spot.y - y)).toBeLessThanOrEqual(3);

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
		expectBeside(fieldAt(run, -5, run.lanes[0]).others[0], 30, -5);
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

	it('draws everyone where they stand on a map that stays put, whomever the player attacks', async () => {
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
		const [boss, guard] = run.lanes;
		const onBoss = fieldAt(run, 5, boss);
		expect(onBoss).toMatchObject({ units: [near(0, -5), near(0, -4)], target: near(0, 0), rings: near(0, 0) });
		expectBeside(onBoss.others[0], 30, -5);
		expect(fieldAt(run, 20, boss)).toEqual({ ...onBoss, units: [near(0, -20), near(0, -4)] });

		const onGuard = fieldAt(run, 5, guard);
		expect(onGuard).toMatchObject({ units: onBoss.units, rings: near(30, -5), others: [near(0, 0)] });
		const { x, y } = onBoss.others[0];
		expect(onGuard.target).toEqual({ x, y });
		expect(yardsAt(run, 20, guard)[0]).toBeCloseTo(Math.hypot(15, 30));
	});

	it("walks an enemy along its way, the player's target included, and shows a fight where only an enemy walks", async () => {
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
		// The rings go along with him, down the field.
		expect(boundsOf(run)).toEqual({ left: -MIN_RANGED_RANGE, right: MIN_RANGED_RANGE, top: -MIN_RANGED_RANGE, bottom: 15 + MIN_RANGED_RANGE });
	});

	it("marks a target's walks in its lane while it is in the fight, and not past its death or into its next life", async () => {
		const run = (await runOf(
			`
				[5.00] [Target 2] Encounter plan: spawns from wave Archers.
				[5.00] [Target 2] Stands at (5.00, 30.00)
				[6.00] [Target 2] Walking from 30.00 to 14.00 yards over 2.000s, (5.00, 30.00) to (5.00, 14.00)
				[8.00] [Target 2] Stands at (5.00, 14.00)
				[10.00] [Target 2] Walking from 14.00 to 30.00 yards over 2.000s, (5.00, 14.00) to (5.00, 30.00)
				[11.00] [Target 2] Died (kill credited: true)
				[11.50] [Target 2] Encounter plan: spawns from wave Archers.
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

	it('draws enemies on one spot beside one another, each as far beside it for the whole run', async () => {
		const run = (await runOf(
			`
				[0.00] [p (#1)] Stands at (5.00, 0.00)
				[5.00] [Target 2] Encounter plan: spawns from wave Whelps.
				[5.00] [Target 2] Walking from 10.31 to 5.00 yards over 5.000s, (0.00, 10.00) to (0.00, 0.00)
				[5.00] [Target 3] Encounter plan: spawns from wave Whelps.
				[5.00] [Target 3] Walking from 10.31 to 5.00 yards over 5.000s, (0.00, 10.00) to (0.00, 0.00)
				[10.00] [Target 2] Stands at (0.00, 0.00)
				[10.00] [Target 3] Stands at (0.00, 0.00)
			`,
			5,
			30,
			['Boss', '+A', '+B'],
		))!;
		const [boss, , second] = run.lanes;
		const drawn = [6, 9.9, 10, 20].map(time => fieldAt(run, time, boss).others.map(({ x, y }) => ({ x: x - positionAt(second, time).y, y })));
		for (const offsets of drawn) expect(offsets).toEqual([near(drawn[0][0].x, drawn[0][0].y), near(drawn[0][1].x, drawn[0][1].y)]);
		const [a, b] = drawn[0];
		for (const [one, other] of [
			[a, b],
			[a, { x: 0, y: 0 }],
			[b, { x: 0, y: 0 }],
		])
			expect(Math.hypot(one.x - other.x, one.y - other.y)).toBeGreaterThan(1);
	});

	it("names each wave once with its number of adds up, under the lowest of them, before the other targets, and leaves out the player's own target and its wave", async () => {
		const run = (await runOf(
			`
				[0.00] [p (#1)] Stands at (5.00, 0.00)
				[5.00] [Target 2] Stands at (0.00, 30.00)
				[5.00] [Target 2] Encounter plan: spawns from wave Whelps.
				[5.00] [Target 3] Stands at (-20.00, 30.00)
				[5.00] [Target 3] Encounter plan: spawns from wave Whelps.
				[5.00] [Target 4] Stands at (0.00, -30.00)
				[5.00] [Target 4] Encounter plan: spawns from wave Guards.
				[10.00] [Target 1] Downtime starts (untargetable)
				[15.00] [Target 3] Encounter plan: despawns from wave Whelps.
			`,
			5,
			30,
			['Boss', '+Whelps · A', '+Whelps · B', '+Guards · C'],
		))!;
		const [boss, whelp] = run.lanes;
		const names = (time: number, target: typeof boss) => namesOn(run, fieldAt(run, time, target), target).map(({ name, count }) => [name, count]);

		expect(names(6, boss)).toEqual([
			['+Whelps', 2],
			['+Guards', 1],
		]);
		const field = fieldAt(run, 6, boss);
		expect(namesOn(run, field, boss)[0].spot).toEqual(near(field.others[1].x, field.others[1].y));
		expect(names(6, whelp)).toEqual([
			['+Guards', 1],
			['Boss', 1],
		]);
		expect(names(12, whelp)).toEqual([['+Guards', 1]]);
		expect(names(16, boss)).toEqual([
			['+Whelps', 1],
			['+Guards', 1],
		]);
	});

	it('walks an add in from where it spawns, as any enemy that walks, and fits the field to it', async () => {
		const run = (await runOf(
			`
				[0.00] [p (#1)] Stands at (5.00, 0.00)
				[5.00] [Target 2] Stands at (0.00, -40.00)
				[5.00] [Target 2] Encounter plan: spawns from wave Whelps.
				[5.00] [Target 2] Walking from 40.31 to 5.00 yards over 5.000s, (0.00, -40.00) to (0.00, 0.00)
				[10.00] [Target 2] Stopped walking at 5.00 yards
				[10.00] [Target 2] Stands at (0.00, 0.00)
			`,
			5,
			30,
			['Boss', '+Whelp'],
		))!;
		const add = run.lanes[1];
		expect(add.spans).toEqual([{ start: 5, end: 30, state: 'up' }]);
		expect(add.walks).toEqual([{ start: 5, end: 10 }]);
		expect([5, 7, 10].map(time => positionAt(add, time))).toEqual([near(0, -40), near(0, -24), near(0, 0)]);
		expect(boundsOf(run)).toEqual({ left: -43, right: MIN_RANGED_RANGE, top: -MIN_RANGED_RANGE, bottom: MIN_RANGED_RANGE });
		expect(run.reach).toBe(MIN_RANGED_RANGE);
	});
});

describe("the player's target", () => {
	const spansOf = (run: MovementRun) => run.playerTargets.map(stretch => [stretch.start, stretch.end, stretch.index]);

	it('follows the lines that name it, from the prepull until the next one or until the target dies', async () => {
		const run = await airPhaseOf(`
			[-5.00] [p (#1)] Dynamic stat change: {"DodgeRating": 12.000,}
			[0.00] [p (#1)] Targets Target 1
			[10.00] [p (#1)] Targets Target 3
			[14.50] [p (#1)] Targets Target 2
		`);
		expect(spansOf(run)).toEqual([
			[-5, 10, 0],
			[10, 14.5, 2],
			[14.5, 18, 1],
		]);
		expect([-3, 13, 20].map(time => playerTargetAt(run, time))).toEqual([0, 2, null]);
	});

	it('comes back with a target the player stayed on through its downtime, which no line tells', async () => {
		const run = (await runOf(
			`
				[0.00] [p (#1)] Targets Target 1
				[5.00] [Target 1] Downtime starts (debuffs cleared: false).
				[8.00] [Target 1] Downtime ends (target back: true).
			`,
			20,
			30,
			['Boss'],
		))!;
		expect(spansOf(run)).toEqual([
			[0, 5, 0],
			[8, 30, 0],
		]);
	});

	it('is none while the player is on a friend', async () => {
		const run = await airPhaseOf(`
			[0.00] [p (#1)] Targets Target 1
			[4.00] [p (#1)] Targets Player (#2)
			[7.00] [p (#1)] Targets Target 1
		`);
		expect(spansOf(run).slice(0, 2)).toEqual([
			[0, 4, 0],
			[7, 10, 0],
		]);
	});

	it("measures distances to the player's target, else to the first target in the fight", async () => {
		const run = await airPhaseOf('[11.00] [p (#1)] Targets Target 3');
		expect(targetLaneAt(run, 5)?.name).toBe('Onyxia');
		expect(targetLaneAt(run, 12)?.name).toBe('+Whelp 2');
		expect(targetLaneAt(run, 15.5)?.name).toBe('+Whelp 1');
		expect(fieldAt(run, 12, targetLaneAt(run, 12)).others.map(({ lane }) => lane)).toEqual([0, 1]);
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
