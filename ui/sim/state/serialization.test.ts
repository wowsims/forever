import { Stat } from '@generated/proto/common';
import { IndividualSimSettings } from '@generated/proto/ui';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { epReferencePicks, type EpReferenceStats } from '../settings/stat_weight_settings';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(() => serveDatabase());

const NO_PICKS: EpReferenceStats = { damage: undefined, healing: undefined, mitigation: undefined };

describe('the EP reference picks in saved settings', () => {
	const throughJson = (settings: IndividualSimSettings) => IndividualSimSettings.fromJsonString(IndividualSimSettings.toJsonString(settings));

	it('load from the three older fields when a payload has only those, where 0 is no pick', async () => {
		const { player, host } = await makeIndividualSim();
		const { epReferences: _, ...older } = host.toProto();

		host.fromProto(throughJson(IndividualSimSettings.create({ ...older, dpsRefStat: Stat.StatAgility, tankRefStat: Stat.StatStamina })));

		expect(epReferencePicks(player)).toEqual({ damage: Stat.StatAgility, healing: undefined, mitigation: Stat.StatStamina });
	});

	it('survive a round trip, Strength included, and leave the older fields unset', async () => {
		const { player, host } = await makeIndividualSim();
		player.setRefStat('dpsRefStat', Stat.StatStrength);
		player.setRefStat('healRefStat', Stat.StatIntellect);
		const saved = throughJson(host.toProto());
		player.setRefStat('dpsRefStat', Stat.StatAgility);
		player.setRefStat('healRefStat', undefined);

		host.fromProto(saved);

		expect(epReferencePicks(player)).toEqual({ damage: Stat.StatStrength, healing: Stat.StatIntellect, mitigation: undefined });
		expect([saved.dpsRefStat, saved.healRefStat, saved.tankRefStat]).toEqual([0, 0, 0]);
	});

	it('stay no picks when none was made, and clear the picks of the sim they load into', async () => {
		const { player, host } = await makeIndividualSim();
		const saved = throughJson(host.toProto());
		player.setRefStat('tankRefStat', Stat.StatStamina);

		host.fromProto(saved);

		expect(epReferencePicks(player)).toEqual(NO_PICKS);
	});
});
