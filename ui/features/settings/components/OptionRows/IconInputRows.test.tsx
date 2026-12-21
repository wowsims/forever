import type { IconInputConfig } from '@features/inputs/icon_inputs';
import { APLRotation } from '@generated/proto/apl';
import { Debuffs } from '@generated/proto/buffs';
import { Stat } from '@generated/proto/common';
import type { Player } from '@sim/player/player';
import { ActionId } from '@sim/proto/action_id';
import { UnitStat } from '@sim/proto/stats';
import { renderWithHost } from '@testing/react';
import { filled } from '@testing/sim/hooks';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { IconInputRows } from './IconInputRows';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const SPEC = {
	autoRotation: () => APLRotation.create(),
	epStats: [Stat.StatAttackPower],
	displayStats: [UnitStat.fromStat(Stat.StatAttackPower)],
	presets: { epWeights: [] },
};

// A choice list with one choice besides none, as a spec writes a trained-or-not pet ability. It stores into the raid's
// Hunter's Mark here, a field the test can read back.
const markInput: IconInputConfig<Player<any>, number> = {
	type: 'iconEnum',
	id: 'test-mark',
	label: 'Mark',
	storeField: 'raid:debuffs',
	zeroValue: 0,
	equals: (a: number, b: number) => a === b,
	values: [{ value: 0 }, { value: 1, actionId: ActionId.fromSpellId(14325) }],
	getValue: (player: Player<any>) => (player.getRaid()!.getDebuffs().huntersMark ? 1 : 0),
	setValue: (player: Player<any>, value: number) => player.getRaid()!.setDebuffs({ ...player.getRaid()!.getDebuffs(), huntersMark: value > 0 }),
};

beforeAll(() => serveDatabase());

describe('IconInputRows', () => {
	it('offers a choice list with one choice besides none as a row that turns it on and off', async () => {
		const { player, host } = await makeIndividualSim({ config: SPEC });
		player.getRaid()!.setDebuffs(Debuffs.create());
		vi.spyOn(ActionId.prototype, 'fill').mockImplementation(function (this: ActionId) {
			return Promise.resolve(filled(this, `Spell ${this.spellId}`, 'icon.jpg'));
		});
		renderWithHost(<IconInputRows player={player} inputs={[markInput]} />, host as unknown as Record<string, unknown>);

		expect(screen.queryByRole('combobox')).toBeNull();
		await userEvent.click(screen.getByRole('switch', { name: 'Mark' }));
		expect(player.getRaid()!.getDebuffs().huntersMark).toBe(true);

		await userEvent.click(screen.getByRole('switch', { name: 'Mark' }));
		expect(player.getRaid()!.getDebuffs().huntersMark).toBe(false);
	});
});
