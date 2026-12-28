import { PlayerStats } from '@generated/proto/api';
import { ActionID, AreaType, ConsumesSpec, CreatureFamily, ItemSlot, MobType, Target } from '@generated/proto/common';
import { Consumable } from '@generated/proto/db';
import { UIDatabase, UIItem } from '@generated/proto/ui';
import { translateAreaType, translateCreatureFamily, translateMobType } from '@i18n/localization';
import { SimHostProvider } from '@sim/context/SimHostContext';
import { EquippedItem } from '@sim/proto/equipped_item';
import { Gear } from '@sim/proto/gear';
import { Stats } from '@sim/proto/stats';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { EncounterConditions } from './EncounterConditions';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

// A flask whose bonus names two zones, which the database holds.
const ZONE_FLASK = Consumable.create({ id: 9, name: 'Zone Flask', zoneStats: [{ zoneIds: [101, 102], unitStats: Stats.fromMap({ 0: 5 }).toProto() }] });

beforeAll(() =>
	serveDatabase(
		UIDatabase.create({
			consumables: [ZONE_FLASK],
			zones: [
				...[101, 102].map(id => ({ id, name: `Zone ${id}`, areaTypes: [AreaType.AreaTypeForestGrassland] })),
				{ id: 103, name: 'Area in 102', parentZoneId: 102, areaTypes: [AreaType.AreaTypeSwamp] },
			],
		}),
	),
);

const mount = async () => {
	const { sim, player, host } = await makeIndividualSim();
	render(
		<SimHostProvider host={host}>
			<EncounterConditions />
		</SimHostProvider>,
	);
	return { sim, player };
};

const field = (id: string) => document.getElementById(id)!;
// The field and its count share one wrapper.
const countOf = (id: string) => {
	const pill = within(field(id).closest<HTMLElement>('[data-testid="encounter-condition"]')!).queryByTestId('condition-bonus-count');
	return pill && [pill.querySelector('[aria-hidden]')!.textContent, pill.dataset.tone];
};
const pick = async (id: string, option: string) => {
	await userEvent.click(field(id));
	await userEvent.click(screen.getByRole('option', { name: option }));
};

