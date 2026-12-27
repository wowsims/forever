import { type AddWave, EncounterPlan, EnemySide, MobType, PlanBossAbility_Kind, PlanBossAbility_Source, Target } from '@generated/proto/common';
import { eventAt } from '@testing/encounter_plan';
import { describe, expect, it, vi } from 'vitest';

import { defaultEvent } from '../../../model/lanes';
import { eventName, eventTooltip, eventValueText, occurrenceName, parseTip, serializeTip } from './tips';

// Renders a string as its last key segment and its options, so a test reads which string and values were picked.
vi.mock('@i18n/config', () => ({
	default: {
		t: (key: string, options?: Record<string, unknown>) => {
			const name = key.split('.').pop();
			return options ? `${name}(${Object.values(options).join(',')})` : name;
		},
	},
}));
vi.mock('@i18n/localization', () => ({ translateSpellSchool: (school: number) => String(school), translateMobType: (type: number) => `mob${type}` }));

describe('eventName', () => {
	it('uses the name of any kind, set or not, and counts the repeats from 2', () => {
		const plan = EncounterPlan.create({ downtimes: [{ ...defaultEvent('downtime'), name: 'Phase 2' }, defaultEvent('downtime')] });
		expect(eventName(plan, { kind: 'downtime', index: 0 })).toBe('Phase 2');
		expect(eventName(plan, { kind: 'downtime', index: 1 })).toBe('event_name(downtime,2)');
		expect(occurrenceName('Phase 2', 1)).toBe('Phase 2');
		expect(occurrenceName('Phase 2', 3)).toBe('occurrence_name(Phase 2,3)');
	});
});

describe('eventValueText', () => {
	const plan = EncounterPlan.create({
		downtimes: [eventAt('downtime', 0.5)],
		moves: [eventAt('move', 0.5)],
		bossHealth: [eventAt('bossHealth', 0.5)],
	});

	it('describes a span by its start and end, and a point by its time', () => {
		expect(eventValueText(plan, { kind: 'downtime', index: 0 }, 180, ['Boss'])).toBe('span_value(event_name(downtime,1),seconds(90),seconds(108))');
		expect(eventValueText(plan, { kind: 'move', index: 0 }, 180, ['Boss'])).toBe('point_value(event_name(move,1),seconds(90))');
		expect(eventValueText(plan, { kind: 'bossHealth', index: 0 }, 180, ['Boss'])).toBe(
			'health_value(event_name(boss_health,1),100,50,seconds(0),seconds(90))',
		);
	});

	it('reads a given window over the stored one', () => {
		expect(eventValueText(plan, { kind: 'downtime', index: 0 }, 180, ['Boss'], { start: 0.1, end: 0.2 })).toBe(
			'span_value(event_name(downtime,1),seconds(18),seconds(36))',
		);
	});
});

