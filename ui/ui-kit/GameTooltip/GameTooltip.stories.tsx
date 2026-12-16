import { ItemQuality } from '@generated/proto/common';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { Pill } from '@ui-kit/Pill';

import { GameTooltip } from './GameTooltip';

const ICONS = 'https://wow.zamimg.com/images/wow/icons/large';

const Tag = ({ children }: { children: string }) => (
	<Pill size="xs" rounded="xs">
		{children}
	</Pill>
);

const meta = {
	title: 'Kit/GameTooltip',
	component: GameTooltip,
	tags: ['autodocs'],
	args: {
		name: 'Summon Hawk',
		rank: 'Rank 1',
		iconUrl: `${ICONS}/spell_nature_ravenform.jpg`,
		lines: [
			{ left: '11% of base mana', right: '35 yd range' },
			{ left: 'Instant', right: '6 sec cooldown' },
			{
				left: 'Command a hawk to dive-bomb your targeted enemy, dealing 133 Physical damage and continuing its assault for 18 sec. Only 2 hawks can be active at once.',
				tone: 'gold',
				spaced: 'gap',
			},
		],
		testId: 'game-tooltip-story',
	},
	argTypes: {
		tags: { control: false },
		footTags: { control: false },
	},
	decorators: [
		Story => (
			<div className="inline-block w-96">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof GameTooltip>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Spell: Story = {};

export const TalentWithNextRank: Story = {
	args: {
		name: 'Improved Revenge',
		rank: undefined,
		subline: 'Talent · Protection',
		points: { taken: 1, max: 3 },
		iconUrl: `${ICONS}/ability_warrior_revenge.jpg`,
		lines: [
			{ left: 'Increases damage dealt by your Revenge ability by 20%.', tone: 'gold', spaced: 'gap' },
			{ left: 'Next rank', spaced: 'gap' },
			{ left: 'Increases damage dealt by your Revenge ability by 40%.', tone: 'gold' },
		],
	},
};

export const TalentFull: Story = {
	args: {
		...TalentWithNextRank.args,
		points: { taken: 3, max: 3 },
		lines: [{ left: 'Increases damage dealt by your Revenge ability by 60%.', tone: 'gold', spaced: 'gap' }],
	},
};

export const Item: Story = {
	args: {
		name: 'Devilsaur Gauntlets',
		quality: ItemQuality.ItemQualityRare,
		rank: undefined,
		iconUrl: `${ICONS}/inv_gauntlets_26.jpg`,
		lines: [
			{ left: 'Item Level 58', tone: 'gold' },
			{ left: 'Binds when equipped' },
			{ left: 'Hands', right: 'Leather' },
			{ left: '103 Armor' },
			{ left: '+9 Stamina' },
			{ left: 'Requires Level 53', spaced: 'gap' },
			{ left: 'Equip: Improves your chance to get a critical strike by 1.0%.', tone: 'green' },
			{ left: 'Equip: +28 Attack Power.', tone: 'green' },
			{ left: 'Devilsaur Armor (1/2)', tone: 'gold', spaced: 'line' },
			{ left: 'Devilsaur Leggings', tone: 'grey', indent: true },
			{ left: 'Devilsaur Gauntlets', tone: 'yellow', indent: true },
			{ left: '(2) Set: Improves your chance to hit by 2.0%.', tone: 'grey', spaced: 'line' },
		],
		price: { label: 'Sell Price:', copper: 11701 },
	},
};

export const EnchantedWeapon: Story = {
	args: {
		name: 'Arcanite Reaper',
		quality: ItemQuality.ItemQualityRare,
		rank: undefined,
		iconUrl: `${ICONS}/inv_axe_09.jpg`,
		lines: [
			{ left: 'Item Level 63', tone: 'gold' },
			{ left: 'Binds when equipped' },
			{ left: 'Two-Hand', right: 'Axe' },
			{ left: '153 - 256 Damage', right: 'Speed 3.80' },
			{ left: '(53.82 damage per second)' },
			{ left: '+13 Stamina' },
			{ left: 'Enchanted: Crusader', tone: 'green', icon: `${ICONS}/spell_holy_blessingofstrength.jpg` },
			{ left: 'Requires Level 58', spaced: 'gap' },
			{ left: 'Equip: +62 Attack Power.', tone: 'green' },
		],
		price: { label: 'Sell Price:', copper: 73036 },
	},
};

export const WithTags: Story = {
	args: {
		name: 'Ironfoe',
		quality: ItemQuality.ItemQualityEpic,
		rank: undefined,
		iconUrl: `${ICONS}/inv_mace_10.jpg`,
		footTags: (
			<Pill tone="neutral" size="xs" rounded="xs" className="line-through opacity-60">
				Orc
			</Pill>
		),
		lines: [
			{ left: 'Item Level 64', tone: 'gold' },
			{ left: 'Binds when picked up' },
			{ left: 'Unique-Equipped' },
			{ left: 'Main Hand', right: 'Mace' },
			{ left: '73 - 136 Damage', right: 'Speed 2.40' },
			{ left: '(43.54 damage per second)' },
			{
				segments: [
					{ text: 'Chance on hit: Attacks have a chance to grant 2 extra attacks on your next swing. ' },
					{ text: 'Attacks against Orcs are 2 times as likely to activate this effect.', muted: true },
				],
				tone: 'green',
				spaced: 'gap',
			},
		],
		price: { label: 'Sell Price:', copper: 85521 },
	},
};

export const SetBonusActive: Story = {
	args: {
		name: 'Devilsaur Gauntlets',
		quality: ItemQuality.ItemQualityRare,
		rank: undefined,
		iconUrl: `${ICONS}/inv_gauntlets_26.jpg`,
		lines: [
			{ left: 'Devilsaur Armor (2/2)', tone: 'gold', spaced: 'line' },
			{ left: 'Devilsaur Leggings', tone: 'yellow', indent: true },
			{ left: 'Devilsaur Gauntlets', tone: 'yellow', indent: true },
			{ left: 'Set: Improves your chance to hit by 2.0%.', tone: 'green', spaced: 'line' },
		],
	},
};

export const SourceWithDrops: Story = {
	args: {
		name: 'Emperor Dagran Thaurissan',
		rank: undefined,
		subline: 'Blackrock Depths',
		iconUrl: undefined,
		tags: (
			<>
				<Tag>Dungeon</Tag>
				<Tag>Volcanic</Tag>
			</>
		),
		lines: [
			{ left: 'Drops (11)', tone: 'gold', spaced: 'gap' },
			{ segments: [{ text: 'Ironfoe', className: 'text-quality-epic' }], right: 'Main Hand', tone: 'grey', highlight: true },
			{ segments: [{ text: 'Hand of Justice', className: 'text-quality-rare' }], right: 'Trinket', tone: 'grey' },
			{ segments: [{ text: 'Wristguards of Renown', className: 'text-quality-rare' }], right: 'Wrist', tone: 'grey' },
			{ left: '+8 more', tone: 'grey' },
		],
	},
};

/** As a tap opens it, where the link is the way to the page. */
export const WithLink: Story = {
	args: { link: { href: 'https://wowhead.com/forever/spell=1293241', label: 'View on Wowhead' } },
};

/** As the pointer opens it, where a Ctrl or ⌘ click on the anchor opens the page. */
export const WithHint: Story = {
	args: { hint: 'Ctrl+click to view on Wowhead' },
};
