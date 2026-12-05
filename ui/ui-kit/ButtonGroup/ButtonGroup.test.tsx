import { render, screen } from '@testing-library/react';
import { Button } from '@ui-kit/Button';
import { describe, expect, it } from 'vitest';

import { ButtonGroup } from './ButtonGroup';

describe('ButtonGroup', () => {
	it('sizes every Button in a sized group as the group, over the size the button sets itself', () => {
		render(
			<ButtonGroup size="xs">
				<Button>One</Button>
				<Button size="md">Two</Button>
			</ButtonGroup>,
		);
		expect(screen.getAllByRole('button').map(button => button.getAttribute('data-size'))).toEqual(['xs', 'xs']);
	});
});
