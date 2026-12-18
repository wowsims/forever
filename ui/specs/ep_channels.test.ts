import { PseudoStat, Spec, Stat, UnitStats } from '@generated/proto/common';
import { UIEnchant as Enchant } from '@generated/proto/ui';
import * as Mechanics from '@sim/constants/mechanics';
import { Stats } from '@sim/proto/stats';
import type { SpecDefinition } from '@sim/spec_config';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import elemental from './shaman/elemental/spec';
import enhancement from './shaman/enhancement/spec';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(() => serveDatabase());

// 2543 Arcanum of Rapidity: 1% melee and 1% ranged haste, no cast speed.
const rapidity = Enchant.create({
	effectId: 2543,
	unitStats: UnitStats.create({
		pseudoStats: Stats.fromMap({}, { [PseudoStat.PseudoStatMeleeHastePercent]: 1, [PseudoStat.PseudoStatRangedHastePercent]: 1 }).toProto().pseudoStats,
	}),
});

const defaultEnchantEP = async (spec: Spec, def: SpecDefinition<any>, enchant: Enchant) => {
	const { player } = await makeIndividualSim({ spec, config: def });
	player.setEpWeights(def.defaults.epWeights);
	return player.computeEnchantEP(enchant);
};

describe("Player.computeEnchantEP at a spec's default weights", () => {
	it('gives 2543 Arcanum of Rapidity nothing to Elemental, which shows spell haste alone', async () => {
		expect(await defaultEnchantEP(Spec.SpecElementalShaman, elemental, rapidity)).toBe(0);
	});

	it('values 2543 Arcanum of Rapidity at the haste rating weight for Enhancement, which shows melee haste', async () => {
		expect(await defaultEnchantEP(Spec.SpecEnhancementShaman, enhancement, rapidity)).toBeCloseTo(
			Mechanics.HASTE_RATING_PER_HASTE_PERCENT * enhancement.defaults.epWeights.getStat(Stat.StatHasteRating),
		);
	});
});
