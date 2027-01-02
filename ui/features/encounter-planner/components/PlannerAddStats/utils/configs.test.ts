import { Class, CreatureFamily, EnemySide, MobType, PresetTarget, Stat, Target as TargetProto } from '@generated/proto/common';
import { CREATURE_ARMOR_BY_CLASS } from '@sim/proto/sim_tables_auto_gen';
import type { Encounter } from '@sim/raid/encounter';
import { describe, expect, it } from 'vitest';

import {
	booleanConfigs,
	creatureFamilyConfig,
	type EncounterTargetFieldContext,
	identityFlagConfigs,
	levelConfig,
	mobTypeConfig,
	npcConfig,
	presetTargetConfig,
	sideConfig,
	standsAtConfig,
	type TargetFieldContext,
	unitClassConfig,
} from './configs';

const contextOf = (target: TargetProto): TargetFieldContext => ({
	idPrefix: 'target-0',
	getTarget: () => target,
	modifyTarget: edit => edit(target),
});

describe('identityFlagConfigs', () => {
	it('shows Immune to Bleeds off by default', () => {
		const target = TargetProto.create();
		const bleedImmune = identityFlagConfigs(contextOf(target)).find(config => config.id.endsWith('bleed-immune'))!;

		expect(bleedImmune.getValue?.(null)).toBe(false);
		bleedImmune.setValue?.(null, true);
		expect(target.bleedImmune).toBe(true);
		expect(bleedImmune.getValue?.(null)).toBe(true);
	});
});

describe('creature family', () => {
	it('drops the family on a new mob type that does not hold it, and keeps one the new mob type holds', () => {
		const target = TargetProto.create({ mobType: MobType.MobTypeHumanoid });
		const context = contextOf(target);
		creatureFamilyConfig(context, target).setValue(null, CreatureFamily.CreatureFamilyNaga);
		mobTypeConfig(context).setValue(null, MobType.MobTypeBeast);
		expect(target.creatureFamily).toBe(CreatureFamily.CreatureFamilyUnknown);

		target.creatureFamily = CreatureFamily.CreatureFamilyAquatic;
		mobTypeConfig(context).setValue(null, MobType.MobTypeElemental);
		expect(target.creatureFamily).toBe(CreatureFamily.CreatureFamilyAquatic);
	});

	it('offers a family that the mob type does not hold while the target has it', () => {
		const target = TargetProto.create({ creatureFamily: CreatureFamily.CreatureFamilyAquatic });
		const values = creatureFamilyConfig(contextOf(target), target).values.map(({ value }) => value);
		expect(values).toEqual([CreatureFamily.CreatureFamilyUnknown, CreatureFamily.CreatureFamilyAquatic]);
	});
});

describe('unit class', () => {
	it("sets the class and the armor to the game files' creature armor of that class at the target's level, and leaves a warrior unset", () => {
		const target = TargetProto.create({ level: 63 });
		const context = contextOf(target);
		const paladin = CREATURE_ARMOR_BY_CLASS[Class.ClassPaladin]![63]!;
		expect(paladin).toBeLessThan(CREATURE_ARMOR_BY_CLASS[Class.ClassWarrior]![63]!);

		unitClassConfig(context).setValue(null, Class.ClassPaladin);
		expect(target.unitClass).toBe(Class.ClassPaladin);
		expect(target.stats[Stat.StatArmor]).toBe(paladin);

		levelConfig(context).setValue(null, 60);
		expect(target.stats[Stat.StatArmor]).toBe(CREATURE_ARMOR_BY_CLASS[Class.ClassPaladin]![60]);

		unitClassConfig(context).setValue(null, Class.ClassWarrior);
		expect(target.unitClass).toBe(Class.ClassUnknown);
		expect(unitClassConfig(context).getValue(null)).toBe(Class.ClassWarrior);
		expect(target.stats[Stat.StatArmor]).toBe(CREATURE_ARMOR_BY_CLASS[Class.ClassWarrior]![60]);
	});
});

describe('standsAtConfig and sideConfig', () => {
	it('give the target a distance and a side, which leave it the preset it was picked from', () => {
		const preset = PresetTarget.create({ path: 'Molten Core/Lucifron', target: TargetProto.create({ id: 12118, name: 'Lucifron' }) });
		const target = TargetProto.create({ id: 12118, name: 'Boss' });
		const context: EncounterTargetFieldContext = {
			...contextOf(target),
			encounter: { sim: { db: { getAllPresetTargets: () => [preset] } } } as unknown as Encounter,
			targetIndex: 0,
		};
		const field = standsAtConfig(context);
		expect(field.getValue(null)).toBe(0);
		field.setValue(null, 30);
		expect(target.standsAt).toBe(30);
		sideConfig(context).setValue(null, EnemySide.EnemySideBehind);
		expect(target.side).toBe(EnemySide.EnemySideBehind);
		expect(npcConfig(context).getValue(null)).toBe(0);
	});
});

describe('booleanConfigs', () => {
	it('enables the dual-wield miss penalty only while dual wield is on', () => {
		const target = TargetProto.create({ dualWield: false });
		const penalty = booleanConfigs(contextOf(target)).find(config => config.id.endsWith('dw-miss-penalty'))!;
		expect(penalty.enableWhen?.(null)).toBe(false);

		target.dualWield = true;
		expect(penalty.enableWhen?.(null)).toBe(true);
	});
});

// Encounters register a preset per raid size and difficulty, all sharing one npc id, which is the field's value and
// all the sim reads the target from.
describe('presetTargetConfig', () => {
	const preset = (path: string, id: number) => PresetTarget.create({ path, target: TargetProto.create({ id }) });
	const options = (presets: Array<PresetTarget>) => {
		const context: EncounterTargetFieldContext = {
			...contextOf(TargetProto.create()),
			encounter: { sim: { db: { getAllPresetTargets: () => presets } } } as unknown as Encounter,
			targetIndex: 0,
		};
		return presetTargetConfig(context).values.map(entry => entry.name);
	};

	it('offers one option per npc id, the first preset registered under it', () => {
		expect(
			options([preset('Molten Core/Lucifron', 12118), preset('Molten Core/Lucifron (alternate)', 12118), preset('x/Ragnaros', 11502)]).slice(1),
		).toEqual(['Molten Core/Lucifron', 'x/Ragnaros']);
	});
});
