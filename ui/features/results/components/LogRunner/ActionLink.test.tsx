import type { ActionId } from '@sim/proto/action_id';
import { act, render } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { ActionLink } from './ActionLink';

const tooltipData = vi.hoisted(() => vi.fn((..._args: Array<unknown>) => ({ 'data-spell-tooltip': '12345' })));
vi.mock('@sim/proto/action_id/tooltip_data', () => ({ actionIdTooltipProps: tooltipData }));

const actionId = (extra: Record<string, unknown> = {}) =>
	({
		name: 'Mortal Strike',
		iconUrl: 'https://wow.zamimg.com/ms.jpg',
		spellId: 12294,
		itemId: 0,
		reforgeId: 0,
		randomSuffixId: 0,
		upgradeStep: 0,
		spellIdTooltipOverride: 0,
		anyId: () => true,
		equalityKey: () => 'spell-12294',
		...extra,
	}) as unknown as ActionId;

const anchor = (container: HTMLElement) => container.querySelector('a[data-testid="log-action"]') as HTMLAnchorElement;

describe('ActionLink', () => {
	it('renders the icon and the name inside one anchor', async () => {
		const { container } = render(<ActionLink actionId={actionId()} />);
		await act(async () => {});

		expect(anchor(container).textContent).toBe(' Mortal Strike');
		expect(anchor(container).querySelector<HTMLElement>('[data-testid="log-action-icon"]')!.style.backgroundImage).toContain(
			'https://wow.zamimg.com/ms.jpg',
		);
	});

	it('opens Wowhead in a new tab without handing it a window opener', async () => {
		const { container } = render(<ActionLink actionId={actionId()} />);
		await act(async () => {});

		expect(anchor(container).getAttribute('target')).toBe('_blank');
		expect(anchor(container).getAttribute('href')).toContain('spell=12294');
		expect(anchor(container).getAttribute('rel')).toBe('noopener noreferrer');
	});

	it('writes the tooltip attributes onto the anchor', () => {
		const { container } = render(<ActionLink actionId={actionId()} />);

		expect(anchor(container).getAttribute('data-spell-tooltip')).toBe('12345');
	});

	it('asks for the buff aura when the line is an aura line', async () => {
		tooltipData.mockClear();
		render(<ActionLink actionId={actionId()} isAura />);
		await act(async () => {});

		expect(tooltipData).toHaveBeenCalledWith(expect.anything(), { useBuffAura: true });
	});
});
