import {
	AreaType,
	Encounter as EncounterProto,
	HealingModel,
	InputType,
	PresetEncounter,
	PresetTarget,
	Target as TargetProto,
	TargetInput,
} from '@generated/proto/common';
import { describe, expect, it, vi } from 'vitest';

import type { Sim } from '../sim';
import { createSimStore } from '../state/sim_store';
import { Encounter, encounterAreaTypes } from './encounter';

const ZONES: Record<number, { id: number; name: string; areaTypes: Array<AreaType>; parentZoneId?: number }> = {
	2677: { id: 2677, name: 'Blackwing Lair', areaTypes: [AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic] },
	44: { id: 44, name: 'Redridge Mountains', areaTypes: [AreaType.AreaTypeForestGrassland, AreaType.AreaTypeMountainous] },
	1: { id: 1, name: 'Nowhere', areaTypes: [] },
	45: { id: 45, name: 'Southern Peaks', areaTypes: [AreaType.AreaTypeSnowy], parentZoneId: 44 },
	46: { id: 46, name: 'Looped', areaTypes: [AreaType.AreaTypeDesert], parentZoneId: 47 },
	47: { id: 47, name: 'Loop', areaTypes: [AreaType.AreaTypeHaunted], parentZoneId: 46 },
};
const NPC_ZONES: Record<number, number> = { 11583: 2677, 71543: 1, 71544: 45 };
const db = {
	getZone: (id: number) => ZONES[id] ?? null,
	getNpc: (id: number) => (NPC_ZONES[id] ? { id, name: '', zoneId: NPC_ZONES[id] } : null),
};
const makeEncounter = () => new Encounter({ store: createSimStore(), db } as unknown as Sim);

const presetEncounter = () =>
	PresetEncounter.create({
		path: 'raid/preset-boss',
		targets: [
			PresetTarget.create({
				path: 'preset-boss',
				target: TargetProto.create({
					id: 71543,
					name: 'Preset Boss',
					level: 93,
					swingSpeed: 2,
					targetInputs: [TargetInput.create({ label: 'Adds', inputType: InputType.Number, numberValue: 3 })],
				}),
			}),
		],
	});

