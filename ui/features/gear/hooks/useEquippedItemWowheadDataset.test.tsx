import { UIItem } from '@generated/proto/ui';
import { EquippedItem } from '@sim/proto/equipped_item';
import { render } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { useEquippedItemWowheadDataset } from './useEquippedItemWowheadDataset';

const Probe = ({ item }: { item: EquippedItem | null }) => {
	const wowhead = useEquippedItemWowheadDataset(item);
	return <a {...wowhead} />;
};

describe('useEquippedItemWowheadDataset', () => {
	it('opens the item’s own tooltip on the first render, with the suffix it carries', () => {
		const belt = new EquippedItem({ item: UIItem.create({ id: 16723, scalingOptions: { 0: { ilvl: 58 } } }) });
		const anchor = render(<Probe item={belt} />).container.querySelector('a')!;

		expect(anchor.dataset.itemTooltip).toBe('16723');
		expect(anchor.hasAttribute('data-item-suffix')).toBe(false);
	});

	it('opens no tooltip for an empty slot', () => {
		const anchor = render(<Probe item={null} />).container.querySelector('a')!;

		expect(anchor.hasAttribute('data-tooltip-id')).toBe(false);
	});
});