describe('EncounterConditions', () => {
	it('counts each source once on the field it depends on, and marks the count once one is active', async () => {
		const { player } = await mount();
		const source = (itemId: number) => ActionID.create({ rawId: { oneofKind: 'itemId', itemId } });
		const leggings = UIItem.create({
			id: 1,
			scalingOptions: { 0: { areaStats: [{ areaType: AreaType.AreaTypeNight, unitStats: Stats.fromMap({ 0: 7 }).toProto() }] } },
		});
		act(() => {
			player.setGear(new Gear({ [ItemSlot.ItemSlotLegs]: new EquippedItem({ item: leggings }) }));
			player.setCurrentStats(
				PlayerStats.create({
					versusEffects: [
						{ source: source(2), areaTypes: [AreaType.AreaTypeNight], multiplier: 2 },
						{ source: source(3), areaTypes: [AreaType.AreaTypeSpring] },
						{ source: source(3), areaTypes: [AreaType.AreaTypeWinter] },
					],
					mobTypeBonuses: [{ mobType: MobType.MobTypeUndead, sources: [{ actionId: source(4) }] }],
				}),
			);
		});

		expect(countOf('encounter-time-of-day')).toEqual(['2', 'warning']);
		expect(countOf('encounter-season')).toEqual(['1', 'warning']);
		expect(countOf('encounter-mob-type')).toEqual(['1', 'warning']);
		expect(countOf('encounter-in-water')).toBeNull();
		expect(countOf('encounter-area-types')).toBeNull();

		await pick('encounter-time-of-day', translateAreaType(AreaType.AreaTypeNight));
		await pick('encounter-mob-type', translateMobType(MobType.MobTypeUndead));
		expect(countOf('encounter-time-of-day')).toEqual(['2', 'positive']);
		expect(countOf('encounter-mob-type')).toEqual(['1', 'positive']);
		expect(countOf('encounter-season')).toEqual(['1', 'warning']);
	});

	it("counts a chosen flask's zone bonus once on Zone, however many zones it names, and marks it while the encounter is in one", async () => {
		const { sim, player } = await mount();
		act(() => {
			player.setConsumes(ConsumesSpec.create({ flaskId: ZONE_FLASK.id }));
			sim.encounter.setZone(0);
		});
		expect(countOf('encounter-zone')).toEqual(['1', 'warning']);

		act(() => sim.encounter.setZone(102));
		expect(countOf('encounter-zone')).toEqual(['1', 'positive']);
	});

	it('lists an area right under the zone it lies in, one step further in', async () => {
		await mount();
		await userEvent.click(within(field('encounter-zone').closest<HTMLElement>('[data-testid="encounter-zone"]')!).getByTestId('multi-combo-box-trigger'));
		expect(screen.getAllByRole('option').map(option => [option.textContent, option.hasAttribute('data-nested')])).toEqual([
			['common.custom', false],
			['Zone 101', false],
			['Zone 102', false],
			['Area in 102', true],
		]);
	});

	it('sets the mob type of every target, and drops a family the new type does not hold', async () => {
		const { sim } = await mount();
		act(() =>
			sim.encounter.setTargets([
				Target.create({ name: 'A', mobType: MobType.MobTypeHumanoid, creatureFamily: CreatureFamily.CreatureFamilyTroll }),
				Target.create({ name: 'B', mobType: MobType.MobTypeBeast, creatureFamily: CreatureFamily.CreatureFamilyWolf }),
			]),
		);
		expect(field('encounter-mob-type').textContent).toBe('settings_tab.encounter.mixed');

		await pick('encounter-mob-type', translateMobType(MobType.MobTypeUndead));
		expect(sim.encounter.getTargets().map(({ name, mobType, creatureFamily }) => [name, mobType, creatureFamily])).toEqual([
			['A', MobType.MobTypeUndead, CreatureFamily.CreatureFamilyTroll],
			['B', MobType.MobTypeUndead, CreatureFamily.CreatureFamilyUnknown],
		]);

		await pick('encounter-creature-family', translateCreatureFamily(CreatureFamily.CreatureFamilyTroll));
		expect(sim.encounter.getTargets().map(({ creatureFamily }) => creatureFamily)).toEqual([
			CreatureFamily.CreatureFamilyTroll,
			CreatureFamily.CreatureFamilyTroll,
		]);
	});

	it('keeps a family the new mob type holds when the mob type changes after the family list was open', async () => {
		const { sim } = await mount();
		act(() => sim.encounter.setTargets([Target.create({ mobType: MobType.MobTypeHumanoid, creatureFamily: CreatureFamily.CreatureFamilyTroll })]));
		await userEvent.click(field('encounter-creature-family'));
		await userEvent.keyboard('{Escape}');

		await pick('encounter-mob-type', translateMobType(MobType.MobTypeUndead));
		expect(sim.encounter.getTargets()[0].creatureFamily).toBe(CreatureFamily.CreatureFamilyTroll);
	});

	it('shows the family every target shares when their mob types differ', async () => {
		const { sim } = await mount();
		act(() =>
			sim.encounter.setTargets(
				[MobType.MobTypeHumanoid, MobType.MobTypeUndead].map(mobType => Target.create({ mobType, creatureFamily: CreatureFamily.CreatureFamilyTroll })),
			),
		);
		expect(field('encounter-mob-type').textContent).toBe('settings_tab.encounter.mixed');
		expect(field('encounter-creature-family').textContent).toBe(translateCreatureFamily(CreatureFamily.CreatureFamilyTroll));
	});

	it('keeps the mob type a family implies when the family is cleared', async () => {
		const { sim } = await mount();
		act(() => sim.encounter.setTargets([Target.create({ creatureFamily: CreatureFamily.CreatureFamilyTroll })]));
		await pick('encounter-creature-family', translateCreatureFamily(CreatureFamily.CreatureFamilyUnknown));
		expect(sim.encounter.getTargets()[0].mobType).toBe(MobType.MobTypeHumanoid);
	});
});
