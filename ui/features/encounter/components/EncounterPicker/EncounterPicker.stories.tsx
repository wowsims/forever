import { Target as TargetProto } from '@generated/proto/common';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { makeDynamicBossTarget, makeStoryEncounter } from '@testing/storybook/fixtures/encounter';
import { BooleanPicker } from '@ui-kit/BooleanPicker';
import { ChoiceField } from '@ui-kit/ChoiceField';
import { MultiComboBox } from '@ui-kit/MultiComboBox';
import { NumberField } from '@ui-kit/TextField';
import { fn } from 'storybook/test';

import { EncounterOptions } from '../EncounterOptions';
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
		areaChoices: (
			<>
				<ChoiceField
					id="story-time-of-day"
					label="Time of Day"
					options={[
						{ value: 0, label: 'Not set' },
						{ value: 12, label: 'Night' },
					]}
					value={12}
					onChange={fn()}
				/>
				<ChoiceField id="story-season" label="Season" options={[{ value: 0, label: 'Not set' }]} value={0} onChange={fn()} />
			</>
		),
		inWater: <BooleanPicker id="story-in-water" label="In or on Water" layout="inline" size="xs" reverse value={false} onChange={fn()} />,
		preset: (
			<ChoiceField
				id="story-preset"
				label="Encounter Preset"
				options={[
					{ value: -1, label: 'Custom' },
					{ value: 0, label: 'Molten Core/Ragnaros' },
				]}
				value={0}
				onChange={fn()}
			/>
		),
		targetInputs: <EncounterOptions encounter={makeStoryEncounter([makeDynamicBossTarget()])} />,
		onAdvancedClick: fn(),
	},
	argTypes: {
		duration: { control: false },
		execute: { control: false },
		zone: { control: false },
		areaTypes: { control: false },
		areaChoices: { control: false },
		inWater: { control: false },
		preset: { control: false },
		allies: { control: false },
		minBaseDamage: { control: false },
		targetInputs: { control: false },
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

export const WithExecuteBands: Story = { args: { execute: EXECUTE } };

export const Tank: Story = { args: { minBaseDamage: number('story-min-base-damage', 'Min Base Damage', 4192) } };

export const WithoutDamageMetrics: Story = { args: { preset: undefined } };

/** A target with no inputs leaves the Encounter options group out. */
export const WithoutTargetInputs: Story = { args: { targetInputs: <EncounterOptions encounter={makeStoryEncounter([TargetProto.create()])} /> } };
