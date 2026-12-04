import { ItemQuality } from '@generated/proto/common';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { Pill } from '@ui-kit/Pill';
import { Switch } from '@ui-kit/Switch';
import { useState } from 'react';

import { GameTooltip } from './GameTooltip';

const ICONS = 'https://wow.zamimg.com/images/wow/icons/large';
const WOWHEAD = 'https://wowhead.com/forever';

const Tag = ({ children }: { children: string }) => (
	<Pill size="xs" rounded="xs">
		{children}
	</Pill>
);

const ModeSwitch = () => {
	const [dynamic, setDynamic] = useState(true);
	return (
		<Switch
			value={dynamic}
			onChange={setDynamic}
			label={dynamic ? 'Dynamic' : 'Static'}
			aria-label="Work in your stats, talents and gear"
			labelPlacement="start"
			size="xs"
			tone="neutral"
			className="mt-px shrink-0"
		/>
	);
};

const meta = {
	title: 'Kit/GameTooltip',
	component: GameTooltip,
	tags: ['autodocs'],
	args: {
		name: 'Summon Hawk',
		rank: 'Rank 1',
		iconUrl: `${ICONS}/spell_nature_ravenform.jpg`,
		action: <ModeSwitch />,
		lines: [
			{ left: '11% of base mana', right: '35 yd range' },
			{ left: 'Instant', right: '6 sec cooldown' },
			{
				left: 'Command a hawk to dive-bomb your targeted enemy, dealing 133 Physical damage and continuing its assault for 18 sec. Only 2 hawks can be active at once.',
				tone: 'gold',
			},
		],
		link: { href: `${WOWHEAD}/spell=1293241`, label: 'View on Wowhead' },
		testId: 'game-tooltip-story',
	},
	argTypes: {
		action: { control: false },
		tags: { control: false },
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
			{ left: 'Increases damage dealt by your Revenge ability by 20%.', tone: 'gold' },
			{ left: 'Next rank', spaced: true },
			{ left: 'Increases damage dealt by your Revenge ability by 40%.', tone: 'gold' },
		],
		link: { href: `${WOWHEAD}/spell=12797?rank=1`, label: 'View on Wowhead' },
	},
};

export const TalentFull: Story = {
	args: {
		...TalentWithNextRank.args,
		points: { taken: 3, max: 3 },
		lines: [{ left: 'Increases damage dealt by your Revenge ability by 60%.', tone: 'gold' }],
	},
};

export const Item: Story = {
	args: {
		name: 'Devilsaur Gauntlets',
		quality: ItemQuality.ItemQualityRare,
		rank: undefined,
		subline: 'Hands',
		sublineRight: 'Leather',
		note: 'Item Level 58 · Requires Level 53',
		tags: <Tag>BoE</Tag>,
		iconUrl: `${ICONS}/inv_gauntlets_26.jpg`,
		lines: [
			{ left: '103 Armor', spaced: true },
			{ left: '+9 Stamina' },
			{ left: 'Equip: Improves your chance to get a critical strike by 1.0%.', tone: 'green', spaced: true },
			{ left: 'Equip: +28 Attack Power.', tone: 'green' },
			{ left: 'Devilsaur Armor (1/2)', tone: 'gold', spaced: true },
			{ left: 'Devilsaur Leggings', tone: 'grey', indent: true },
			{ left: 'Devilsaur Gauntlets', tone: 'yellow', indent: true },
			{ left: '(2) Set: Improves your chance to hit by 2.0%.', tone: 'grey', spaced: true },
		],
		money: 11701,
		link: { href: `${WOWHEAD}/item=15063`, label: 'View on Wowhead' },
	},
};

export const EnchantedWeapon: Story = {
	args: {
		name: 'Arcanite Reaper',
		quality: ItemQuality.ItemQualityRare,
		rank: undefined,
		subline: 'Two-Hand',
		sublineRight: 'Axe',
		note: 'Item Level 63 · Requires Level 58',
		tags: <Tag>BoE</Tag>,
		iconUrl: `${ICONS}/inv_axe_09.jpg`,
		lines: [
			{ left: '153 - 256 Damage', right: 'Speed 3.80', spaced: true },
			{ left: '(53.82 damage per second)' },
			{ left: '+13 Stamina' },
			{ left: 'Enchanted: Crusader', tone: 'green', icon: `${ICONS}/spell_holy_blessingofstrength.jpg` },
			{ left: 'Equip: +62 Attack Power.', tone: 'green', spaced: true },
		],
		money: 73036,
		link: { href: `${WOWHEAD}/item=12784`, label: 'View on Wowhead' },
	},
};

export const WithTags: Story = {
	args: {
		name: 'Ironfoe',
		quality: ItemQuality.ItemQualityEpic,
		rank: undefined,
		subline: 'Main Hand',
		sublineRight: 'Mace',
		note: 'Item Level 64 · Requires Level 60',
		iconUrl: `${ICONS}/inv_mace_10.jpg`,
		tags: (
			<>
				<Tag>BoP</Tag>
				<Tag>Unique-Eq.</Tag>
				<Pill tone="neutral" size="xs" rounded="xs" className="line-through opacity-60">
					Orc
				</Pill>
			</>
		),
		lines: [
			{ left: '73 - 136 Damage', right: 'Speed 2.40', spaced: true },
			{ left: '(43.54 damage per second)' },
			{
				segments: [
					{ text: 'Chance on hit: Attacks have a chance to grant 2 extra attacks on your next swing. ' },
					{ text: 'Attacks against Orcs are 2 times as likely to activate this effect.', muted: true },
				],
				tone: 'green',
				spaced: true,
			},
		],
		money: 85521,
		link: { href: `${WOWHEAD}/item=11684`, label: 'View on Wowhead' },
	},
};

export const SetBonusActive: Story = {
	args: {
		name: 'Devilsaur Gauntlets',
		quality: ItemQuality.ItemQualityRare,
		rank: undefined,
		subline: 'Hands',
		sublineRight: 'Leather',
		note: 'Item Level 58 · Requires Level 53',
		tags: <Tag>BoE</Tag>,
		iconUrl: `${ICONS}/inv_gauntlets_26.jpg`,
		lines: [
			{ left: 'Devilsaur Armor (2/2)', tone: 'gold', spaced: true },
			{ left: 'Devilsaur Leggings', tone: 'yellow', indent: true },
			{ left: 'Devilsaur Gauntlets', tone: 'yellow', indent: true },
			{ left: 'Set: Improves your chance to hit by 2.0%.', tone: 'green', spaced: true },
		],
		link: { href: `${WOWHEAD}/item=15063?level=60`, label: 'View on Wowhead' },
	},
};

export const SourceWithDrops: Story = {
	args: {
		name: 'Emperor Dagran Thaurissan',
		rank: undefined,
		subline: 'Blackrock Depths',
		iconUrl: undefined,
		action: undefined,
		tags: (
			<>
				<Tag>Dungeon</Tag>
				<Tag>Volcanic</Tag>
			</>
		),
		lines: [
			{ left: 'Drops (11)', tone: 'gold' },
			{ segments: [{ text: 'Ironfoe', className: 'text-quality-epic' }], right: 'Main Hand', tone: 'grey', highlight: true },
			{ segments: [{ text: 'Hand of Justice', className: 'text-quality-rare' }], right: 'Trinket', tone: 'grey' },
			{ segments: [{ text: 'Wristguards of Renown', className: 'text-quality-rare' }], right: 'Wrist', tone: 'grey' },
			{ left: '+8 more', tone: 'grey' },
		],
		link: { href: `${WOWHEAD}/npc=9019`, label: 'View on Wowhead' },
	},
};
