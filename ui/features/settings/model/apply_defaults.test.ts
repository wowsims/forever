// How many target dummies a page starts with: what its defaults.siml says, or the count of a spec that keeps its
// defaults in TypeScript. And the EP reference stats it starts with.
import { APLRotation } from '@generated/proto/apl';
import { Debuffs, IndividualBuffs, PartyBuffs, RaidBuffs } from '@generated/proto/buffs';
import { ConsumesSpec, EquipmentSpec, Spec, Stat } from '@generated/proto/common';
import { HealingSimSettings, HealingSimSettings_Assignment as HealingAssignment, IndividualSimSettings, SavedTalents } from '@generated/proto/ui';
import type { Player } from '@sim/player/player';
import { Stats } from '@sim/proto/stats';
import type { IndividualSimUIConfig } from '@sim/spec_config';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { applyIndividualDefaults, defaultRefStats, type DefaultsHost } from './apply_defaults';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

// The page of `spec` once its defaults are applied: `settings` stands for a defaults.siml, and none for TS defaults.
// `before` runs on the page before them.
const pageAfterDefaults = async (
	spec: Spec,
	settings?: IndividualSimSettings,
	healingSettings?: HealingSimSettings,
	before?: (player: Player<any>) => void,
) => {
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
	const config = { autoRotation: () => APLRotation.create(), epStats: [], presets: { epWeights: [] }, defaults };
	const { sim, host, player } = await makeIndividualSim({ spec, config });
	if (healingSettings) sim.raid.setHealingSettings(healingSettings);
	before?.(player);
	const stub = { applyDefaults: () => {} };
	applyIndividualDefaults(Object.assign(host, { statWeightActionSettings: stub, statSweepSettings: stub }) as unknown as DefaultsHost<any>);
	return { sim, player };
};
const dummiesAfterDefaults = async (spec: Spec, settings?: IndividualSimSettings, healingSettings?: HealingSimSettings) =>
	(await pageAfterDefaults(spec, settings, healingSettings)).sim.raid.getTargetDummies();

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

describe('the EP reference stats', () => {
	it('clear the ones the page held where the spec names none', async () => {
		const { player } = await pageAfterDefaults(Spec.SpecDpsWarrior, undefined, undefined, page => {
			page.setRefStat('dpsRefStat', Stat.StatAgility);
			page.setRefStat('healRefStat', Stat.StatAgility);
		});

		expect(player.getRefStat('dpsRefStat')).toBeUndefined();
		expect(player.getRefStat('healRefStat')).toBeUndefined();
	});

	it('take the ones a defaults.siml names', async () => {
		const settings = IndividualSimSettings.create({ dpsRefStat: Stat.StatSpellDamage });
		const { player } = await pageAfterDefaults(Spec.SpecHolyPaladin, settings, undefined, page => page.setRefStat('dpsRefStat', Stat.StatAgility));

		expect(player.getRefStat('dpsRefStat')).toBe(Stat.StatSpellDamage);
	});

	it("take a healer spec's own DPS one where its defaults.siml names none, and the file's over it", () => {
		// As Holy paladin and Restoration druid and shaman set it.
		const healer = { dpsRefStat: Stat.StatSpellDamage, defaults: {} } as unknown as IndividualSimUIConfig<any>;
		const withFile = { ...healer, defaults: { settings: IndividualSimSettings.create({ dpsRefStat: Stat.StatAgility }) } } as IndividualSimUIConfig<any>;

		expect(defaultRefStats(healer).dpsRefStat).toBe(Stat.StatSpellDamage);
		expect(defaultRefStats(withFile).dpsRefStat).toBe(Stat.StatAgility);
	});

	it("take Strength from a defaults envelope that flags it, over the spec's own", () => {
		const settings = IndividualSimSettings.create({ dpsRefStat: Stat.StatStrength, hasDpsRefStat: true });
		const config = { dpsRefStat: Stat.StatSpellDamage, defaults: { settings } } as unknown as IndividualSimUIConfig<any>;

		expect(defaultRefStats(config).dpsRefStat).toBe(Stat.StatStrength);
	});
});