describe('eventTooltip', () => {
	const tip = (plan: EncounterPlan, kind: Parameters<typeof eventName>[1]['kind']) => eventTooltip(plan, { kind, index: 0 }, 180, ['Boss']);

	it("groups a wave's adds by level and mob type, counting a group of more than one", () => {
		const adds = [
			Target.create({ level: 60, mobType: MobType.MobTypeBeast }),
			Target.create({ level: 61, mobType: MobType.MobTypeDemon }),
			Target.create({ level: 60, mobType: MobType.MobTypeBeast }),
		];
		expect(tip(EncounterPlan.create({ addWaves: [{ ...defaultEvent('wave'), adds }] }), 'wave').lines[0]).toBe(
			`adds(3,add_group_count(60,mob${MobType.MobTypeBeast},2), add_group(61,mob${MobType.MobTypeDemon},1))`,
		);
	});

	it('describes a spell hit by what it deals, when it first fires and how often it repeats, with no end', () => {
		const ability = {
			...eventAt('ability', 0.25),
			minDamage: 3000,
			maxDamage: 5000,
			castTime: 2,
			repeat: { interval: 25 / 180, jitter: 0, count: 0 },
		};
		expect(tip(EncounterPlan.create({ bossAbilities: [ability] }), 'ability')).toEqual({
			title: 'spell_hit',
			lines: ['school_damage(0,3000,5000)', 'cast(seconds(2))', 'at(seconds(45))', 'every(seconds(25))'],
		});
		expect(eventValueText(EncounterPlan.create({ bossAbilities: [ability] }), { kind: 'ability', index: 0 }, 180, ['Boss'])).toBe(
			'point_value(event_name(ability,1),seconds(45))',
		);
	});

	it('describes a pulse by its damage, its ticks and who it hits, and says a window shorter than one interval ticks once', () => {
		const pulse = { ...eventAt('ability', 0.2), kind: PlanBossAbility_Kind.Pulse, minDamage: 500, maxDamage: 700, tickInterval: 1, tickJitter: 0.2 };
		pulse.resistible = true;
		expect(tip(EncounterPlan.create({ bossAbilities: [pulse] }), 'ability')).toEqual({
			title: 'pulse',
			lines: ['school_damage(0,500,700)', 'ticks_jitter(seconds(1),seconds(0.2))', 'hits_all', 'resistible', 'range(seconds(36),seconds(54))'],
		});
		const short = { ...pulse, tickInterval: 30, tickJitter: 0, resistible: false, avoidable: true };
		expect(tip(EncounterPlan.create({ bossAbilities: [short] }), 'ability').lines).toEqual([
			'school_damage(0,500,700)',
			'ticks(seconds(30))',
			'ticks_once',
			'hits_all',
			'environmental',
			'avoidable',
			'range(seconds(36),seconds(54))',
		]);
	});

	it('describes an area hit like a spell hit, with who it hits and no cast', () => {
		const areaHit = { ...eventAt('ability', 0.2), kind: PlanBossAbility_Kind.AreaHit, minDamage: 1500, maxDamage: 2000 };
		expect(tip(EncounterPlan.create({ bossAbilities: [areaHit] }), 'ability')).toEqual({
			title: 'area_hit',
			lines: ['school_damage(0,1500,2000)', 'hits_all', 'environmental', 'at(seconds(36))'],
		});
	});

	it('gives the share an area hit hits and its fear, and leaves out the damage of one that only fears', () => {
		const roar = { ...eventAt('ability', 0.2), kind: PlanBossAbility_Kind.AreaHit, minDamage: 0, maxDamage: 0, spareChance: 46.4, fearDuration: 2.99 };
		expect(tip(EncounterPlan.create({ bossAbilities: [roar] }), 'ability').lines).toEqual([
			'hits_share(53.6)',
			'environmental',
			'fears(seconds(3))',
			'at(seconds(36))',
		]);
	});

	it('names the caster and the cast time of a Boss area hit or pulse, and says a pulse its cast outlasts never ticks', () => {
		const boss = { source: PlanBossAbility_Source.Boss, castTime: 2, minDamage: 500, maxDamage: 700 };
		const areaHit = { ...eventAt('ability', 0.2), ...boss, kind: PlanBossAbility_Kind.AreaHit };
		expect(tip(EncounterPlan.create({ bossAbilities: [areaHit] }), 'ability').lines).toEqual([
			'school_damage(0,500,700)',
			'cast_by(Boss)',
			'cast(seconds(2))',
			'hits_all',
			'environmental',
			'at(seconds(36))',
		]);

		const pulse = { ...eventAt('ability', 0.2), ...boss, kind: PlanBossAbility_Kind.Pulse, tickInterval: 1 };
		expect(tip(EncounterPlan.create({ bossAbilities: [pulse] }), 'ability').lines).toEqual([
			'school_damage(0,500,700)',
			'cast_by(Boss)',
			'cast(seconds(2))',
			'ticks(seconds(1))',
			'hits_all',
			'environmental',
			'range(seconds(36),seconds(54))',
		]);
		// The window is 18 s long, so a 2 s cast leaves 16 s for ticks.
		const lines = (ability: typeof pulse) => tip(EncounterPlan.create({ bossAbilities: [ability] }), 'ability').lines;
		expect(lines({ ...pulse, targetIndex: 1, tickInterval: 17 })).toEqual(expect.arrayContaining(['cast_by(target_name(2))', 'ticks_once']));
		expect(lines({ ...pulse, castTime: 20 })).toContain('ticks_none');
	});

	it('describes a window ability by its range', () => {
		const thrash = { ...eventAt('ability', 0.2), kind: PlanBossAbility_Kind.Thrash, procChance: 20 };
		expect(tip(EncounterPlan.create({ bossAbilities: [thrash] }), 'ability')).toEqual({
			title: 'thrash',
			lines: ['proc(20)', 'extra_attacks(1)', 'range(seconds(36),seconds(54))'],
		});
	});

	it('describes a wave, a move, a downtime, an amp and a boss health segment', () => {
		const wave = {
			...eventAt('wave', 0.1),
			adds: [Target.create({ level: 60 })],
			name: 'Add',
			spawn: { at: 10 / 180, jitter: 2 / 180 },
			lifetime: 20 / 180,
		};
		expect(tip(EncounterPlan.create({ addWaves: [wave] }), 'wave')).toEqual({
			title: 'wave(Add)',
			lines: ['adds(1,add_group(60,mob0,1))', 'spawns_jitter(seconds(10),seconds(2))', 'lives(seconds(20))', 'kill_share(25)'],
		});
		const waveLines = (own: Partial<AddWave>) => tip(EncounterPlan.create({ addWaves: [{ ...wave, ...own }] }), 'wave').lines;
		expect(waveLines({ walkInYards: 40 })).toContain('walks_in(40,seconds(5))');
		expect(waveLines({ walkInYards: 40, walkInSeconds: 6 })).toContain('walks_in(40,seconds(6))');
		expect(waveLines({ standsAt: 30 })).toContain('stands_left(30)');
		expect(waveLines({ lifetimeJitter: 5 / 180, attackFirst: true })).toEqual(
			expect.arrayContaining(['lives_jitter(seconds(20),seconds(5))', 'attacked_first']),
		);
		expect(waveLines({ standsAt: 30, side: EnemySide.EnemySideBehind })).toContain('stands_behind(30)');
		const move = { ...defaultEvent('move'), yards: 5, repeat: { interval: 10 / 180, jitter: 0, count: 0 } };
		expect(tip(EncounterPlan.create({ moves: [move] }), 'move')).toEqual({
			title: 'move',
			lines: ['at(seconds(72))', 'move_yards(5,seconds(1.4))', 'every(seconds(10))'],
		});
		expect(tip(EncounterPlan.create({ moves: [{ ...move, yards: 7, seconds: 3 }] }), 'move').lines).toEqual([
			'at(seconds(72))',
			'move_yards(7,seconds(5))',
			'move_stays(seconds(3))',
			'every(seconds(10))',
		]);
		expect(tip(EncounterPlan.create({ downtimes: [eventAt('downtime', 0.5)] }), 'downtime')).toEqual({
			title: 'downtime',
			lines: ['Boss', 'range(seconds(90),seconds(108))', 'clears_debuffs'],
		});
		expect(tip(EncounterPlan.create({ damageAmps: [eventAt('amp', 0.2)] }), 'amp')).toEqual({
			title: 'amp',
			lines: ['amp_value(caster_buff,10)', 'range(seconds(36),seconds(54))'],
		});
		const health = EncounterPlan.create({ bossHealth: [{ ...eventAt('bossHealth', 0.5), healthPercent: 65 }] });
		expect(tip(health, 'bossHealth')).toEqual({ title: 'event_name(boss_health,1)', lines: ['health(100,65)', 'range(seconds(0),seconds(90))'] });
	});

	it('describes a tank swap by its target, its window and repeat, and which attacks move to the other tank', () => {
		const swap = { ...eventAt('tankSwap', 0.5), targetIndex: 1, repeat: { interval: 30 / 180, jitter: 0, count: 0 } };
		expect(eventTooltip(EncounterPlan.create({ tankSwaps: [swap] }), { kind: 'tankSwap', index: 0 }, 180, ['Boss', 'Add'])).toEqual({
			title: 'tank_swap',
			lines: ['Add', 'range(seconds(90),seconds(108))', 'every(seconds(30))', 'tank_swap_moves', 'tank_swap_stays', 'tank_swap_tank'],
		});
	});

	it('describes an enemy move by who goes where, when and how fast, and a move of a wave by how often the wave spawns', () => {
		const move = { ...eventAt('enemyMove', 0.1), repeat: { interval: 30 / 180, jitter: 0, count: 0 } };
		const wave = { ...eventAt('wave', 0.5), name: 'Adds', repeat: { interval: 45 / 180, jitter: 0, count: 0 } };
		const plan = EncounterPlan.create({ addWaves: [wave], enemyMoves: [move] });
		expect(tip(plan, 'enemyMove')).toEqual({
			title: 'enemy_move',
			lines: ['enemy_move_label(enemy_move_to(20),Boss)', 'at(seconds(18))', 'run_speed', 'every(seconds(30))'],
		});
		Object.assign(plan.enemyMoves[0], { yards: 0, seconds: 5 });
		expect(tip(plan, 'enemyMove').lines).toEqual(['enemy_move_label(enemy_move_back,Boss)', 'at(seconds(18))', 'takes(seconds(5))', 'every(seconds(30))']);
		plan.enemyMoves[0].wave = true;
		expect(tip(plan, 'enemyMove').lines).toEqual([
			'enemy_move_label(enemy_move_to_boss,Adds)',
			'at(seconds(108))',
			'takes(seconds(5))',
			'every(seconds(45))',
		]);
	});

	it('reads a given window over the stored one', () => {
		const downtime = EncounterPlan.create({ downtimes: [eventAt('downtime', 0.5)] });
		expect(eventTooltip(downtime, { kind: 'downtime', index: 0 }, 180, ['Boss'], { start: 0.1, end: 0.2 }).lines).toContain(
			'range(seconds(18),seconds(36))',
		);
	});
});

describe('serializeTip', () => {
	it('keeps the title and each rule on its own line through the attribute', () => {
		const tip = { title: 'Adds #2 — Wave', lines: ['Lives 10s', 'Every 30s'] };
		expect(serializeTip(tip)).toBe('Adds #2 — Wave\nLives 10s\nEvery 30s');
		expect(parseTip(serializeTip(tip))).toEqual(tip);
		expect(parseTip(undefined)).toBeUndefined();
	});
});
