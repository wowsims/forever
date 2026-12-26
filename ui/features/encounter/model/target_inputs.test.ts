import { AddWave, Encounter as EncounterProto, EncounterPlan, InputType, PresetTarget, Target as TargetProto, TargetInput } from '@generated/proto/common';
import { Encounter } from '@sim/raid/encounter';
import type { Sim } from '@sim/sim';
import { createSimStore } from '@sim/state/sim_store';
import { describe, expect, it } from 'vitest';

import { repairTargetInputs } from './target_inputs';

const BOSS_ID = 1;

const soakers = (numberValue: number) => TargetInput.create({ label: 'Soakers', inputType: InputType.Number, numberValue });
const strategy = (enumValue: number) => TargetInput.create({ label: 'Strategy', inputType: InputType.Enum, enumOptions: ['Mix', 'Solo'], enumValue });
const enrages = TargetInput.create({ label: 'Enrages', inputType: InputType.Bool });
const stale = TargetInput.create({ label: 'Add(s) lifetime', inputType: InputType.Number, numberValue: 20 });

const preset = PresetTarget.create({
	path: 'preset-boss',
	target: TargetProto.create({ id: BOSS_ID, targetInputs: [soakers(0), strategy(0), enrages] }),
});

const boss = (...targetInputs: TargetInput[]) => TargetProto.create({ id: BOSS_ID, name: 'Saved boss', targetInputs });

const load = (proto: Partial<EncounterProto>) => {
	const store = createSimStore();
	const sim = { store, db: { getAllPresetTargets: () => [preset] } } as unknown as Sim;
	const encounter = new Encounter(sim);
	encounter.fromProto(EncounterProto.create(proto));
	return { encounter, store };
};

describe('repairTargetInputs', () => {
	it("gives every target its preset's inputs, keeping the saved values of the inputs that still exist", () => {
		const { encounter } = load({ targets: [boss(stale, soakers(3)), boss(strategy(1), stale)] });

		repairTargetInputs(encounter);

		expect(encounter.getTargets()).toEqual([boss(soakers(3), strategy(0), enrages), boss(soakers(0), strategy(1), enrages)]);
	});

	it("drops a saved value of another kind, and an enum value past the preset's options", () => {
		const bool = TargetInput.create({ label: 'Soakers', inputType: InputType.Bool, boolValue: true });
		const { encounter } = load({ targets: [boss(bool, strategy(5))] });

		repairTargetInputs(encounter);

		expect(encounter.primaryTarget.targetInputs).toEqual([soakers(0), strategy(0), enrages]);
	});

	it("repairs the plan's add templates", () => {
		const plan = EncounterPlan.create({ addWaves: [AddWave.create({ adds: [boss(stale)] })] });
		const { encounter } = load({ targets: [boss()], plan });

		repairTargetInputs(encounter);

		expect(encounter.getPlan().addWaves[0].adds).toEqual([boss(soakers(0), strategy(0), enrages)]);
	});

	it('clears the inputs of a target and of a plan add with no preset', () => {
		const unknown = TargetProto.create({ id: 99999, targetInputs: [stale] });
		const plan = EncounterPlan.create({ addWaves: [AddWave.create({ adds: [unknown] })] });
		const { encounter } = load({ targets: [unknown], plan });

		repairTargetInputs(encounter);

		expect(encounter.primaryTarget.targetInputs).toEqual([]);
		expect(encounter.getPlan().addWaves[0].adds[0].targetInputs).toEqual([]);
	});

	it('writes nothing when the inputs already fit', () => {
		const { encounter, store } = load({ targets: [boss(soakers(2), strategy(1), enrages)] });
		const before = store.getState();

		repairTargetInputs(encounter);

		expect(store.getState()).toBe(before);
	});

	it("leaves the database's preset untouched when a repaired input is edited in place", () => {
		const { encounter } = load({ targets: [boss()] });

		repairTargetInputs(encounter);
		encounter.primaryTarget.targetInputs[0].numberValue = 9;

		expect(preset.target!.targetInputs[0].numberValue).toBe(0);
	});

	it('leaves an encounter with no targets alone', () => {
		const { encounter } = load({});

		expect(() => repairTargetInputs(encounter)).not.toThrow();
		expect(encounter.getTargets()).toHaveLength(0);
	});
});
