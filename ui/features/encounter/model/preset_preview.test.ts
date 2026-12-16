import { AreaType, Encounter as EncounterProto, EncounterPlan, PlanMove, PresetEncounter, PresetTarget, Target as TargetProto } from '@generated/proto/common';
import type { Database } from '@sim/proto/database';
import { describe, expect, it } from 'vitest';

import { presetPreview } from './preset_preview';

const ZONES: Record<number, { id: number; name: string; areaTypes: Array<AreaType> }> = {
	2677: { id: 2677, name: 'Blackwing Lair', areaTypes: [AreaType.AreaTypeVolcanic, AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic] },
	1: { id: 1, name: 'Nowhere', areaTypes: [] },
};
const NPC_ZONES: Record<number, number> = { 11583: 2677, 71543: 1 };
const db = {
	getZone: (id: number) => ZONES[id] ?? null,
	getNpc: (id: number) => (NPC_ZONES[id] ? { id, name: '', zoneId: NPC_ZONES[id] } : null),
} as unknown as Database;

const current = () =>
	EncounterProto.create({
		duration: 240,
		durationVariation: 10,
		executeProportion20: 0.25,
		executeProportion35: 0.4,
		zoneId: 44,
		areaTypes: [AreaType.AreaTypeForestGrassland, AreaType.AreaTypeMountainous],
		targets: [TargetProto.create({ id: 1, name: 'Current Target' })],
	});

const preset = (npcId: number) =>
	PresetEncounter.create({
		path: 'raid/preset',
		targets: [
			PresetTarget.create({ path: 'boss', target: TargetProto.create({ id: npcId, name: 'Boss', level: 63 }) }),
			PresetTarget.create({ path: 'add', target: TargetProto.create({ id: 99998, name: 'Add', level: 62 }) }),
		],
	});

describe('presetPreview', () => {
	it('keeps the current duration, variation and execute proportions', () => {
		const preview = presetPreview(current(), preset(71543), db);

		expect(preview.duration).toBe(240);
		expect(preview.durationVariation).toBe(10);
		expect(preview.executeProportion20).toBe(0.25);
		expect(preview.executeProportion35).toBe(0.4);
	});

	it("takes the preset's duration and variation when it sets them, and its plan, or none from a preset without one", () => {
		const withPlan = EncounterProto.create({ ...current(), plan: EncounterPlan.create({ moves: [PlanMove.create({ name: 'Current move' })] }) });
		const timed = PresetEncounter.create({
			...preset(71543),
			duration: 600,
			durationVariation: 60,
			plan: EncounterPlan.create({ moves: [PlanMove.create({ name: 'Preset move' })] }),
		});

		const preview = presetPreview(withPlan, timed, db);
		expect([preview.duration, preview.durationVariation]).toEqual([600, 60]);
		expect(preview.plan?.moves.map(move => move.name)).toEqual(['Preset move']);
		expect(presetPreview(withPlan, preset(71543), db).plan).toEqual(EncounterPlan.create());
	});

	it("takes the preset's targets and leaves the preset and the current encounter as they were", () => {
		const encounter = current();
		const source = preset(71543);
		const preview = presetPreview(encounter, source, db);

		expect(preview.targets.map(target => target.name)).toEqual(['Boss', 'Add']);
		expect(PresetEncounter.equals(source, preset(71543))).toBe(true);
		expect(EncounterProto.equals(encounter, current())).toBe(true);
	});

	it("takes the zone from the first target's NPC when the zone has area types", () => {
		const preview = presetPreview(current(), preset(11583), db);

		expect(preview.zoneId).toBe(2677);
		expect(preview.areaTypes).toEqual([AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic]);
	});

	it("keeps the current zone when the NPC's zone has none", () => {
		const preview = presetPreview(current(), preset(71543), db);

		expect(preview.zoneId).toBe(44);
		expect(preview.areaTypes).toEqual([AreaType.AreaTypeForestGrassland, AreaType.AreaTypeMountainous]);
	});
});
