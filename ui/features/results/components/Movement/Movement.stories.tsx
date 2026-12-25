import { OtherAction } from '@generated/proto/common';
import { ActionId } from '@sim/proto/action_id';
import type { Meta, StoryObj } from '@storybook/react-vite';

import type { LaneSpan, Leg, MovementRun, TargetLane } from '../../model/movement/movement';
import { MovementView } from './Movement';

// A melee weave, walked at 7 yd per second. The cat runs in at the pull and stays in melee range.
const walk = (start: number, from: number, to: number): Leg => ({ start, end: start + Math.abs(to - from) / 7, from, to });

const weaveLegs: Array<Leg> = [walk(-19, 12, 25), walk(-2, 25, 12)];
for (let at = 2; at < 56; at += 6) weaveLegs.push(walk(at, 12, 4), walk(at + 2.5, 4, 12));

const weave: MovementRun = {
	start: -19,
	end: 60,
	reach: 25,
	deadZone: true,
	casts: [],
	tracks: [
		{ name: 'Player', isPet: false, startYards: 12, legs: weaveLegs },
		{ name: 'Cat', isPet: true, startYards: 12, legs: [walk(0, 12, 4)] },
	],
	walks: weaveLegs.map(leg => ({ start: leg.start, end: leg.end })),
	lanes: [{ index: 0, name: 'Target 1', standsAt: 0, spans: [{ start: -19, end: 60, state: 'up', walkIn: 0 }] }],
	playerTargets: [{ start: 0, end: 60, index: 0 }],
};

const span = (start: number, end: number, state: LaneSpan['state'], walkIn = 0): LaneSpan => ({ start, end, state, walkIn });

// An air phase at a melee player's spot: Onyxia goes down at 20 s and comes back at 50 s. Four whelps spawn at 22 s
// and walk in for 7 s, and the player takes them one by one as Onyxia is gone, with a plan move from 35 s to 38 s.
const whelp = (number: number, diesAt: number): TargetLane => ({
	index: number,
	name: `Whelps · Onyxian Whelp ${number}`,
	standsAt: 0,
	spans: [span(22, 29, 'walking_in', 7), span(29, diesAt, 'up')],
});
const airPhase: MovementRun = {
	start: 0,
	end: 60,
	reach: 11.67,
	deadZone: false,
	casts: [],
	tracks: [{ name: 'Player', isPet: false, startYards: 4, legs: [{ start: 35, end: 38, from: 4, to: 4 }] }],
	walks: [{ start: 35, end: 38 }],
	lanes: [
		{ index: 0, name: 'Onyxia', standsAt: 0, spans: [span(0, 20, 'up'), span(20, 50, 'down'), span(50, 60, 'up')] },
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
