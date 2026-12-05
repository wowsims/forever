import { InputType, Target as TargetProto, TargetInput } from '@generated/proto/common';
import type { Encounter } from '@sim/raid/encounter';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { makeDynamicBossTarget, makeStoryEncounter } from '@testing/storybook/fixtures/encounter';
import type { ControlSize } from '@ui-kit/Field';
import { expect, within } from 'storybook/test';

import { useShownTargetInputs } from '../../hooks/useTargetInputs';
import { TargetInputsPicker } from './TargetInputsPicker';

const target = TargetProto.create({
	targetInputs: [
		TargetInput.create({ label: 'Stacks', tooltip: 'Stacks at pull', inputType: InputType.Number, numberValue: 3 }),
		TargetInput.create({ label: 'Enraged', tooltip: 'Starts enraged', inputType: InputType.Bool, boolValue: true }),
		TargetInput.create({ label: 'Phase', tooltip: 'Starting phase', inputType: InputType.Enum, enumValue: 1, enumOptions: ['One', 'Two'] }),
	],
});

const Picker = ({ encounter, flagSize }: { encounter: Encounter; flagSize?: ControlSize }) => (
	<div className="max-w-90">
		<TargetInputsPicker encounter={encounter} targetIndex={0} inputs={useShownTargetInputs(encounter, 0)} flagSize={flagSize} />
	</div>
);

const meta = {
	title: 'Features/Encounter/TargetsPicker/Components/TargetInputsPicker',
	component: Picker,
	tags: ['autodocs'],
	args: { encounter: makeStoryEncounter([target]) },
	argTypes: { encounter: { control: false } },
} satisfies Meta<typeof Picker>;

export default meta;
type Story = StoryObj<typeof meta>;

/** One picker per declared input, dispatched on its type: the fields two to a row, the checkbox on a row of its own below them. */
export const Default: Story = {};

/** The Dynamic Boss preset's inputs, at the target form's xs checkbox size. */
export const DynamicAdds: Story = {
	args: { encounter: makeStoryEncounter([makeDynamicBossTarget()]), flagSize: 'xs' },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getAllByTestId('target-input-picker-root')).toHaveLength(7);
		await expect(canvas.getByText('Kill share %')).toBeInTheDocument();
		await expect(canvas.getByText('Apply debuffs to adds')).toBeInTheDocument();
	},
};
