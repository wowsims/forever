import type { PlanEventKind, PlannerSelection } from '@features/encounter-planner/model/lanes';
import { addEvent } from '@features/encounter-planner/model/lanes';
import { validatePlan } from '@features/encounter-planner/model/validate';
import { DamageAmpType, EncounterPlan, MobType, PlanBossAbility_Kind, PlanTargets, type PresetTarget, SpellSchool, Target } from '@generated/proto/common';
import { fullStats } from '@testing/encounter_plan';
import { useState } from 'react';

export const PLAN_BASE_SECONDS = 180;

export const planTargetNames: ReadonlyArray<string> = ['Ragnaros', 'Son of Flame'];

export const planPresetTargets: ReadonlyArray<PresetTarget> = [
	{
		path: 'Molten Core/Son of Flame',
		target: Target.create({ id: 12143, name: 'Son of Flame', level: 62, mobType: MobType.MobTypeElemental, stats: fullStats() }),
	},
	{
		path: 'Blackwing Lair/Death Talon Wyrmguard',
		target: Target.create({ id: 12460, name: 'Death Talon Wyrmguard', level: 62, mobType: MobType.MobTypeDragonkin, stats: fullStats() }),
	},
];

const at = (fraction: number, jitter = 0) => ({ at: fraction, jitter });
const noRepeat = { interval: 0, jitter: 0, count: 0 };

export const emptyPlan = (): EncounterPlan => EncounterPlan.create();

/** One wave of two adds every 45 s, alive for 20 s each time, with a debuff amp on the adds. */
export const dynamicAddsPlan = (): EncounterPlan =>
	EncounterPlan.create({
		addWaves: [
			{
				name: 'Sons of Flame',
				adds: [Target.clone(planPresetTargets[0].target!), Target.clone(planPresetTargets[0].target!)],
				spawn: at(15 / 180, 2 / 180),
				lifetime: 20 / 180,
				repeat: { interval: 45 / 180, jitter: 3 / 180, count: 0 },
				executeProportion20: 0.2,
				executeProportion35: 0.35,
				killShare: 0.25,
			},
		],
		damageAmps: [
			{
				type: DamageAmpType.DamageAmpTypeTargetDebuff,
				percent: 10,
				start: at(15 / 180),
				end: at(35 / 180),
				repeat: { interval: 45 / 180, jitter: 0, count: 0 },
				targets: PlanTargets.create({ waveIndices: [0] }),
			},
		],
	});

/** Runs 10 yards out and back every 30 s, a few seconds either way, and stays 5 yards out for 4 s near the end. */
export const movementPlan = (): EncounterPlan =>
	EncounterPlan.create({
		moves: [
			{ at: at(20 / 180, 3 / 180), yards: 10, seconds: 0, repeat: { interval: 30 / 180, jitter: 0, count: 0 } },
			{ at: at(150 / 180), yards: 5, seconds: 4, repeat: noRepeat },
		],
	});

/**
 * The boss runs 20 yards off at 40 s, back to its first spot at 90 s over 5 s and off again in a move with a name, and
 * the adds of each spawn come to the player over 7 s.
 */
export const enemyMovesPlan = (): EncounterPlan =>
	EncounterPlan.create({
		...dynamicAddsPlan(),
		damageAmps: [],
		enemyMoves: [
			{ at: at(40 / 180), yards: 20 },
			{ at: at(90 / 180), seconds: 5 },
			{ wave: true, at: at(6 / 180), yards: 5, seconds: 7 },
			{ name: 'Whirlwind', at: at(120 / 180), yards: 30, seconds: 20 },
		],
	});

/**
 * Area damage: fire on the floor for 12 s every 50 s, a tick a second, the player stepping out of it with a move, and a
 * raid-wide blast every 40 s.
 */
