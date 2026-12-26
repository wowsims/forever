import { OtherAction } from '@generated/proto/common';
import { ActionId } from '@sim/proto/action_id';
import type { Meta, StoryObj } from '@storybook/react-vite';

import type { LaneSpan, Leg, MovementRun, TargetLane } from '../../model/movement/movement';
import { MovementView } from './Movement';

// A melee weave, walked at 7 yd per second. The cat runs in at the pull and stays in melee range.
const onX = (x: number) => ({ x, y: 0 });
const walk = (start: number, from: number, to: number): Leg => ({ start, end: start + Math.abs(to - from) / 7, from: onX(from), to: onX(to) });

const weaveLegs: Array<Leg> = [walk(-19, 12, 25), walk(-2, 25, 12)];
for (let at = 2; at < 56; at += 6) weaveLegs.push(walk(at, 12, 4), walk(at + 2.5, 4, 12));

const weave: MovementRun = {
	start: -19,
	end: 60,
	spots: false,
	reach: 25,
	deadZone: true,
	casts: [],
	tracks: [
		{ name: 'Player', isPet: false, startSpot: onX(12), legs: weaveLegs, out: [{ start: -19, end: 60 }] },
		{ name: 'Cat', isPet: true, startSpot: onX(12), legs: [walk(0, 12, 4)], out: [{ start: -19, end: 60 }] },
	],
	walks: weaveLegs.map(leg => ({ start: leg.start, end: leg.end })),
	lanes: [{ index: 0, name: 'Target 1', startSpot: onX(0), legs: [], spans: [{ start: -19, end: 60, state: 'up', walkIn: 0 }], walks: [] }],
	playerTargets: [{ start: 0, end: 60, index: 0 }],
};

const span = (start: number, end: number, state: LaneSpan['state'], walkIn = 0): LaneSpan => ({ start, end, state, walkIn });

// An air phase at a melee player's spot: Onyxia goes down at 20 s and comes back at 50 s. Four whelps spawn at 22 s
// and walk in for 7 s, and the player takes them one by one as Onyxia is gone, with a plan move from 35 s to 38 s.
const whelp = (number: number, diesAt: number): TargetLane => ({
	index: number,
	name: `Whelps · Onyxian Whelp ${number}`,
	startSpot: onX(0),
	legs: [],
	spans: [span(22, 29, 'walking_in', 7), span(29, diesAt, 'up')],
	walks: [],
});
const airPhase: MovementRun = {
	start: 0,
	end: 60,
	spots: false,
	reach: 11.67,
	deadZone: false,
	casts: [],
	tracks: [{ name: 'Player', isPet: false, startSpot: onX(4), legs: [{ start: 35, end: 38, from: onX(4), to: onX(4) }], out: [{ start: 0, end: 60 }] }],
	walks: [{ start: 35, end: 38 }],
	lanes: [
		{ index: 0, name: 'Onyxia', startSpot: onX(0), legs: [], spans: [span(0, 20, 'up'), span(20, 50, 'down'), span(50, 60, 'up')], walks: [] },
		whelp(1, 36),
		whelp(2, 42),
		whelp(3, 47),
		whelp(4, 55),
	],
	playerTargets: [
		{ start: 0, end: 20, index: 0 },
		{ start: 29.5, end: 36, index: 1 },
		{ start: 36.5, end: 42, index: 2 },
		{ start: 42.5, end: 47, index: 3 },
		{ start: 47.5, end: 50.5, index: 4 },
		{ start: 50.5, end: 60, index: 0 },
	],
};

const meta = {
	title: 'Features/Results/Movement/Movement',
	component: MovementView,
	tags: ['autodocs'],
	args: { run: weave, targetName: 'Target 1', active: true },
	argTypes: { run: { control: false } },
} satisfies Meta<typeof MovementView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Weave: Story = {};

export const NoWalks: Story = { args: { run: null } };

const shoot = ActionId.fromOtherId(OtherAction.OtherActionShoot);

// At the slider's start an Auto Shot windup is half done, and the one before it went off 0.6 s earlier.
export const Casting: Story = {
	args: {
		run: {
			...weave,
			start: -1,
			casts: [
				{ actionId: shoot, start: -2.1, end: -1.6, castTime: 0.5, completed: true },
				{ actionId: shoot, start: -1.25, end: -0.75, castTime: 0.5, completed: true },
			],
		},
	},
};

// Opens at 26 s, with the whelps walking in around Onyxia, who is down.
export const Adds: Story = { args: { run: { ...airPhase, start: 26 }, targetName: 'Onyxia' } };

// Everyone where they stand: the boss is running off, the caster stands still, and three archers spawned 30 yards
// to the caster's side, two of them on one spot. The cat leaves at 40 s. The view opens as the first archer has walked half way to the caster.
const at = (x: number, y: number) => ({ x, y });
const archer = (number: number, legs: Array<Leg>, y = 30): TargetLane => ({
	index: number,
	name: `Archers · Archer ${number}`,
	startSpot: at(12, y),
	legs,
	spans: [span(15, 60, 'up')],
	walks: legs,
});
const apart: MovementRun = {
	start: 21.5,
	end: 60,
	spots: true,
	reach: 40,
	deadZone: false,
	casts: [],
	tracks: [
		{ name: 'Player', isPet: false, startSpot: onX(12), legs: [], out: [{ start: 0, end: 60 }] },
		{ name: 'Cat', isPet: true, startSpot: onX(-12), legs: [], out: [{ start: 0, end: 40 }] },
	],
	walks: [],
	lanes: [
		{
			index: 0,
			name: 'Boss',
			startSpot: onX(0),
			legs: [{ start: 21, end: 23, from: onX(0), to: onX(-16) }],
			spans: [span(0, 60, 'up')],
			walks: [{ start: 21, end: 23 }],
		},
		archer(1, [{ start: 20, end: 23, from: at(12, 30), to: at(12, 6) }]),
		archer(2, []),
		archer(3, []),
		archer(4, [], 20),
	],
	playerTargets: [{ start: 0, end: 60, index: 0 }],
};

export const EnemiesApart: Story = { args: { run: apart, targetName: 'Boss' } };
