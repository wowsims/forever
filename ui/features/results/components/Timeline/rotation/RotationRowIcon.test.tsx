import { actionId } from '@testing/timeline_rotation';
import { render } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { RotationRowIcon } from './RotationRowIcon';

const tooltipData = vi.hoisted(() => vi.fn((..._args: Array<unknown>) => ({ 'data-spell-tooltip': '1' })));
vi.mock('@sim/proto/action_id/tooltip_data', () => ({ actionIdTooltipProps: tooltipData }));

const mount = (tooltip?: 'spell' | 'buffAura') =>
	render(<RotationRowIcon actionId={actionId('Fireball')} tooltip={tooltip} />).container.querySelector<HTMLAnchorElement>(
		'[data-testid="rotation-row-icon"]',
	)!;

describe('RotationRowIcon', () => {
	it('paints the action’s icon and links to it, hardened against the cross-origin opener', () => {
		const icon = mount();
		expect(icon.style.backgroundImage).toContain('Fireball.png');
		expect(icon.getAttribute('href')).toContain('wowhead');
		expect(icon.getAttribute('rel')).toBe('noopener noreferrer');
	});

	it('carries a tooltip only when it is asked for, and the aura’s when told to', () => {
		expect(mount().hasAttribute('data-spell-tooltip')).toBe(false);
		expect(tooltipData).not.toHaveBeenCalled();

		const icon = mount('buffAura');
		expect(tooltipData).toHaveBeenCalledWith(expect.anything(), { useBuffAura: true });
		expect(icon.dataset.spellTooltip).toBe('1');
	});
});
