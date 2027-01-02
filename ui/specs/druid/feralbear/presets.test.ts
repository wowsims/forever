import { isBuildActive } from '@app/preset_build_state';
import { isLoadedEncounter, pickableEncounters } from '@features/encounter/model/encounter_list';
import { applyIndividualDefaults } from '@features/settings/model/apply_defaults';
import { ItemSlot, Spec, Stat } from '@generated/proto/common';
import { UnitStat } from '@sim/proto/stats';
import { StatSweepSettings } from '@sim/settings/stat_sweep_settings';
import { StatWeightActionSettings } from '@sim/settings/stat_weight_settings';
import { makeIndividualSim, serveRealDatabase } from '@testing/sim/individual_sim';
import { loadSettings } from '@testing/sim/stat_filters';
import { beforeAll, expect, it, vi } from 'vitest';

import { DefaultBuild, DefensiveEpWeights, DefensiveTalents, OffensiveEpWeights, OffensiveTalents, Phase1Gear, PreRaidGear } from './presets';
import config from './spec';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(serveRealDatabase);

it('loads the Umbrinoth build on a fresh session and restores it after edits', async () => {
	const { sim, player, host } = await makeIndividualSim({ spec: Spec.SpecFeralBearDruid, config });
	const defaultsHost = Object.assign(host, {
		statWeightActionSettings: new StatWeightActionSettings(player, 'weights', config.epStats),
		statSweepSettings: new StatSweepSettings(player, 'sweep'),
	});
	host.applyDefaults = () => applyIndividualDefaults(defaultsHost);

	loadSettings({ host, player });

	const preset = sim.db.getPresetEncounter('Barrow Deeps/Umbrinoth')!;
	const slashSoakers = () => sim.encounter.primaryTarget.targetInputs.find(input => input.label === 'Infernal Slash soakers')?.numberValue;
	const expectDefensiveDefaults = () => {
		expect(player.getGear().asSpec()).toEqual(PreRaidGear.gear);
		expect(player.getTalentsString()).toBe(DefensiveTalents.data.talentsString);
		expect(player.getTalentTreePoints()).toEqual([0, 41, 10]);
		expect(player.getBrokenTalentNames()).toEqual([]);
		expect(player.getEpWeights().equals(DefensiveEpWeights.epWeights)).toBe(true);
	};
	expect(config.presets.builds).toContain(DefaultBuild);
	expect(config.presets.gear.map(preset => preset.name)).toEqual(['Pre-Raid', 'Phase 1']);
	expect(config.presets.talents.map(preset => preset.name)).toEqual(['Defensive', 'Offensive']);
	expect(config.presets.epWeights.map(preset => preset.name)).toEqual(['Defensive', 'Offensive']);
	expectDefensiveDefaults();
	expect(sim.encounter.primaryTarget.name).toBe('Umbrinoth');
	expect(sim.encounter.toProto().targets).toEqual(preset.targets.map(({ target }) => target));
	expect(slashSoakers()).toBe(6);
	expect(sim.encounter.getDuration()).toBe(493);
	expect(sim.encounter.getDurationVariation()).toBe(22);
	expect(player.getHealingModel()).toEqual(preset.healingModel);
	expect(sim.raid.getBuffs().fireResistanceAura).toBe(true);
	expect(isBuildActive(DefaultBuild, host)).toBe(true);

	const loaded = pickableEncounters(config.presets.encounters, [], [], sim).filter(({ encounter }) => isLoadedEncounter(encounter, sim.encounter.toProto()));
	expect(loaded).toMatchObject([{ name: 'Umbrinoth', healingModel: preset.healingModel }]);

	sim.encounter.applyDefaults();
	player.setGear(sim.db.lookupEquipmentSpec(Phase1Gear.gear));
	expect(player.getGear().asSpec()).toEqual(Phase1Gear.gear);
	player.setTalentsString(OffensiveTalents.data.talentsString);
	expect(player.getTalentTreePoints()).toEqual([9, 32, 10]);
	expect(player.getBrokenTalentNames()).toEqual([]);
	player.setEpWeights(OffensiveEpWeights.epWeights);
	player.setHealingModel({ ...player.getHealingModel()!, hps: 42 });
	sim.raid.setBuffs({ ...sim.raid.getBuffs(), fireResistanceAura: false });
	expect(isBuildActive(DefaultBuild, host)).toBe(false);

	host.applyDefaults();
	expectDefensiveDefaults();
	expect(sim.encounter.getDuration()).toBe(493);
	expect(sim.encounter.getDurationVariation()).toBe(22);
	expect(slashSoakers()).toBe(6);
	expect(isBuildActive(DefaultBuild, host)).toBe(true);
});

it('uses the sheet weights for expertise and bonus weapon damage in each EP preset', async () => {
	const { player } = await makeIndividualSim({ spec: Spec.SpecFeralBearDruid, config });
	const expertise = UnitStat.fromStat(Stat.StatExpertiseRating);
	for (const { preset, expertiseWeight, weaponDamageWeight } of [
		{ preset: DefensiveEpWeights, expertiseWeight: 17.69807416, weaponDamageWeight: 1.4848945 },
		{ preset: OffensiveEpWeights, expertiseWeight: 34.59371228, weaponDamageWeight: 2.96978901 },
	]) {
		player.setEpWeights(preset.epWeights);
		const storedExpertise = player.getEpWeights().getStat(Stat.StatExpertiseRating);
		expect(expertise.storedEpToShown(storedExpertise)).toBeCloseTo(expertiseWeight, 7);
		expect(player.computeWeaponDamageEP(ItemSlot.ItemSlotMainHand, 2.4)).toBeCloseTo(weaponDamageWeight, 7);
	}
});
