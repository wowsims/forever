import { Target } from '@generated/proto/common';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { planPresetTargets } from '@testing/storybook/fixtures/encounter_plan';
import { useState } from 'react';
import { fn, screen, userEvent, within } from 'storybook/test';

import { usePlannerSectionState } from '../PlannerSections';
import { PlannerAdds, type PlannerAddsProps } from './PlannerAdds';

// Holds the adds the way the panel does, so an add, a copy or a removal shows in the list.
const EditableAdds = ({ adds: initial, onEdit, ...props }: PlannerAddsProps) => {
	const [adds, setAdds] = useState(initial);
	return (
		<div className="w-96">
			<PlannerAdds
				{...props}
				sections={usePlannerSectionState()}
				adds={adds}
				onEdit={edit => {
					onEdit(edit);
					const next = adds.map(add => Target.clone(add));
					edit(next);
					setAdds(next);
				}}
			/>
		</div>
	);
};

const template = () => Target.clone(planPresetTargets[0].target!);

const meta = {
	title: 'Features/EncounterPlanner/PlannerAdds',
	component: PlannerAdds,
	tags: ['autodocs'],
	args: {
		adds: [template()],
		presetTargets: planPresetTargets,
		newAdd: template,
		idPrefix: 'story-adds',
		sections: { toggles: {}, onToggle: fn() },
		onEdit: fn(),
	},
	argTypes: { adds: { control: false }, presetTargets: { control: false }, sections: { control: false } },
	render: args => <EditableAdds {...args} />,
} satisfies Meta<typeof PlannerAdds>;

export default meta;
type Story = StoryObj<typeof meta>;

export const OneAdd: Story = {};

export const MixedAdds: Story = {
	args: { adds: [template(), Target.clone(planPresetTargets[1].target!), template()] },
};

// The add's template and stats open in a dialog over the list, titled with the add's name.
export const EditDialog: Story = {
	play: async ({ canvasElement }) => {
		await userEvent.click(within(canvasElement).getByRole('button', { name: /adds\.edit$|Edit add/ }));
		await screen.findByTestId('encounter-planner-add-dialog');
	},
};
