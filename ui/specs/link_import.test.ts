// A sim link loaded through the host's own `fromProto` and serialization context, with a real spec's config.
import { SimHostObject } from '@app/individual_sim_ui';
import { Stat } from '@generated/proto/common';
import { IndividualSimSettings } from '@generated/proto/ui';
import type { SpecDefinition } from '@sim/spec_config';
import { LinkImportPrompt } from '@sim/state/link_import_prompt';
import { encodeLinkHash } from '@sim/state/sim_links';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { memoryEnv } from '@testing/sim/memory_env';
import { loadSettings, STORAGE_KEY } from '@testing/sim/stat_filters';
import { beforeAll, expect, it, vi } from 'vitest';

import dpsPriest from './priest/dps/spec';
import protectionWarrior from './warrior/protection/spec';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(() => serveDatabase());

const settingsOf = async (def: SpecDefinition<any>, mutate: (settings: IndividualSimSettings) => void) => {
	const settings = (await makeIndividualSim({ spec: def.spec, config: def })).host.toProto();
	mutate(settings);
	return settings;
};

// The page of `def` with `link` in its hash over the `saved` autosave, before the load. The host is as its
// constructor leaves it, for what the load reads.
const pageWithLink = async (def: SpecDefinition<any>, link: IndividualSimSettings, categories: string, saved?: IndividualSimSettings) => {
	const env = memoryEnv({ hash: '#' + (await encodeLinkHash(IndividualSimSettings.toBinary(link))), search: `?i=${categories}` });
	if (saved) env.storage.setItem(STORAGE_KEY, IndividualSimSettings.toJsonString(saved));
	const { sim, player } = await makeIndividualSim({ spec: def.spec, config: def, env });
	const host = Object.assign(Object.create(SimHostObject.prototype), {
		simDisabled: false,
		player,
		sim,
		individualConfig: def,
		reforger: null,
		applyDefaults: () => sim.applyDefaults(false, false),
	}) as SimHostObject<any>;
	return { host, player, sim, linkImport: new LinkImportPrompt() };
};

it('offers nothing for a link whose only change is a dummy count the spec may not use', async () => {
	const saved = await settingsOf(dpsPriest, () => {});
	const link = IndividualSimSettings.clone(saved);
	link.targetDummies = 3;
	const { host, player, sim, linkImport } = await pageWithLink(dpsPriest, link, 'x', saved);

	loadSettings({ host, player }, linkImport);

	expect(linkImport.getPending()).toBeNull();
	expect(sim.raid.getTargetDummies()).toBe(0);
});

it("keeps a Protection warrior's default tank ref stat under a UI settings link that holds none", async () => {
	const link = await settingsOf(protectionWarrior, settings => {
		settings.settings!.iterations = 1234;
		settings.tankRefStat = 0;
		settings.hasTankRefStat = false;
	});
	const { host, player, linkImport } = await pageWithLink(protectionWarrior, link, 'u');
	player.setRefStat('tankRefStat', Stat.StatStamina);
	loadSettings({ host, player }, linkImport);

	linkImport.getPending()!.resolve([...linkImport.getPending()!.categories]);

	expect(player.getRefStat('tankRefStat')).toBe(Stat.StatStamina);
});

// Saved settings and links go through JSON and binary, so each round trip takes both.
const roundTrips = (settings: IndividualSimSettings) => [
	IndividualSimSettings.fromJsonString(IndividualSimSettings.toJsonString(settings)),
	IndividualSimSettings.fromBinary(IndividualSimSettings.toBinary(settings)),
];

it("keeps a Protection warrior's Strength tank ref stat through a save and a load", async () => {
	const { player, host } = await makeIndividualSim({ spec: protectionWarrior.spec, config: protectionWarrior });
	player.setRefStat('tankRefStat', Stat.StatStrength);
	const saved = host.toProto();

	for (const settings of roundTrips(saved)) {
		player.setRefStat('tankRefStat', Stat.StatStamina);
		host.fromProto(settings);
		expect(player.getRefStat('tankRefStat')).toBe(Stat.StatStrength);
	}
});

it('loads an envelope saved before the has flags as before: no ref stat takes the default, any other stat stays', async () => {
	const { player, host } = await makeIndividualSim({ spec: protectionWarrior.spec, config: protectionWarrior });
	const old = IndividualSimSettings.clone(host.toProto());
	old.hasDpsRefStat = old.hasHealRefStat = old.hasTankRefStat = false;

	old.tankRefStat = 0;
	for (const settings of roundTrips(old)) {
		player.setRefStat('tankRefStat', Stat.StatAgility);
		host.fromProto(settings);
		expect(player.getRefStat('tankRefStat')).toBe(Stat.StatStamina);
	}

	old.tankRefStat = Stat.StatArmor;
	for (const settings of roundTrips(old)) {
		player.setRefStat('tankRefStat', Stat.StatStamina);
		host.fromProto(settings);
		expect(player.getRefStat('tankRefStat')).toBe(Stat.StatArmor);
	}
});
