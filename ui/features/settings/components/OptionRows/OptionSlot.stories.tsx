import type { Meta, StoryObj } from '@storybook/react-vite';
import { storyIcon } from '@testing/storybook/fixtures/settings_reforge_bulk';
import { ChoiceField } from '@ui-kit/ChoiceField';
import { useState } from 'react';

import { NONE, OptionGrid, OptionSlot, slotValue } from './OptionRow';

const ELIXIR = storyIcon('inv_potion_93', 'Elixir of the Mongoose', 'item', 13452);
const SCROLL = storyIcon('inv_scroll_02', 'Scroll of Strength IV', 'item', 10310);

const StoryChoice = ({ label, icon, picked = true }: { label: string; icon: typeof ELIXIR; picked?: boolean }) => {
	const [value, setValue] = useState(picked ? 'picked' : NONE);
	return (
		<ChoiceField<string>
			className="w-full"
			ariaLabel={label}
			value={value}
			onChange={setValue}
			renderValue={slotValue(label)}
			options={[
				{ value: NONE, label: 'None' },
				{ value: 'picked', label: icon.name, icon },
			]}
		/>
	);
};

const meta = {
	title: 'Features/Settings/OptionSlot',
	component: OptionSlot,
	tags: ['autodocs'],
	args: { icon: ELIXIR, active: true, children: <StoryChoice label="Critical Strike" icon={ELIXIR} /> },
	argTypes: { icon: { control: false }, children: { control: false } },
	render: args => (
		<div className="w-lg max-w-full">
			<OptionGrid>
				<OptionSlot {...args} />
				<OptionSlot icon={SCROLL} active>
					<StoryChoice label="Strength" icon={SCROLL} />
				</OptionSlot>
			</OptionGrid>
		</div>
	),
} satisfies Meta<typeof OptionSlot>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Picked: Story = {};

export const Overwritten: Story = { args: { overwritten: { overwrittenTooltip: 'Agility overwritten by Juju Power' } } };

export const Kept: Story = { args: { kept: 'Kept: the stat filters hide it, but it is picked.' } };

// Nothing picked: the list names the slot.
export const Empty: Story = { args: { icon: undefined, active: false, children: <StoryChoice label="Critical Strike" icon={ELIXIR} picked={false} /> } };
