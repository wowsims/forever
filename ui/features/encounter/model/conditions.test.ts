import { AreaType, CreatureFamily, MobType, Target } from '@generated/proto/common';
import { UIDatabase } from '@generated/proto/ui';
import { encounterAreaTypes } from '@sim/raid/encounter';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { setCondition } from './conditions';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const ZONE = { id: 101, name: 'Zone', areaTypes: [AreaType.AreaTypeSnowy] };

beforeAll(() => serveDatabase(UIDatabase.create({ zones: [ZONE] })));

const { MobTypeUnknown, MobTypeHumanoid, MobTypeUndead, MobTypeBeast } = MobType;
const { CreatureFamilyUnknown, CreatureFamilyTroll, CreatureFamilyWolf, CreatureFamilySwine } = CreatureFamily;

const withTargets = async (...targets: Array<[MobType, CreatureFamily]>) => {
	const { sim } = await makeIndividualSim();
	const { encounter } = sim;
	encounter.setTargets(targets.map(([mobType, creatureFamily]) => Target.create({ mobType, creatureFamily })));
	return { sim, encounter, targets: () => encounter.getTargets().map(target => [target.mobType, target.creatureFamily]) };
};

describe('setCondition', () => {
	it('sets and clears a mob type on every target, with the families it does not hold', async () => {
		const { encounter, targets } = await withTargets([MobTypeHumanoid, CreatureFamilyTroll], [MobTypeBeast, CreatureFamilyWolf]);
		setCondition(encounter, { kind: 'mobType', value: MobTypeUndead }, true);
		expect(targets()).toEqual([
			[MobTypeUndead, CreatureFamilyTroll],
			[MobTypeUndead, CreatureFamilyUnknown],
		]);

		setCondition(encounter, { kind: 'mobType', value: MobTypeUndead }, false);
		expect(targets()).toEqual([
			[MobTypeUnknown, CreatureFamilyUnknown],
			[MobTypeUnknown, CreatureFamilyUnknown],
		]);
	});

	it('keeps a mob type that holds the family and clears one that does not, so clearing the family leaves no mob type behind', async () => {
		const { encounter, targets } = await withTargets([MobTypeUndead, CreatureFamilyUnknown], [MobTypeBeast, CreatureFamilyWolf]);
		setCondition(encounter, { kind: 'family', value: CreatureFamilyTroll }, true);
		expect(targets()).toEqual([
			[MobTypeUndead, CreatureFamilyTroll],
			[MobTypeUnknown, CreatureFamilyTroll],
		]);

		setCondition(encounter, { kind: 'family', value: CreatureFamilyTroll }, false);
		expect(targets()).toEqual([
			[MobTypeUndead, CreatureFamilyUnknown],
			[MobTypeUnknown, CreatureFamilyUnknown],
		]);
	});

	it('keeps Humanoid on a quilboar and Beast on a boar when the Swine chip is set', async () => {
		const { encounter, targets } = await withTargets([MobTypeHumanoid, CreatureFamilyUnknown], [MobTypeBeast, CreatureFamilyUnknown]);
		setCondition(encounter, { kind: 'family', value: CreatureFamilySwine }, true);
		expect(targets()).toEqual([
			[MobTypeHumanoid, CreatureFamilySwine],
			[MobTypeBeast, CreatureFamilySwine],
		]);
	});

	it('adds terrain, water, a time of day and a season side by side, and clears each alone', async () => {
		const { sim, encounter } = await withTargets();
		const areas = () => encounterAreaTypes(sim.store.getState().encounter);
		const set = (value: AreaType, active: boolean) => setCondition(encounter, { kind: 'area', value }, active);
		const { AreaTypeSnowy, AreaTypeSwamp, AreaTypeDay, AreaTypeNight, AreaTypeWater, AreaTypeAutumn } = AreaType;
		const sorted = (...areaTypes: Array<AreaType>) => areaTypes.sort((a, b) => a - b);
		encounter.setAreaTypes([]);

		[AreaTypeSnowy, AreaTypeSwamp, AreaTypeDay, AreaTypeNight, AreaTypeWater, AreaTypeAutumn].forEach(areaType => set(areaType, true));
		expect(areas()).toEqual(sorted(AreaTypeSnowy, AreaTypeSwamp, AreaTypeNight, AreaTypeWater, AreaTypeAutumn));

		[AreaTypeSnowy, AreaTypeNight, AreaTypeWater].forEach(areaType => set(areaType, false));
		expect(areas()).toEqual(sorted(AreaTypeSwamp, AreaTypeAutumn));
		set(AreaTypeAutumn, false);
		expect(areas()).toEqual([AreaTypeSwamp]);
	});

	it('sets a zone with its areas, and clearing it leaves Custom with the areas the zone gave', async () => {
		const { sim, encounter } = await withTargets();
		encounter.setAreaTypes([]);

		setCondition(encounter, { kind: 'zone', value: ZONE.id }, true);
		expect([encounter.getZoneId(), encounterAreaTypes(sim.store.getState().encounter)]).toEqual([ZONE.id, ZONE.areaTypes]);

		setCondition(encounter, { kind: 'zone', value: ZONE.id }, false);
		expect([encounter.getZoneId(), encounterAreaTypes(sim.store.getState().encounter)]).toEqual([0, ZONE.areaTypes]);
	});
});
