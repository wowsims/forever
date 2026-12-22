import type { IconEnumPickerConfig } from '@features/inputs/configs';
import { OVERWRITTEN_PICKER_FIELDS } from '@features/settings/model/consumables';
import { RaidBuffs } from '@generated/proto/buffs';
import { ConsumesSpec } from '@generated/proto/common';
import type { Player } from '@sim/player/player';
import { ActionId } from '@sim/proto/action_id';
import { renderWithHost } from '@testing/react';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { act } from '@testing-library/react';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { CategoryRow } from './CategoryRow';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const FIRST = 101;
const SECOND = 102;
const allowed = (player: Player<any>) => !player.getRaid()!.getBuffs().arcaneIntellect;

// A slot of two choices, stored as the flask. Arcane Intellect stands in for a condition that takes options away.
const slot = (second: (player: Player<any>) => boolean, first: (player: Player<any>) => boolean = () => true): IconEnumPickerConfig<Player<any>, number> => ({
	storeField: OVERWRITTEN_PICKER_FIELDS,
	zeroValue: 0,
	equals: (a, b) => a === b,
	values: [
		{ value: 0 },
		{ value: FIRST, actionId: ActionId.fromItemId(FIRST), showWhen: first },
		{ value: SECOND, actionId: ActionId.fromItemId(SECOND), showWhen: second },
	],
	getValue: player => player.getConsumes().flaskId,
	setValue: (player, value) => player.setConsumes({ ...player.getConsumes(), flaskId: value }),
});

const renderRow = async (config: IconEnumPickerConfig<Player<any>, number>) => {
	const { player, host } = await makeIndividualSim();
	player.setConsumes(ConsumesSpec.create({ flaskId: SECOND }));
	player.getRaid()!.setBuffs(RaidBuffs.create());
	renderWithHost(
		<CategoryRow player={player} configs={[config]} label="Agility" added={false} onCleared={() => {}} />,
		host as unknown as Record<string, unknown>,
	);
	return {
		flask: () => player.getConsumes().flaskId,
		allow: (on: boolean) => act(() => player.getRaid()!.setBuffs(RaidBuffs.create({ arcaneIntellect: !on }))),
	};
};

beforeAll(() => serveDatabase());

describe('CategoryRow', () => {
	it('gives a hidden slot its pick back when the slot shows again, though the row left the page with it', async () => {
		const { flask, allow } = await renderRow(slot(allowed, allowed));
		allow(false);
		expect(flask()).toBe(0);
		allow(true);
		expect(flask()).toBe(SECOND);
	});

	it('clears a pick whose own option hides while the slot still offers another', async () => {
		const { flask, allow } = await renderRow(slot(allowed));
		allow(false);
		expect(flask()).toBe(0);
	});
});
