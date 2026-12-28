import { ItemSlot, PseudoStat, Spec } from '@generated/proto/common';
import { UIEnchant as Enchant } from '@generated/proto/ui';
import type { SpecDefinition } from '@sim/spec_config';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import feralBear from './feralbear/spec';
import feralCat from './feralcat/spec';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(() => serveDatabase());

const superiorImpact = Enchant.create({ effectId: 1896, weaponDamage: 9 });

describe('Flat weapon damage EP in a druid form', () => {
	it.each([
		{ form: 'Cat', spec: Spec.SpecFeralCatDruid, def: feralCat as SpecDefinition<any> },
		{ form: 'Bear', spec: Spec.SpecFeralBearDruid, def: feralBear as SpecDefinition<any> },
	])('counts at the $form Form swing speed, whatever the weapon speed', async ({ spec, def }) => {
		const { player } = await makeIndividualSim({ spec, config: def });
		player.setEpWeights(def.defaults.epWeights);
		const dpsWeight = def.defaults.epWeights.getPseudoStat(PseudoStat.PseudoStatMainHandDps);

		for (const weaponSpeed of [2, 3.6]) {
			const perDamage = player.computeWeaponDamageEP(ItemSlot.ItemSlotMainHand, weaponSpeed);
			expect(player.computeEnchantEP(superiorImpact, perDamage)).toBeCloseTo((9 / def.formSwingSpeed!) * dpsWeight);
		}
	});
});
