import { ActionId } from '@sim/proto/action_id';
import { act, render, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { MetricsActionCell } from './MetricsActionCell';

const wowhead = vi.hoisted(() => ({ calls: [] as Array<unknown> }));

vi.mock('@sim/hooks/useActionId', () => ({ useActionId: () => ({ iconUrl: '', name: '', href: '', ready: true }) }));
vi.mock('@sim/proto/action_id/tooltip_data', () => ({
	actionIdWowheadTooltipData: (...args: Array<unknown>) => {
		wowhead.calls.push(args);
		return Promise.resolve('spell=34026');
	},
}));

const actionId = ActionId.empty('Kill Command');

// The wowhead tooltip resolves a microtask after mount, so the cell is not settled until then.
const cell = async (props: Partial<Parameters<typeof MetricsActionCell>[0]> = {}) => {
	const view = render(<MetricsActionCell name="Kill Command" actionId={actionId} expandable={false} expanded={false} onToggle={() => {}} {...props} />);
	await act(async () => {});
	return view;
};

describe('MetricsActionCell', () => {
	it('writes the wowhead tooltip dataset for its action id', async () => {
		const { container } = await cell({ useBuffAura: true });

		expect(wowhead.calls).toHaveLength(1);
		expect(wowhead.calls[0]).toMatchObject([actionId, { useBuffAura: true }]);
		await waitFor(() => expect(container.querySelector<HTMLElement>('a[data-testid="metrics-action-icon"]')!.dataset.wowhead).toBe('spell=34026'));
	});
});
