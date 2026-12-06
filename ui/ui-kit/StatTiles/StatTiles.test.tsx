import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { StatTiles } from './StatTiles';

describe('StatTiles', () => {
	it('renders one tile per item, its value above its label', () => {
		render(
			<StatTiles
				testId="headline"
				items={[
					{ value: '3:00', label: 'Duration' },
					{ value: '2', label: 'Targets', key: 'targets' },
				]}
			/>,
		);

		const tiles = [...screen.getByTestId('headline').children].map(tile => [...tile.children].map(part => part.textContent));
		expect(tiles).toEqual([
			['3:00', 'Duration'],
			['2', 'Targets'],
		]);
	});
});
