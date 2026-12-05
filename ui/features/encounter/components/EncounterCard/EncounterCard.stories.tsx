import { Encounter as EncounterProto, InputType, MobType, SpellSchool, Stat, Target as TargetProto, TargetInput } from '@generated/proto/common';
import { ENCOUNTER_DEFAULTS } from '@sim/constants/encounter';
import { Stats } from '@sim/proto/stats';
import type { Meta, StoryObj } from '@storybook/react-vite';

import { EncounterCard } from './EncounterCard';

const BOSS_STATS = Stats.fromMap({ [Stat.StatHealth]: 1_428_900, [Stat.StatArmor]: 3731, [Stat.StatAttackPower]: 320 }).asProtoArray();

const boss = (id: number, name: string, targetInputs: Array<TargetInput> = []) =>
	TargetProto.create({
		id,
		name,
		level: 63,
		mobType: MobType.MobTypeUnknown,
		tankIndex: 0,
		stats: BOSS_STATS,
		spellSchool: SpellSchool.SpellSchoolPhysical,
		swingSpeed: 2,
		minBaseDamage: 2601,
		damageSpread: 0.5,
		parryHaste: true,
		canCrush: true,
		targetInputs,
	});

const number = (label: string, numberValue: number) => TargetInput.create({ label, inputType: InputType.Number, numberValue });

const DYNAMIC_BOSS_INPUTS = [
	number('Add(s) respawn Time', 10),
	number('Add(s) lifetime', 20),
	number('Add(s) spawn delay', 10),
	number('Kill share %', 20),
	TargetInput.create({ label: 'Apply debuffs to adds', inputType: InputType.Bool, boolValue: true }),
	TargetInput.create({ label: 'Debuff delay', inputType: InputType.Number, shownBy: 'Apply debuffs to adds' }),
	TargetInput.create({ label: 'Debuff jitter', inputType: InputType.Number, shownBy: 'Apply debuffs to adds' }),
];

const DYNAMIC_ADD = TargetProto.create({
	id: 99998,
	name: 'Dynamic Add',
	level: 63,
	mobType: MobType.MobTypeUnknown,
	tankIndex: 1,
	stats: Stats.fromMap({ [Stat.StatArmor]: 6193, [Stat.StatAttackPower]: 320 }).asProtoArray(),
	spellSchool: SpellSchool.SpellSchoolPhysical,
	swingSpeed: 1.5,
	minBaseDamage: 5240,
	damageSpread: 0.4,
});

const meta = {
	title: 'Features/Encounter/EncounterCard',
	component: EncounterCard,
	tags: ['autodocs'],
	args: {
		name: 'Raid Target',
		source: 'preset',
		encounter: EncounterProto.create({ ...ENCOUNTER_DEFAULTS, targets: [boss(31146, 'Raid Target')] }),
		zoneName: 'Molten Core',
	},
	argTypes: { encounter: { control: false } },
	// The tooltip that shows the card draws its frame.
	decorators: [
		Story => (
			<div className="inline-block border border-surface-border bg-overlay">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof EncounterCard>;

export default meta;
type Story = StoryObj<typeof meta>;

export const RaidTarget: Story = {};

/** The boss carries the adds' inputs, the add has none; with no zone the zone chip reads None. */
export const DynamicAdds: Story = {
	args: {
		name: 'Dynamic Adds',
		encounter: EncounterProto.create({ ...ENCOUNTER_DEFAULTS, targets: [boss(99999, 'Dynamic Boss', DYNAMIC_BOSS_INPUTS), DYNAMIC_ADD] }),
		zoneName: undefined,
	},
};

/** Two targets of different mob types: one mob type chip each, and a flag chip when any target has the flag. */
export const MixedTargets: Story = {
	args: {
		name: 'Two Bosses',
		encounter: EncounterProto.create({
			...ENCOUNTER_DEFAULTS,
			targets: [
				TargetProto.create({ ...boss(99997, 'Dragon'), mobType: MobType.MobTypeDragonkin }),
				TargetProto.create({ ...DYNAMIC_ADD, name: 'Demon', mobType: MobType.MobTypeDemon, dualWield: true }),
			],
		}),
	},
};

/** A saved encounter with no targets: no table and no target chips. */
export const NoTargets: Story = {
	args: { name: 'Empty', source: 'saved', encounter: EncounterProto.create({ ...ENCOUNTER_DEFAULTS, targets: [] }) },
};
