import { Target } from '@generated/proto/common';
import type { Meta, StoryObj } from '@storybook/react-vite';
import {
	customBossPlan,
	dynamicAddsPlan,
	emptyPlan,
	overlappingDowntimesPlan,
	PLAN_BASE_SECONDS,
	planPresetTargets,
	planTargetNames,
	useEditablePlan,
} from '@testing/storybook/fixtures/encounter_plan';
import { airPhase } from '@testing/storybook/fixtures/movement';
import { ChoiceField } from '@ui-kit/ChoiceField';
import { NumberField, StringField } from '@ui-kit/TextField';
import { fn } from 'storybook/test';

import { EncounterPlannerView, type EncounterPlannerViewProps } from './EncounterPlanner';

// Holds the draft and the selection the way the container does, so a drag, an edit or an add lands in the story.
const EditablePlanner = (args: EncounterPlannerViewProps) => <EncounterPlannerView {...args} {...useEditablePlan(args)} />;

const meta = {
	title: 'Features/EncounterPlanner/EncounterPlanner',
	component: EncounterPlannerView,
	tags: ['autodocs'],
	args: {
		open: true,
		onOpenChange: fn(),
		name: <StringField id="story-planner-name" label="Name" value="" onChange={fn()} />,
		duration: (
			<>
				<NumberField id="story-planner-duration" label="Length (s)" value={PLAN_BASE_SECONDS} onChange={fn()} />
				<NumberField id="story-planner-duration-variation" label="Length ± (s)" value={5} onChange={fn()} />
			</>
		),
		preset: (
			<ChoiceField
				id="story-planner-preset"
				label="Encounter"
				options={[
					{ value: 'custom', label: 'Custom' },
					{ label: 'Presets', options: [{ value: 'preset:0', label: 'Default/Dynamic Adds' }] },
				]}
				value="preset:0"
				onChange={fn()}
			/>
		),
		execute: (
			<>
				<NumberField id="story-planner-execute-20" label="Below 20% (%)" value={20} onChange={fn()} />
				<NumberField id="story-planner-execute-35" label="Below 35% (%)" value={35} onChange={fn()} />
			</>
		),
		plan: emptyPlan(),
		baseSeconds: PLAN_BASE_SECONDS,
		issues: [],
		targetNames: planTargetNames,
		presetTargets: planPresetTargets,
		newAdd: () => Target.clone(planPresetTargets[0].target!),
		onSelect: fn(),
		onActivate: fn(),
		onChange: fn(),
		onAdd: fn(),
		onAddTarget: fn(),
		onSave: fn(),
	},
	argTypes: {
		name: { control: false },
		duration: { control: false },
		preset: { control: false },
		execute: { control: false },
		targetEditor: { control: false },
		plan: { control: false },
		issues: { control: false },
		presetTargets: { control: false },
	},
	render: args => <EditablePlanner {...args} />,
} satisfies Meta<typeof EncounterPlannerView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {};

export const DynamicAdds: Story = { args: { plan: dynamicAddsPlan(), selected: { kind: 'wave', index: 0 } } };

export const CustomBoss: Story = { args: { plan: customBossPlan(), selected: { kind: 'ability', index: 0 } } };

export const WithIssues: Story = { args: { plan: overlappingDowntimesPlan(), selected: { kind: 'downtime', index: 1 } } };

// The second target picked on the targets lane, with its fields in the panel.
export const TargetSelected: Story = {
	args: {
		plan: customBossPlan(),
		selected: { kind: 'target', index: 1 },
		targetEditor: {
			target: Target.clone(planPresetTargets[0].target!),
			idPrefix: 'encounter-planner-target-1',
			identity: [],
			threatMetrics: true,
			canRemove: true,
			onModify: fn(),
			onMove: fn(),
			onCopy: fn(),
			onRemove: fn(),
		},
	},
};

// One fight with the plan above the timeline, and a marker on the ruler to set its time.
export const Preview: Story = {
	args: {
		plan: dynamicAddsPlan(),
		preview: { movement: { run: { ...airPhase, end: PLAN_BASE_SECONDS }, targetName: 'Onyxia' }, waveCount: 1 },
		onPreviewChange: fn(),
	},
};

// Opened on an entry of My encounters: Save as copy and Delete join Save, and Delete asks first.
export const OwnEncounter: Story = {
	args: {
		name: <StringField id="story-planner-name" label="Name" value="Two adds" onChange={fn()} />,
		plan: dynamicAddsPlan(),
		onSaveCopy: fn(),
		onDelete: fn(),
		deleteName: 'Two adds',
	},
};
