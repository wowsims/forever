import { createLink } from '@features/import-export/exporters/link';
import { ConsumesPicker } from '@features/settings/components/ConsumesPicker';
import { StatOptionRows } from '@features/settings/components/OptionRows/StatOptionRows';
import { BUFFS_CONFIG, PARTY_BUFFS_CONFIG } from '@features/settings/model/buffs_debuffs';
import { ArcaneIntellect } from '@features/settings/model/buffs_debuffs_auto_gen';
import { relevantStatOptions, statOptionScope } from '@features/settings/model/stat_options';
import { shownStats } from '@features/stat-filters/model/stat_filters';
import { ConsumableType, ConsumesSpec, Stat, UnitStats } from '@generated/proto/common';
import { Consumable } from '@generated/proto/db';
import { IndividualSimSettings, StatFilters, UIDatabase } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { SimSettingCategories } from '@sim/constants/sim_settings';
import { ActionId } from '@sim/proto/action_id';
import { LinkImportPrompt } from '@sim/state/link_import_prompt';
import { getEnumValues } from '@sim/utils/collections';
import { renderWithHost } from '@testing/react';
import { fillNames } from '@testing/sim/hooks';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { memoryEnv } from '@testing/sim/memory_env';
import { acceptAll, loadSettings, selectionOf, STORAGE_KEY } from '@testing/sim/stat_filters';
import { waitFor } from '@testing-library/react';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import warrior from './warrior/dps/spec';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const ELIXIR_OF_GREATER_AGILITY = Consumable.create({
	id: 9187,
	name: 'Elixir of Greater Agility',
	type: ConsumableType.ConsumableTypeElixir,
	lvl: 38,
	unitStats: UnitStats.create({ stats: Object.assign(new Array<number>(42).fill(0), { [Stat.StatAgility]: 25 }) }),
	groupKey: '29/1',
	groupName: 'Agility',
});
// With a second elixir in its group, Agility is a list, as in the shipped database.
const ELIXIR_OF_AGILITY = Consumable.create({ ...ELIXIR_OF_GREATER_AGILITY, id: 8949, name: 'Elixir of Agility', lvl: 27 });

// Strength only, so the Intellect raid buff and the Agility elixir are both hidden.
const viewerStatFilters = StatFilters.create({ buffs: selectionOf(Stat.StatStrength), consumables: selectionOf(Stat.StatStrength) });

const warriorSim = (env = memoryEnv()) => makeIndividualSim({ spec: warrior.spec, config: warrior, env });

beforeAll(() => serveDatabase(UIDatabase.create({ consumables: [ELIXIR_OF_AGILITY, ELIXIR_OF_GREATER_AGILITY] })));

describe('a shared build', () => {
	it("arrives picked where the viewer's stat filters hide it, offered as kept, and runs", async () => {
		const sender = await warriorSim();
		sender.sim.raid.setBuffs({ ...sender.sim.raid.getBuffs(), arcaneIntellect: true });
		sender.player.setConsumes(ConsumesSpec.create({ elixirIds: [ELIXIR_OF_GREATER_AGILITY.id] }));
		sender.sim.setFilters({ ...sender.sim.getFilters(), statFilters: StatFilters.create({ buffs: selectionOf(Stat.StatIntellect) }) });
		const link = new URL(await createLink(sender.host, getEnumValues(SimSettingCategories) as Array<SimSettingCategories>));

		const autosave = await warriorSim();
		autosave.sim.setFilters({ ...autosave.sim.getFilters(), statFilters: viewerStatFilters });
		const env = memoryEnv({ hash: link.hash, search: link.search });
		env.storage.setItem(STORAGE_KEY, IndividualSimSettings.toJsonString(autosave.host.toProto()));
		const viewer = await warriorSim(env);
		const linkImport = new LinkImportPrompt();
		loadSettings(viewer, linkImport);
		acceptAll(linkImport);

		expect(StatFilters.equals(viewer.sim.getFilters().statFilters!, viewerStatFilters)).toBe(true);
		const buffStats = shownStats(viewer.sim.getFilters(), 'buffs', statOptionScope([...BUFFS_CONFIG, ...PARTY_BUFFS_CONFIG], warrior));
		const shown = new Set(buffStats.map(stat => stat.getStat()));
		expect(shown.has(Stat.StatIntellect)).toBe(false);

		fillNames();
		const { container } = renderWithHost(
			<>
				<StatOptionRows options={relevantStatOptions(BUFFS_CONFIG, warrior, shown)} />
				<ConsumesPicker />
			</>,
			viewer.host,
		);
		// The options whose swatch carries the kept badge, each found by its icon's link.
		const kept = (selector: string, href: string) =>
			waitFor(() => {
				const option = [...container.querySelectorAll(selector)].find(element => element.querySelector(`a[href="${href}"]`));
				expect(option?.querySelector('[data-testid="icon-swatch-kept"]')?.getAttribute('data-tooltip-content')).toBe(
					i18n.t('stat_filters.kept_tooltip'),
				);
				return option!;
			});

		// Arcane Intellect is the Intellect group's pick, with the Incense Candle.
		const buff = await kept('[data-testid="option-slot"]', ActionId.makeSpellUrl(ArcaneIntellect.actionId!.spellId));
		expect(buff.hasAttribute('data-active')).toBe(true);
		const elixir = await kept('[data-testid="option-slot"]', ActionId.makeItemUrl(ELIXIR_OF_GREATER_AGILITY.id));
		expect(elixir.hasAttribute('data-active')).toBe(true);

		const request = viewer.sim.makeRaidSimRequest();
		expect(request.raid!.buffs!.arcaneIntellect).toBe(true);
		expect(request.raid!.parties[0].players[0].consumables!.elixirIds).toEqual([ELIXIR_OF_GREATER_AGILITY.id]);
	});
});
