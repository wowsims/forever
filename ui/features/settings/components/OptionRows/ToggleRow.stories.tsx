import { usePlayer } from '@sim/context/SimHostContext';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { withSimHost } from '@testing/storybook/fixtures/models';
import { storyIconInput } from '@testing/storybook/fixtures/option-rows';
import { spellActionId } from '@testing/storybook/fixtures/results-views';

import { OptionGrid } from './OptionRow';
import { ToggleRow, type ToggleRowProps } from './ToggleRow';

const WINDFURY = { actionId: spellActionId('Windfury Totem', 10614, 'spell_nature_windfury'), label: 'Windfury Totem', states: 2 };
const FLAMETONGUE = { actionId: spellActionId('Flametongue Totem', 16387, 'spell_nature_guardianward'), label: 'Flametongue Totem', states: 2 };
const SCORPOK = { actionId: spellActionId('Strike of the Scorpok', 10669, 'inv_misc_dust_02'), label: 'Ground Scorpok Assay', states: 2 };
const COBRA_REFLEXES = { actionId: spellActionId('Cobra Reflexes', 25077, 'spell_nature_guardianward'), label: 'Cobra Reflexes', states: 2 };
const INNERVATES = { actionId: spellActionId('Innervate', 29166, 'spell_nature_lightning'), label: 'Innervates', states: 11 };
const GRACE_OF_AIR = {
	actionId: spellActionId('Grace of Air Totem', 10627, 'spell_nature_invisibilitytotem'),
	label: 'Grace of Air Totem',
	states: 3,
	rankLabels: ['Rank 2', 'Rank 3'],
};
const MANA_SPRING = {
	actionId: spellActionId('Mana Spring Totem', 10497, 'spell_nature_manaregentotem'),
	label: 'Mana Spring Totem',
	states: 3,
	improvedId: spellActionId('Restorative Totems', 16187, 'spell_nature_manaregentotem'),
};

const StoryRow = (props: Omit<ToggleRowProps<any>, 'player'>) => <ToggleRow {...props} player={usePlayer()} />;

const meta = {
	title: 'Features/Settings/ToggleRow',
	component: StoryRow,
	tags: ['autodocs'],
	args: { config: storyIconInput(WINDFURY, 1) },
	argTypes: { config: { control: false }, detail: { control: 'text' } },
	decorators: [
		Story => (
			<div className="w-lg max-w-full">
				<OptionGrid rows>
					<Story />
				</OptionGrid>
			</div>
		),
		withSimHost(),
	],
} satisfies Meta<typeof StoryRow>;

export default meta;
type Story = StoryObj<typeof meta>;

export const On: Story = {};

export const Off: Story = { args: { config: storyIconInput(FLAMETONGUE) } };

export const WithDetail: Story = { args: { config: storyIconInput(SCORPOK, 1), detail: '+25 Agility' } };

/** A spec's own input: the help mark at the end of the box says what it is for. */
export const WithHelp: Story = {
	args: {
		config: {
			...storyIconInput(COBRA_REFLEXES, 1),
			labelTooltip: 'Beast Training: the pet attacks 30% faster but each attack does less damage.',
		},
	},
};

export const Counted: Story = { args: { config: storyIconInput(INNERVATES, 2) } };

export const Disabled: Story = { args: { config: { ...storyIconInput(WINDFURY, 1), enableWhen: () => false } } };

/** A buff whose levels are its spell ranks: a list of them. */
export const Ranks: Story = { args: { config: storyIconInput(GRACE_OF_AIR, 2) } };

/** A buff that a talent improves: the closed list shows the talent's icon after the name. */
export const TalentLevels: Story = { args: { config: storyIconInput(MANA_SPRING, 2) } };

/** The boxes and the lists of one section line up in its grid. */
export const Together: Story = {
	render: () => (
		<>
			<StoryRow config={storyIconInput(WINDFURY, 1)} />
			<StoryRow config={storyIconInput(GRACE_OF_AIR, 2)} />
			<StoryRow config={storyIconInput(FLAMETONGUE)} />
			<StoryRow config={storyIconInput(INNERVATES, 2)} />
			<StoryRow config={storyIconInput(SCORPOK, 1)} detail="+25 Agility" />
			<StoryRow config={storyIconInput(MANA_SPRING)} />
		</>
	),
};
