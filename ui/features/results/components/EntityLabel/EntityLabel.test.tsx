import type { Entity } from '@sim/proto/combat_log';
import { render } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { EntityLabel } from './EntityLabel';

const entity = (extra: Partial<Entity>) => ({ name: 'Warrior', ownerName: '', index: 0, isTarget: false, isPet: false, ...extra }) as Entity;

describe('EntityLabel', () => {
	// A pet's bracket carries its owner, and the pet's own name sits outside it unstyled.
	it('brackets a pet under its owner and trails its own name', () => {
		const { container } = render(<EntityLabel entity={entity({ name: 'Greater Fire Elemental', ownerName: 'Shaman', index: 1, isPet: true })} />);

		expect(container.textContent).toBe('[Shaman 2] - Greater Fire Elemental');
		expect(container.querySelector('span')!.textContent).toBe('[Shaman 2]');
	});
});
