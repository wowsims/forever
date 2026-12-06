import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { FieldSection } from './FieldSection';

const parts = (testId = 'field-section') => [...screen.getByTestId(testId).children].map(child => child.textContent);

describe('FieldSection', () => {
	it('heads the fields with its title and puts the flags in a row below them', () => {
		render(
			<FieldSection title="Defenses" flags={<span>Bleed immune</span>} testId="defenses">
				<span>Armor</span>
			</FieldSection>,
		);

		expect(screen.getByRole('heading', { name: 'Defenses' })).toBeTruthy();
		expect(parts('defenses')).toEqual(['Defenses', 'Armor', 'Bleed immune']);
	});

	it('leaves out the flags row without flags', () => {
		render(
			<FieldSection title="Defenses">
				<span>Armor</span>
			</FieldSection>,
		);

		expect(parts()).toEqual(['Defenses', 'Armor']);
	});
});
