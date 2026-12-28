import { ActionId } from '@sim/proto/action_id';
import { render } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { MetricsActionCell } from './MetricsActionCell';

const tooltip = vi.hoisted(() => ({ calls: [] as Array<unknown> }));

vi.mock('@sim/hooks/useActionId', () => ({ useActionId: () => ({ iconUrl: '', name: '', href: '', ready: true }) }));
vi.mock('@sim/proto/action_id/tooltip_data', () => ({
	actionIdTooltipProps: (...args: Array<unknown>) => {
		tooltip.calls.push(args);
		return { 'data-spell-tooltip': '34026' };
	},
}));

const actionId = ActionId.empty('Kill Command');

const cell = (props: Partial<Parameters<typeof MetricsActionCell>[0]> = {}) =>
	render(<MetricsActionCell name="Kill Command" actionId={actionId} expandable={false} expanded={false} onToggle={() => {}} {...props} />);

describe('MetricsActionCell', () => {
	it('writes the tooltip attributes for its action id', () => {
		const { container } = cell({ useBuffAura: true });

		expect(tooltip.calls).toHaveLength(1);
		expect(tooltip.calls[0]).toMatchObject([actionId, { useBuffAura: true }]);
		expect(container.querySelector<HTMLElement>('a[data-testid="metrics-action-icon"]')!.dataset.spellTooltip).toBe('34026');
	});
});
