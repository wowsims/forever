import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { InfoCard } from './InfoCard';

describe('InfoCard', () => {
	it('carries its testId and keeps the header and sections in the order given', () => {
		render(
			<InfoCard testId="weapon-card">
				<InfoCard.Header title="Weapons" badge={<span data-testid="badge">Saved</span>} />
				<InfoCard.Section>Speeds</InfoCard.Section>
				<InfoCard.Section dense>Table</InfoCard.Section>
			</InfoCard>,
		);

		const card = screen.getByTestId('weapon-card');
		expect([...card.children].map(part => part.textContent)).toEqual(['WeaponsSaved', 'Speeds', 'Table']);
		expect(card.firstElementChild!.contains(screen.getByTestId('badge'))).toBe(true);
	});
});
