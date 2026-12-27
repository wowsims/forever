import type { Meta, StoryObj } from '@storybook/react-vite';
import { airPhase } from '@testing/storybook/fixtures/movement';
import { fn } from 'storybook/test';

import { MovementControls } from './MovementControls';

const meta = {
	title: 'Features/Results/Movement/MovementControls',
	component: MovementControls,
	tags: ['autodocs'],
	args: { run: airPhase, playback: { time: 24, setTime: fn(), playing: false, toggle: fn(), speed: '1', setSpeed: fn() } },
	argTypes: { run: { control: false } },
} satisfies Meta<typeof MovementControls>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Paused: Story = {};

export const Stacked: Story = { args: { stacked: true } };

export const Playing: Story = { args: { playback: { ...meta.args.playback, time: 35.5, playing: true, speed: '2' } } };
