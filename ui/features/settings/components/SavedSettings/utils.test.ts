import { FlaskOfNaturalAggression, SmokedDesertDumplings } from '@features/settings/model/consumables_auto_gen';
import { readSavedSettings } from '@features/settings/model/saved_settings';
import { groupOf } from '@features/settings/model/settings_groups';
import { Debuffs, RaidBuffs } from '@generated/proto/buffs';
import { ConsumesSpec, HealingModel, ItemSwap, Race } from '@generated/proto/common';
import { SavedSettings } from '@generated/proto/ui';
import { DpsWarrior_Options } from '@generated/proto/warrior';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { groupPresets, loadGroup, presetStatesGroup } from './utils';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(() => serveDatabase());

const rage = (startingRage: number) => DpsWarrior_Options.create({ classOptions: { startingRage } });

describe('presetStatesGroup', () => {
	const states = (preset: Parameters<typeof presetStatesGroup>[0]) => ({
		character: presetStatesGroup(preset, 'character'),
		consumables: presetStatesGroup(preset, 'consumables'),
		buffs: presetStatesGroup(preset, 'buffs'),
	});

	it('places a preset in each group whose inputs it states', () => {
		expect(states({ name: 'Race', race: Race.RaceOrc })).toEqual({ character: true, consumables: false, buffs: false });
		expect(states({ name: 'Spec', specOptions: rage(50) })).toEqual({ character: true, consumables: false, buffs: false });
		expect(states({ name: 'Player', playerOptions: { distanceFromTarget: 5 } })).toEqual({ character: true, consumables: false, buffs: false });
		expect(states({ name: 'Food', consumables: ConsumesSpec.create({ foodId: 1 }) })).toEqual({ character: false, consumables: true, buffs: false });
		for (const buffs of [{ raidBuffs: RaidBuffs.create() }, { partyBuffs: {} }, { buffs: {} }, { debuffs: Debuffs.create() }]) {
			expect(states({ name: 'Buffs', ...buffs } as Parameters<typeof presetStatesGroup>[0])).toEqual({
				character: false,
				consumables: false,
				buffs: true,
			});
		}
		expect(states({ name: 'Swap oil', consumables: ConsumesSpec.create({ swapOhWeaponImbueId: 1 }) })).toEqual({
			character: true,
			consumables: true,
			buffs: false,
		});
		expect(states({ name: 'Empty' })).toEqual({ character: false, consumables: false, buffs: false });
	});
});

describe('groupPresets', () => {
	it('keeps the spec options toggled after the item swap presets are built when one of them loads', async () => {
		const { player, host } = await makeIndividualSim();
		player.setSpecOptions(rage(0));
		const [swapPreset] = groupPresets('character')(
			{ ...host.individualConfig.presets, settings: [], itemSwaps: [{ name: 'Swap', itemSwap: ItemSwap.create() }] },
			host,
		);
		player.setSpecOptions(rage(50));

		loadGroup('character')(swapPreset!, host);

		expect(player.getSpecOptions()).toEqual(rage(50));
	});
});

describe('loadGroup', () => {
	const OTHER = SavedSettings.create({
		race: Race.RaceOrc,
		reactionTimeMs: 400,
		consumables: ConsumesSpec.create({ foodId: SmokedDesertDumplings.id }),
		raidBuffs: RaidBuffs.create({ markOfTheWild: true }),
		debuffs: Debuffs.create({ huntersMark: true }),
	});
	const entry = (data: SavedSettings) => ({ name: 'Other', data, json: JSON.stringify(SavedSettings.toJson(data)) });
	const partsJson = (settings: SavedSettings) => ({
		character: SavedSettings.toJson(groupOf(settings, 'character')),
		consumables: SavedSettings.toJson(groupOf(settings, 'consumables')),
		buffs: SavedSettings.toJson(groupOf(settings, 'buffs')),
		healingModel: HealingModel.toJson(settings.healingModel!),
	});
	// A value in every group, so a group that a load overwrites shows as changed.
	const liveSim = async () => {
		const sim = await makeIndividualSim();
		sim.player.setRace(Race.RaceTroll);
		sim.player.setSpecOptions(rage(50));
		sim.player.setReactionTime(250);
		sim.player.setDistanceFromTarget(12);
		sim.player.setConsumes(ConsumesSpec.create({ flaskId: FlaskOfNaturalAggression.id }));
		sim.player.setHealingModel(HealingModel.create({ hps: 100 }));
		sim.sim.raid.setBuffs(RaidBuffs.create({ arcaneIntellect: true }));
		return sim;
	};

	it('loads its group and leaves the other groups as they are', async () => {
		const { player, host } = await liveSim();
		const before = partsJson(readSavedSettings(host));

		loadGroup('buffs')(entry(groupOf(OTHER, 'buffs')), host);

		const after = partsJson(readSavedSettings(host));
		expect(player.getRace()).toBe(Race.RaceTroll);
		expect(RaidBuffs.equals(host.sim.raid.getBuffs(), OTHER.raidBuffs!)).toBe(true);
		expect(Debuffs.equals(host.sim.raid.getDebuffs(), OTHER.debuffs!)).toBe(true);
		expect({ ...after, buffs: undefined }).toEqual({ ...before, buffs: undefined });
	});

	it('loads Consumables and leaves Character and Buffs as they are', async () => {
		const { player, host } = await liveSim();
		const before = partsJson(readSavedSettings(host));

		loadGroup('consumables')(entry(groupOf(OTHER, 'consumables')), host);

		const after = partsJson(readSavedSettings(host));
		expect(player.getConsumes().foodId).toBe(SmokedDesertDumplings.id);
		expect(after.consumables).not.toEqual(before.consumables);
		expect({ ...after, consumables: undefined }).toEqual({ ...before, consumables: undefined });
	});

	it("loads a preset's swap imbue with Character and the rest of its consumables with Consumables", async () => {
		const { player, host } = await liveSim();
		const preset = { name: 'Oils', race: Race.RaceOrc, consumables: ConsumesSpec.create({ foodId: SmokedDesertDumplings.id, swapMhWeaponImbueId: 5 }) };
		const presets = { ...host.individualConfig.presets, settings: [preset] };

		loadGroup('character')(groupPresets('character')(presets, host)[0], host);
		expect(player.getConsumes()).toMatchObject({ flaskId: FlaskOfNaturalAggression.id, foodId: 0, swapMhWeaponImbueId: 5 });

		player.setConsumes({ ...player.getConsumes(), swapMhWeaponImbueId: 6 });
		loadGroup('consumables')(groupPresets('consumables')(presets, host)[0], host);
		expect(player.getConsumes()).toMatchObject({ flaskId: 0, foodId: SmokedDesertDumplings.id, swapMhWeaponImbueId: 6 });
	});
});
