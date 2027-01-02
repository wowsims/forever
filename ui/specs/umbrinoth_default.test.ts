import { isBuildActive } from '@app/preset_build_state';
import { isLoadedEncounter, pickableEncounters } from '@features/encounter/model/encounter_list';
import { applyIndividualDefaults } from '@features/settings/model/apply_defaults';
import { Spec } from '@generated/proto/common';
import { StatSweepSettings } from '@sim/settings/stat_sweep_settings';
import { StatWeightActionSettings } from '@sim/settings/stat_weight_settings';
import { makeIndividualSim, serveRealDatabase } from '@testing/sim/individual_sim';
import { loadSettings } from '@testing/sim/stat_filters';
import { beforeAll, expect, it, vi } from 'vitest';

import * as PaladinPresets from './paladin/protection/presets';
import paladinConfig from './paladin/protection/spec';
import * as WarriorPresets from './warrior/protection/presets';
import warriorConfig from './warrior/protection/spec';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(serveRealDatabase);

it.each([
	['Protection paladin', Spec.SpecProtectionPaladin, paladinConfig, PaladinPresets.UmbrinothDefaultBuild],
	['Protection warrior', Spec.SpecProtectionWarrior, warriorConfig, WarriorPresets.UmbrinothDefaultBuild],
])('%s loads Umbrinoth and its healing model on a fresh session and on Restore Defaults', async (_, spec, config, UmbrinothDefaultBuild) => {
	const { sim, player, host } = await makeIndividualSim({ spec, config });
	const defaultsHost = Object.assign(host, {
		statWeightActionSettings: new StatWeightActionSettings(player, 'weights', config.epStats),
		statSweepSettings: new StatSweepSettings(player, 'sweep'),
	});
	host.applyDefaults = () => applyIndividualDefaults(defaultsHost);

	loadSettings({ host, player });

	const preset = sim.db.getPresetEncounter('Barrow Deeps/Umbrinoth')!;
	expect(sim.encounter.primaryTarget.name).toBe('Umbrinoth');
	expect(sim.encounter.toProto().targets).toEqual(preset.targets.map(({ target }) => target));
	expect(sim.encounter.getDuration()).toBe(493);
	expect(player.getHealingModel()).toEqual(preset.healingModel);
	expect(isBuildActive(UmbrinothDefaultBuild, host)).toBe(true);

	const loaded = pickableEncounters(config.presets.encounters, [], [], sim).filter(({ encounter }) => isLoadedEncounter(encounter, sim.encounter.toProto()));
	expect(loaded).toMatchObject([{ name: 'Umbrinoth', healingModel: preset.healingModel }]);

	sim.encounter.applyDefaults();
	player.setHealingModel({ ...player.getHealingModel()!, hps: 42 });
	expect(isBuildActive(UmbrinothDefaultBuild, host)).toBe(false);

	host.applyDefaults();
	expect(sim.encounter.primaryTarget.name).toBe('Umbrinoth');
	expect(player.getHealingModel()).toEqual(preset.healingModel);
	expect(isBuildActive(UmbrinothDefaultBuild, host)).toBe(true);
});
