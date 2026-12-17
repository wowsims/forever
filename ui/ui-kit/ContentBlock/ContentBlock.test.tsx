import '@i18n/config';

import { fireEvent, render, screen } from '@testing-library/react';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';

import { ContentBlock, type ContentBlockHeaderProps } from './ContentBlock';

const CollapsibleBlock = () => {
	const [expanded, setExpanded] = useState(true);

	return (
		<ContentBlock
			config={{
				header: {
					title: 'Preset Configurations',
					collapsible: {
						expanded,
						onToggle: () => setExpanded(!expanded),
					},
				},
			}}>
			<p>Preset builds</p>
		</ContentBlock>
	);
};

describe('ContentBlock', () => {
	it.each([
		['absent', {}],
		['an empty object', { header: {} as ContentBlockHeaderProps }],
	])('renders no header when config.header is %s', (_, config) => {
		render(<ContentBlock className="mt-2" config={config} />);
		expect(screen.queryByTestId('content-block-header')).toBeNull();
	});

	// Five of the eight shipped header tooltips are translation strings carrying <strong> or <br>.
	it('renders a header tooltip as HTML, not as escaped text', () => {
		render(<ContentBlock className="mt-2" config={{ header: { title: 'Raid Buffs', tooltip: 'Buffs by <strong>other</strong> members' } }} />);
		fireEvent.mouseEnter(screen.getByRole('button'));
		expect(screen.getByText('other').tagName).toBe('STRONG');
	});

	it('collapses the body from the accordion-style header', () => {
		render(<CollapsibleBlock />);

		const trigger = screen.getByText('Preset Configurations');
		expect(trigger.getAttribute('aria-expanded')).toBe('true');
		expect(screen.getByText('Preset builds')).toBeDefined();

		fireEvent.click(trigger);

		expect(screen.getByRole('button', { name: 'Preset Configurations' }).getAttribute('aria-expanded')).toBe('false');
		expect(screen.queryByText('Preset builds')).toBeNull();
	});
});
