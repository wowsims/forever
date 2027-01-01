import { HealingModel, Spec, Target } from '@generated/proto/common';
import { TANK_BURST_WINDOW } from '@sim/player/player';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { TankAssignment } from './other_inputs';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

// A boss whose swings fill a healing model with 0.25 × 4000 / 2 = 500 HPS at a 0.4 s cadence.
const BOSS = Target.create({ swingSpeed: 2, minBaseDamage: 4000 });

const playerOf = async (spec = Spec.SpecDpsWarrior) => {
	const { sim, player } = await makeIndividualSim({ spec });
	sim.encounter.setTargets([BOSS]);
	return player;
};

beforeAll(() => serveDatabase());

// The healing model of a spec that is no tank spec heals only while the player tanks.
describe('TankAssignment', () => {
	it('fills the healing model from the boss, with a tank burst window, when the player is assigned', async () => {
		const player = await playerOf();
		TankAssignment.setValue(player, 0);

		expect(player.isTank()).toBe(true);
		expect(player.getHealingModel()).toMatchObject({
			hps: 500,
			cadenceSeconds: 0.4,
			burstWindow: TANK_BURST_WINDOW,
		});
	});

	it('fills an emptied healing model again while the player tanks', async () => {
		const player = await playerOf();
		TankAssignment.setValue(player, 0);
		player.setHealingModel(HealingModel.create());

		expect(player.getHealingModel()).toMatchObject({
			hps: 500,
			cadenceSeconds: 0.4,
		});
	});

	it('empties the healing model when the player stops tanking', async () => {
		const player = await playerOf();
		TankAssignment.setValue(player, 0);
		TankAssignment.setValue(player, -1);

		expect(player.isTank()).toBe(false);
		expect(player.getHealingModel()).toEqual(HealingModel.create());
	});

	it("keeps a tank spec's healing model when the player stops tanking", async () => {
		const player = await playerOf(Spec.SpecProtectionWarrior);
		player.enableHealing();
		const filled = player.getHealingModel();
		TankAssignment.setValue(player, 0);
		TankAssignment.setValue(player, -1);

		expect(filled.hps).toBe(500);
		expect(player.getHealingModel()).toEqual(filled);
	});
});
