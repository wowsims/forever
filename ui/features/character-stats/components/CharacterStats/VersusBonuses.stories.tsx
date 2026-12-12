import type { Meta, StoryObj } from '@storybook/react-vite';
import { VERSUS_AREA_TYPES, VERSUS_BONUSES, VERSUS_TARGETS, VERSUS_ZONES } from '@testing/storybook/fixtures/character-stats';
import { fn } from 'storybook/test';

import { VersusBonusesView } from './VersusBonuses';

const meta = {
	title: 'Features/CharacterStats/Components/VersusBonuses',
	component: VersusBonusesView,
	tags: ['autodocs'],
	args: { bonuses: VERSUS_BONUSES, targets: VERSUS_TARGETS, areaTypes: VERSUS_AREA_TYPES, zones: VERSUS_ZONES, onToggle: fn() },
	argTypes: {
		bonuses: { control: false },
		targets: { control: false },
		areaTypes: { control: false },
		zones: { control: false },
	},
	decorators: [
		Story => (
			<div className="flex w-62 flex-col">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof VersusBonusesView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

/** With no target, no area and no zone, every group sits behind the inactive toggle. */
export const NoneActive: Story = { args: { targets: [], areaTypes: [], zones: { ...VERSUS_ZONES, zoneId: 0 } } };
