import {
	AreaType,
	Encounter as EncounterProto,
	EncounterPlan,
	MobType,
	PlanBossAbility,
	PlanDowntime,
	SpellSchool,
	Stat,
	Target as TargetProto,
} from '@generated/proto/common';
import { ENCOUNTER_DEFAULTS } from '@sim/constants/encounter';
import { onyxiaMeleePlan, onyxiaRangedPlan } from '@sim/proto/sim_tables_auto_gen';
import { Stats } from '@sim/proto/stats';
import { onyxiaDPSEncounterProto } from '@sim/raid/onyxia';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { enemyMovesPlan } from '@testing/storybook/fixtures/encounter_plan';

import { EncounterCard } from './EncounterCard';

const BOSS_STATS = Stats.fromMap({ [Stat.StatHealth]: 1_428_900, [Stat.StatArmor]: 3731, [Stat.StatAttackPower]: 320 }).asProtoArray();

const boss = (id: number, name: string) =>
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
	});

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

/** A boss and its add. With no zone the zone reads None. */
export const DynamicAdds: Story = {
	args: {
		name: 'Dynamic Adds',
		encounter: EncounterProto.create({ ...ENCOUNTER_DEFAULTS, targets: [boss(99999, 'Dynamic Boss'), DYNAMIC_ADD] }),
		zoneName: undefined,
	},
};

/** As a tank sees it: the table adds each target's swing speed and damage. */
export const DynamicAddsForTank: Story = {
	args: { ...DynamicAdds.args, showAttacks: true },
};

/** Two targets of different mob types: a chip for each mob type, and one for each flag any target has. */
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

/** A chip for each condition that is set. */
export const Conditions: Story = {
	args: {
		name: 'Night in autumn',
		source: 'saved',
		encounter: EncounterProto.create({
			...ENCOUNTER_DEFAULTS,
			targets: [boss(31146, 'Raid Target')],
			timeOfDay: AreaType.AreaTypeNight,
			season: AreaType.AreaTypeAutumn,
			inWater: true,
		}),
	},
};

/**
 * A preset with a plan: its add waves, abilities and moves. The bar shades its downtime, and its execute windows sit
 * where its boss health curve crosses 35% and 20%. An ability list too long for one line wraps, with its label on the first line.
 */
export const OnyxiaMelee: Story = {
	args: { name: "Onyxia's Lair/Onyxia - Melee", encounter: onyxiaDPSEncounterProto(onyxiaMeleePlan()), zoneName: "Onyxia's Lair" },
};

/** The ranged plan has two downtimes, each with its own legend entry. */
export const OnyxiaRanged: Story = {
	args: { name: "Onyxia's Lair/Onyxia - Ranged", encounter: onyxiaDPSEncounterProto(onyxiaRangedPlan()), zoneName: "Onyxia's Lair" },
};

/** A downtime that runs into the execute windows: the windows draw over it. */
export const DowntimeInExecute: Story = {
	args: {
		name: 'Submerge',
		encounter: EncounterProto.create({
			...ENCOUNTER_DEFAULTS,
			targets: [boss(31146, 'Raid Target')],
			plan: EncounterPlan.create({
				downtimes: [PlanDowntime.create({ name: 'Submerge', start: { at: 0.55, jitter: 0 }, end: { at: 0.75, jitter: 0 } })],
				bossAbilities: [PlanBossAbility.create({ name: 'Tidal Surge' })],
			}),
		}),
	},
};

/** A plan of enemy moves, beside its wave. */
export const EnemyMoves: Story = {
	args: {
		name: 'Enemy moves',
		encounter: EncounterProto.create({ ...ENCOUNTER_DEFAULTS, targets: [boss(31146, 'Raid Target')], plan: enemyMovesPlan() }),
	},
};

/** A long name wraps inside the card, and an untanked target gets no tank chip. */
export const LongName: Story = {
	args: {
		name: "Raid/Ahn'Qiraj/Princess Yauj, Vem and Lord Kri",
		encounter: EncounterProto.create({
			...ENCOUNTER_DEFAULTS,
			targets: [boss(99996, 'Princess Yauj, Bug Trio Matriarch of the Hive'), TargetProto.create({ ...DYNAMIC_ADD, name: 'Lord Kri', tankIndex: -1 })],
		}),
	},
};

/** A saved encounter with no targets: no target rows and no mob type. */
export const NoTargets: Story = {
	args: { name: 'Empty', source: 'saved', encounter: EncounterProto.create({ ...ENCOUNTER_DEFAULTS, targets: [] }) },
};

/** An entry of My encounters, badged as one. */
export const MyEncounter: Story = { args: { name: 'Two adds', source: 'my_encounter' } };

/** The current encounter is neither a preset nor saved, so its card has no badge. */
export const CurrentEncounter: Story = { args: { name: 'Current encounter', source: undefined } };