export const areaDamagePlan = (): EncounterPlan =>
	EncounterPlan.create({
		bossAbilities: [
			{
				name: 'Lava Burst',
				kind: PlanBossAbility_Kind.Pulse,
				start: at(20 / 180),
				end: at(32 / 180),
				repeat: { interval: 50 / 180, jitter: 0, count: 0 },
				school: SpellSchool.SpellSchoolFire,
				minDamage: 500,
				maxDamage: 700,
				tickInterval: 1,
				tickJitter: 0.2,
				resistible: true,
				avoidable: true,
			},
			{
				name: 'Wrath of Ragnaros',
				kind: PlanBossAbility_Kind.AreaHit,
				start: at(30 / 180),
				repeat: { interval: 40 / 180, jitter: 0, count: 0 },
				school: SpellSchool.SpellSchoolFire,
				minDamage: 1500,
				maxDamage: 2000,
				resistible: true,
			},
		],
		moves: [{ at: at(26 / 180), yards: 10, seconds: 0, repeat: { interval: 50 / 180, jitter: 0, count: 0 } }],
	});

/** A tanking fight: a spell hit every 20 s, a strike, a thrash window and a swing pause, with health keyframes. */
export const customBossPlan = (): EncounterPlan =>
	EncounterPlan.create({
		bossHealth: [
			{ at: 0, healthPercent: 100 },
			{ at: 0.5, healthPercent: 40 },
			{ at: 1, healthPercent: 0 },
		],
		bossAbilities: [
			{
				kind: PlanBossAbility_Kind.SpellHit,
				start: at(10 / 180),
				repeat: { interval: 20 / 180, jitter: 0, count: 0 },
				school: SpellSchool.SpellSchoolFire,
				minDamage: 1800,
				maxDamage: 2200,
				castTime: 2,
				swingSpeedMultiplier: 1,
			},
			{
				kind: PlanBossAbility_Kind.Strike,
				start: at(30 / 180),
				repeat: { interval: 30 / 180, jitter: 0, count: 3 },
				weaponPercent: 150,
				swingSpeedMultiplier: 1,
			},
			{
				kind: PlanBossAbility_Kind.Thrash,
				start: at(60 / 180),
				end: at(100 / 180),
				procChance: 20,
				extraAttacks: 2,
				icd: 2,
				swingSpeedMultiplier: 1,
			},
			{
				kind: PlanBossAbility_Kind.SwingTiming,
				start: at(120 / 180, 2 / 180),
				end: at(128 / 180, 2 / 180),
			},
		],
	});

/** A tank swap on the boss: its other tank takes it for 15 s every 45 s. */
export const tankSwapPlan = (): EncounterPlan =>
	EncounterPlan.create({
		tankSwaps: [{ name: 'Taunt', targetIndex: 0, start: at(30 / 180), end: at(45 / 180), repeat: { interval: 45 / 180, jitter: 0, count: 0 } }],
	});

/** Two downtimes on the boss that overlap, which validation reports as an error. */
export const overlappingDowntimesPlan = (): EncounterPlan =>
	EncounterPlan.create({
		downtimes: [
			{ targetIndex: 0, start: at(40 / 180), end: at(70 / 180), clearDebuffs: true },
			{ targetIndex: 0, start: at(60 / 180), end: at(90 / 180), clearDebuffs: false },
			{ targetIndex: 1, start: at(100 / 180), end: at(120 / 180), clearDebuffs: false },
		],
	});

interface EditablePlan {
	plan: EncounterPlan;
	selected?: PlannerSelection;
	onChange: (plan: EncounterPlan) => void;
	onSelect: (ref: PlannerSelection | undefined) => void;
	onAdd?: (kind: PlanEventKind, targetIndex?: number) => void;
}

/** Holds the draft and the selection the way the planner does, so an edit, a click or an add lands in the story. */
export const useEditablePlan = ({ plan: initial, selected: initialSelected, onChange, onSelect, onAdd }: EditablePlan) => {
	const [plan, setPlan] = useState(initial);
	const [selected, setSelected] = useState(initialSelected);
	return {
		plan,
		selected,
		issues: validatePlan(plan, planTargetNames.length),
		onChange: (next: EncounterPlan) => {
			onChange(next);
			setPlan(next);
		},
		onSelect: (ref: PlannerSelection | undefined) => {
			onSelect(ref);
			setSelected(ref);
		},
		onAdd: (kind: PlanEventKind, targetIndex?: number) => {
			onAdd?.(kind, targetIndex);
			const next = EncounterPlan.clone(plan);
			setSelected(addEvent(next, kind, targetIndex));
			setPlan(next);
		},
	};
};