describe('Encounter', () => {
	it.each([
		['applyPreset', (encounter: Encounter, preset: PresetEncounter) => encounter.applyPreset(preset)],
		['applyPresetTarget', (encounter: Encounter, preset: PresetEncounter) => encounter.applyPresetTarget(preset.targets[0], 0)],
	] as const)('%s stores a copy of the preset target, down to the nested target inputs', (_name, apply) => {
		const preset = presetEncounter();
		const dbTarget = preset.targets[0].target!;
		const encounter = makeEncounter();

		apply(encounter, preset);

		const stored = encounter.getTarget(0)!;
		expect(stored).not.toBe(dbTarget);
		expect(stored.targetInputs[0]).not.toBe(dbTarget.targetInputs[0]);
		expect(TargetProto.equals(stored, dbTarget)).toBe(true);
	});

	describe('area types', () => {
		it('holds a set: duplicates and Unknown drop, the order is the enum order', () => {
			const encounter = makeEncounter();

			encounter.setAreaTypes([AreaType.AreaTypeHaunted, AreaType.AreaTypeUnknown, AreaType.AreaTypeForestGrassland, AreaType.AreaTypeHaunted]);

			expect(encounter.getAreaTypes()).toEqual([AreaType.AreaTypeForestGrassland, AreaType.AreaTypeHaunted]);
		});

		it('takes its set from a zone, and forgets the zone once the set is edited by hand', () => {
			const encounter = makeEncounter();

			encounter.setZone(2677);
			expect(encounter.getZoneId()).toBe(2677);
			expect(encounter.getAreaTypes()).toEqual([AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic]);

			encounter.setAreaTypes([...encounter.getAreaTypes(), AreaType.AreaTypeSnowy]);
			expect(encounter.getZoneId()).toBe(0);
			expect(encounter.getAreaTypes()).toEqual([AreaType.AreaTypeSnowy, AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic]);

			encounter.setZone(0);
			expect(encounter.getAreaTypes()).toEqual([AreaType.AreaTypeSnowy, AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic]);
			encounter.setZone(999999);
			expect(encounter.getZoneId()).toBe(0);
		});

		it('gives a sub-zone its own areas and those of the zones it lies in', () => {
			const encounter = makeEncounter();

			encounter.setZone(45);
			expect(encounter.getZoneId()).toBe(45);
			expect(encounter.getAreaTypes()).toEqual([AreaType.AreaTypeForestGrassland, AreaType.AreaTypeMountainous, AreaType.AreaTypeSnowy]);

			encounter.setZone(46);
			expect(encounter.getAreaTypes()).toEqual([AreaType.AreaTypeDesert, AreaType.AreaTypeHaunted]);

			encounter.applyPreset(PresetEncounter.create({ targets: [PresetTarget.create({ target: TargetProto.create({ id: 71544 }) })] }));
			expect(encounter.getZoneId()).toBe(45);
			expect(encounter.getAreaTypes()).toEqual([AreaType.AreaTypeForestGrassland, AreaType.AreaTypeMountainous, AreaType.AreaTypeSnowy]);
		});

		it('fills the zone in from a preset boss whose zone the database knows, and leaves it for one it does not', () => {
			const encounter = makeEncounter();
			encounter.setZone(44);

			encounter.applyPreset(PresetEncounter.create({ targets: [PresetTarget.create({ target: TargetProto.create({ id: 11583 }) })] }));
			expect(encounter.getZoneId()).toBe(2677);
			expect(encounter.getAreaTypes()).toEqual([AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic]);

			encounter.applyPreset(presetEncounter());
			expect(encounter.getZoneId()).toBe(2677);
		});

		it('survives the proto round trip and clears on a proto without any', () => {
			const encounter = makeEncounter();
			encounter.setAreaTypes([AreaType.AreaTypeDesert, AreaType.AreaTypeCavernous]);

			const proto = encounter.toProto();
			expect(proto.areaTypes).toEqual([AreaType.AreaTypeDesert, AreaType.AreaTypeCavernous]);
			expect(proto.zoneId).toBe(0);

			const other = makeEncounter();
			other.fromProto(proto);
			expect(other.getAreaTypes()).toEqual([AreaType.AreaTypeDesert, AreaType.AreaTypeCavernous]);

			encounter.setZone(44);
			other.fromProto(encounter.toProto());
			expect(other.getZoneId()).toBe(44);
			expect(other.getAreaTypes()).toEqual([AreaType.AreaTypeForestGrassland, AreaType.AreaTypeMountainous]);

			other.fromProto(EncounterProto.create({ targets: [Encounter.defaultTargetProto()] }));
			expect(other.getAreaTypes()).toEqual([]);
		});

		it('keeps the time of day, the season and the water through a new zone, and the zone through them', () => {
			const encounter = makeEncounter();
			const { store } = encounter.sim;
			encounter.setZone(44);
			encounter.setTimeOfDay(AreaType.AreaTypeNight);
			encounter.setSeason(AreaType.AreaTypeAutumn);
			encounter.setInWater(true);
			expect(encounter.getZoneId()).toBe(44);

			encounter.setZone(2677);
			const inAll = [AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic, AreaType.AreaTypeNight, AreaType.AreaTypeWater, AreaType.AreaTypeAutumn];
			expect(encounterAreaTypes(store.getState().encounter)).toEqual(inAll);

			const other = makeEncounter();
			other.fromProto(encounter.toProto());
			expect(encounterAreaTypes(other.sim.store.getState().encounter)).toEqual(inAll);

			other.fromProto(EncounterProto.create({ targets: [Encounter.defaultTargetProto()] }));
			expect(encounterAreaTypes(other.sim.store.getState().encounter)).toEqual([]);
		});
	});

	it('leaves the database preset untouched when a writer edits the applied target in place', () => {
		const preset = presetEncounter();
		const dbTarget = preset.targets[0].target!;
		const encounter = makeEncounter();

		encounter.applyPreset(preset);
		const stored = encounter.getTarget(0)!;
		stored.level = 88;
		stored.targetInputs[0].numberValue = 9;

		expect(dbTarget.level).toBe(93);
		expect(dbTarget.targetInputs[0].numberValue).toBe(3);
	});

	it("gives a preset's healing model to the tanks and leaves the other players' alone", () => {
		const player = (isTankSpec: boolean) => ({ playerSpec: { isTankSpec }, setHealingModel: vi.fn() });
		const tank = player(true);
		const dps = player(false);
		const encounter = new Encounter({ store: createSimStore(), db, raid: { getActivePlayers: () => [tank, dps] } } as unknown as Sim);
		const healingModel = HealingModel.create({ hps: 1337, cadenceSeconds: 0.39 });

		encounter.applyPreset(PresetEncounter.create({ ...presetEncounter(), healingModel }));

		expect(tank.setHealingModel).toHaveBeenCalledWith(healingModel);
		expect(dps.setHealingModel).not.toHaveBeenCalled();
	});
});
