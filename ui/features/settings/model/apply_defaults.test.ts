// How many target dummies a page starts with: what its defaults.siml says, or the count of a spec that keeps its
// defaults in TypeScript, and that the defaults clear the EP reference picks.
import { APLRotation } from '@generated/proto/apl';
import { Debuffs, IndividualBuffs, PartyBuffs, RaidBuffs } from '@generated/proto/buffs';
import { ConsumesSpec, EquipmentSpec, Spec, Stat } from '@generated/proto/common';
import { HealingSimSettings, HealingSimSettings_Assignment as HealingAssignment, IndividualSimSettings, SavedTalents } from '@generated/proto/ui';
import { Stats } from '@sim/proto/stats';
import { epReferencePicks } from '@sim/settings/stat_weight_settings';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { applyIndividualDefaults, type DefaultsHost } from './apply_defaults';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

// The page of `spec` before its defaults: `settings` stands for a defaults.siml, and none for TS defaults.
const pageOf = async (spec: Spec, settings?: IndividualSimSettings) => {
	const defaults = {
		gear: EquipmentSpec.create(),
		consumables: ConsumesSpec.create(),
		talents: SavedTalents.create(),
		specOptions: {},
		individualBuffs: IndividualBuffs.create(),
		partyBuffs: PartyBuffs.create(),
		raidBuffs: RaidBuffs.create(),
		debuffs: Debuffs.create(),
		epWeights: new Stats(),
		settings,
	};
	const config = { autoRotation: () => APLRotation.create(), epStats: [], presets: { epWeights: [] }, tankRefStat: Stat.StatStamina, defaults };
	const { sim, player, host } = await makeIndividualSim({ spec, config });
	const stub = { applyDefaults: () => {} };
	const applyDefaults = () =>
		applyIndividualDefaults(Object.assign(host, { statWeightActionSettings: stub, statSweepSettings: stub }) as unknown as DefaultsHost<any>);
	return { sim, player, applyDefaults };
};

const dummiesAfterDefaults = async (spec: Spec, settings?: IndividualSimSettings, healingSettings?: HealingSimSettings) => {
	const { sim, applyDefaults } = await pageOf(spec, settings);
	if (healingSettings) sim.raid.setHealingSettings(healingSettings);
	applyDefaults();
	return sim.raid.getTargetDummies();
};

beforeAll(() => serveDatabase());

describe('defaults from a defaults.siml', () => {
	it('bring the dummies its raid_buffs: section writes, with no encounter: section', async () => {
		expect(await dummiesAfterDefaults(Spec.SpecHunter, IndividualSimSettings.create({ targetDummies: 3 }))).toBe(3);
	});

	it('use the raid healing assignment count instead of the file dummy count', async () => {
		const healingSettings = HealingSimSettings.create({ assignment: HealingAssignment.RaidHealing, groupSize: 10 });
		expect(await dummiesAfterDefaults(Spec.SpecHolyPaladin, IndividualSimSettings.create({ targetDummies: 3 }), healingSettings)).toBe(9);
	});
});

describe('defaults in TypeScript', () => {
	it('bring none to a spec that does damage', async () => {
		expect(await dummiesAfterDefaults(Spec.SpecDpsWarrior)).toBe(0);
	});

	it('bring one tank heal target to a healing spec', async () => {
		expect(await dummiesAfterDefaults(Spec.SpecHolyPaladin)).toBe(1);
	});
});

describe('the EP reference picks', () => {
	it('are cleared by the defaults, the mitigation one of a spec with its own reference included', async () => {
		const { player, applyDefaults } = await pageOf(Spec.SpecProtectionWarrior);
		player.setRefStat('dpsRefStat', Stat.StatStrength);
		player.setRefStat('healRefStat', Stat.StatIntellect);
		player.setRefStat('tankRefStat', Stat.StatArmor);

		applyDefaults();

		expect(epReferencePicks(player)).toEqual({ damage: undefined, healing: undefined, mitigation: undefined });
	});
});
