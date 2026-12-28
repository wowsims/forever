import { TabActivationContext } from '@features/hooks/useActivateTab';
import type { ReforgeOptimizerModel } from '@features/reforge/model/reforge_optimizer';
import { ItemSlot } from '@generated/proto/common';
import { ReforgeSettings } from '@sim/settings/reforge_settings';
import { renderWithHost } from '@testing/react';
import { makeBulkPlayer } from '@testing/sim/bulk_player';
import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { ReforgeSkippedSlots } from './ReforgeSkippedSlots';

const renderSkippedSlots = ({ simDisabled, onClose }: { simDisabled: boolean; onClose: () => void }) => {
	const player = makeBulkPlayer({ getGear: () => null });
	const model = {
		settings: new ReforgeSettings(player, {}),
		getSkippedEnchantSlots: () => [{ slot: ItemSlot.ItemSlotMainHand, reason: 'proc' }],
	} as unknown as ReforgeOptimizerModel;
	renderWithHost(
		<TabActivationContext value={vi.fn()}>
			<ReforgeSkippedSlots model={model} player={player} onClose={onClose} />
		</TabActivationContext>,
		{ player, sim: player.sim, simDisabled },
	);
};

describe('ReforgeSkippedSlots', () => {
	it('offers no Batch Sim link on a page without that tab', () => {
		renderSkippedSlots({ simDisabled: true, onClose: vi.fn() });

		expect(screen.getByTestId('reforge-skipped-slots-proc')).not.toBeNull();
		expect(screen.queryByTestId('reforge-open-batch-sim')).toBeNull();
	});
});
