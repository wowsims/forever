import { ItemType } from '@generated/proto/common';
import { type UIItem, UIItem_FactionRestriction } from '@generated/proto/ui';
import { render } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

const { HREF } = vi.hoisted(() => ({ HREF: 'https://www.wowhead.com/mop-classic/item=1' }));

vi.mock('@sim/hooks/useActionId', () => ({
	useActionId: () => ({ iconUrl: 'icon.jpg', name: 'Item', href: HREF, ready: true }),
}));

import { BulkItemSearchRow } from './BulkItemSearchRow';

const item = () =>
	({
		id: 1,
		name: 'Item',
		quality: 4,
		ilvl: 500,
		type: ItemType.ItemTypeHead,
		nameDescription: '',
		factionRestriction: UIItem_FactionRestriction.UNSPECIFIED,
	}) as unknown as UIItem;

const anchor = (container: HTMLElement) => container.querySelector<HTMLAnchorElement>('a[data-item-id]')!;

describe('BulkItemSearchRow', () => {
	it('cancels the link on a click and lets it reach the option around the row, which selects', () => {
		const onSelect = vi.fn();
		const { container } = render(
			<div role="option" aria-selected={false} onClick={onSelect}>
				<BulkItemSearchRow item={item()} />
			</div>,
		);
		const click = new MouseEvent('click', { bubbles: true, cancelable: true });
		anchor(container).dispatchEvent(click);

		expect(click.defaultPrevented).toBe(true);
		expect(onSelect).toHaveBeenCalledOnce();
	});
});
