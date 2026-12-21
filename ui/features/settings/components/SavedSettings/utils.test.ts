import { FlaskOfNaturalAggression, SmokedDesertDumplings } from '@features/settings/model/consumables_auto_gen';
import { applySavedSettings, readSavedSettings } from '@features/settings/model/saved_settings';
import { splitSettings } from '@features/settings/model/settings_groups';
import { Debuffs, RaidBuffs } from '@generated/proto/buffs';
import { ConsumesSpec, HealingModel, ItemSwap, Race } from '@generated/proto/common';
import { SavedSettings } from '@generated/proto/ui';
import { DpsWarrior_Options } from '@generated/proto/warrior';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { groupPresets, loadGroup, presetStatesGroup, settingsPresets } from './utils';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(() => serveDatabase());

const rage = (startingRage: number) => DpsWarrior_Options.create({ classOptions: { startingRage } });

describe('settingsPresets', () => {
	it('keeps the spec options toggled after the item swap presets are built when one of them loads', async () => {
		const { player, host } = await makeIndividualSim();
		player.setSpecOptions(rage(0));
		const [swapPreset] = settingsPresets({ ...host.individualConfig.presets, itemSwaps: [{ name: 'Swap', itemSwap: ItemSwap.create() }] }, host);
		player.setSpecOptions(rage(50));

		applySavedSettings(host, swapPreset!.data);

		expect(player.getSpecOptions()).toEqual(rage(50));
	});
});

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
	const partsJson = (settings: SavedSettings) => {
		const parts = splitSettings(settings);
		return {
			character: SavedSettings.toJson(parts.character),
			consumables: SavedSettings.toJson(parts.consumables),
			buffs: SavedSettings.toJson(parts.buffs),
			healingModel: HealingModel.toJson(settings.healingModel!),
		};
	};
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

		loadGroup('buffs')(entry(splitSettings(OTHER).buffs), host);

		const after = partsJson(readSavedSettings(host));
		expect(player.getRace()).toBe(Race.RaceTroll);
		expect(RaidBuffs.equals(host.sim.raid.getBuffs(), OTHER.raidBuffs!)).toBe(true);
		expect(Debuffs.equals(host.sim.raid.getDebuffs(), OTHER.debuffs!)).toBe(true);
		expect({ ...after, buffs: undefined }).toEqual({ ...before, buffs: undefined });
	});

	it('loads Consumables and leaves Character and Buffs as they are', async () => {
		const { player, host } = await liveSim();
		const before = partsJson(readSavedSettings(host));

		loadGroup('consumables')(entry(splitSettings(OTHER).consumables), host);

		const after = partsJson(readSavedSettings(host));
		expect(player.getConsumes().foodId).toBe(SmokedDesertDumplings.id);
		expect(after.consumables).not.toEqual(before.consumables);
		expect({ ...after, consumables: undefined }).toEqual({ ...before, consumables: undefined });
	});
});
