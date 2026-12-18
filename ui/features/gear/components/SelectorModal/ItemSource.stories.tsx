import { Faction, Profession } from '@generated/proto/common';
import { DungeonDifficulty, UIItemSource } from '@generated/proto/ui';
import type { Sim } from '@sim/sim';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { makeUIItem } from '@testing/storybook/fixtures/protos';
import { expect, userEvent, within } from 'storybook/test';

import { ItemSource } from './ItemSource';

const MOLTEN_CORE = { id: 2717, name: 'Molten Core' };
const RAGNAROS = { id: 11502, name: 'Ragnaros' };

const sim = { db: { getZone: () => MOLTEN_CORE, getNpc: () => RAGNAROS } } as unknown as Sim;

const withSource = (source: UIItemSource['source']) => makeUIItem({ sources: [UIItemSource.create({ source })] });

const meta = {
	title: 'Features/Gear/SelectorModal/Components/ItemSource',
	component: ItemSource,
	tags: ['autodocs'],
	args: {
		item: withSource({
			oneofKind: 'drop',
			drop: { difficulty: DungeonDifficulty.DifficultyRaid, npcId: RAGNAROS.id, zoneId: MOLTEN_CORE.id, otherName: '', category: '' },
		}),
		sim,
	},
	argTypes: { item: { control: false }, sim: { control: false } },
} satisfies Meta<typeof ItemSource>;

export default meta;
type Story = StoryObj<typeof meta>;

export const BossDrop: Story = {};

export const OpenWorldDrop: Story = {
	args: {
		item: withSource({
			oneofKind: 'drop',
			drop: { difficulty: DungeonDifficulty.DifficultyUnknown, npcId: RAGNAROS.id, zoneId: MOLTEN_CORE.id, otherName: '', category: '' },
		}),
	},
};

export const WorldDrop: Story = {
	args: {
		item: withSource({
			oneofKind: 'drop',
			drop: { difficulty: DungeonDifficulty.DifficultyUnknown, npcId: 0, zoneId: 0, otherName: 'World Drop', category: '' },
		}),
	},
};

export const Crafted: Story = { args: { item: withSource({ oneofKind: 'crafted', crafted: { profession: Profession.Blacksmithing, spellId: 16991 } }) } };

export const SoldBy: Story = {
	args: { item: withSource({ oneofKind: 'soldBy', soldBy: { npcId: 12944, npcName: 'Lokhtos Darkbargainer', zoneId: 1584, faction: Faction.Unknown } }) },
};

export const Trainer: Story = {
	args: {
		item: withSource({ oneofKind: 'trainer', trainer: { npcId: 11073, npcName: 'Annora', zoneId: 1337, faction: Faction.Unknown, spellId: 13939 } }),
	},
};

export const Trainers: Story = {
	args: {
		item: makeUIItem({
			sources: [
				UIItemSource.create({
					source: {
						oneofKind: 'trainer',
						trainer: { npcId: 1317, npcName: 'Lucan Cordell', zoneId: 1519, faction: Faction.Alliance, spellId: 13661 },
					},
				}),
				UIItemSource.create({
					source: {
						oneofKind: 'trainer',
						trainer: { npcId: 3011, npcName: 'Teg Dawnstrider', zoneId: 1638, faction: Faction.Horde, spellId: 13661 },
					},
				}),
			],
		}),
	},
};

export const Learned: Story = {
	args: { item: withSource({ oneofKind: 'learned', learned: { profession: Profession.Enchanting, spellId: 7418 } }) },
};

export const OwnFactionQuest: Story = {
	args: {
		item: makeUIItem({
			sources: [
				UIItemSource.create({
					source: { oneofKind: 'quest', quest: { id: 9004, name: 'Saving the Best for Last', faction: Faction.Alliance, zoneId: 0 } },
				}),
				UIItemSource.create({
					source: { oneofKind: 'quest', quest: { id: 9010, name: 'Saving the Best for Last', faction: Faction.Horde, zoneId: 0 } },
				}),
			],
		}),
		faction: Faction.Horde,
	},
};

export const OtherSources: Story = {
	args: {
		item: makeUIItem({
			sources: [
				UIItemSource.create({
					source: { oneofKind: 'soldBy', soldBy: { npcId: 12944, npcName: 'Lokhtos Darkbargainer', zoneId: 1584, faction: Faction.Unknown } },
				}),
				UIItemSource.create({ source: { oneofKind: 'quest', quest: { id: 7, name: 'Attunement to the Core', faction: Faction.Unknown, zoneId: 0 } } }),
				UIItemSource.create({
					source: {
						oneofKind: 'drop',
						drop: { difficulty: DungeonDifficulty.DifficultyRaid, npcId: RAGNAROS.id, zoneId: MOLTEN_CORE.id, otherName: '', category: '' },
					},
				}),
			],
		}),
	},
	play: async ({ canvasElement }) => {
		const more = within(canvasElement).getByTestId('item-source-more');
		await expect(more.textContent).toBe('+2');
		await userEvent.hover(more);
		await expect(within(canvasElement.ownerDocument.body).findByRole('dialog')).resolves.toBeTruthy();
	},
};
