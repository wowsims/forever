import type { Meta, StoryObj } from '@storybook/react-vite';
import { ChoiceField } from '@ui-kit/ChoiceField';
import { MultiComboBox } from '@ui-kit/MultiComboBox';
import { NumberField } from '@ui-kit/TextField';
import { fn } from 'storybook/test';

import { EncounterPickerView } from './EncounterPicker';

const number = (id: string, label: string, value: number) => <NumberField id={id} label={label} value={value} onChange={fn()} />;

const EXECUTE = (
	<>
		{number('story-execute-20', 'Execute Duration (20%)', 20)}
		{number('story-execute-35', 'Execute Duration (35%)', 35)}
	</>
);

const meta = {
	title: 'Features/Encounter/EncounterPicker',
	component: EncounterPickerView,
	tags: ['autodocs'],
	args: {
		duration: (
			<>
				{number('story-duration', 'Duration', 180)}
				{number('story-duration-variation', 'Duration +/-', 5)}
			</>
		),
		zone: (
			<ChoiceField
				id="story-zone"
				label="Zone"
				options={[
					{ value: 0, label: 'Custom' },
					{ value: 2717, label: 'Molten Core' },
				]}
				value={2717}
				onChange={fn()}
			/>
		),
		areaTypes: (
			<MultiComboBox
				id="story-area-types"
				label="Area Types"
				className="w-full min-w-0 flex-col items-stretch"
				values={[
					{ name: 'Cavernous', value: 8 },
					{ name: 'Volcanic', value: 9 },
				]}
				value={[8, 9]}
				onChange={fn()}
			/>
		),
		preset: (
			<ChoiceField
				id="story-preset"
				label="Encounter"
				options={[
					{ value: -1, label: 'Custom' },
					{ label: 'Presets', options: [{ value: 0, label: 'Molten Core/Ragnaros' }] },
					{ label: 'My encounters', options: [{ value: 10, label: 'Two adds' }] },
				]}
				value={10}
				onChange={fn()}
			/>
		),
		onPlannerClick: fn(),
		onNewClick: fn(),
	},
	argTypes: {
		duration: { control: false },
		execute: { control: false },
		zone: { control: false },
		areaTypes: { control: false },
		preset: { control: false },
		allies: { control: false },
		minBaseDamage: { control: false },
	},
	render: args => (
		<div className="max-w-90">
			<EncounterPickerView {...args} />
		</div>
	),
} satisfies Meta<typeof EncounterPickerView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

// A simple fight, with no events in its plan, shows the execute bands of a spec that reads them.
export const SimpleFight: Story = { args: { execute: EXECUTE } };

// A fight with a plan sets its execute bands in the planner, so the panel shows none.
export const WithPlan: Story = { args: { execute: undefined } };

export const Tank: Story = { args: { minBaseDamage: number('story-min-base-damage', 'Min Base Damage', 4192) } };

export const WithoutDamageMetrics: Story = { args: { preset: undefined, onNewClick: undefined } };
