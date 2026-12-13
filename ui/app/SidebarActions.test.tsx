import { SidebarRegistry } from '@app/sidebar_registry';
import { render } from '@testing-library/react';
import { SidebarActionButton, SidebarDisabledContext } from '@ui-kit/SidebarActionButton';
import { beforeEach, describe, expect, it } from 'vitest';

import { SidebarActions } from './SidebarActions';

let container: HTMLElement;

// `SimApp` provides the gate around this and the sim's own two actions alike, so the test does too.
const renderActions = (registry: SidebarRegistry, disabled = false) =>
	render(
		<SidebarDisabledContext value={disabled}>
			<SidebarActions registry={registry} />
		</SidebarDisabledContext>,
		{ container },
	);

const buttons = () => [...container.querySelectorAll('button')];

beforeEach(() => {
	container = document.createElement('div');
	document.body.appendChild(container);
});

describe('SidebarActions', () => {
	it('renders entries in the registry order, buttons and custom entries alike', () => {
		const registry = new SidebarRegistry();
		registry.add({ id: 'dps-action', label: 'Simulate', testId: 'dps-action', onClick: () => {} });
		registry.add({ id: 'custom', render: () => <div className="custom-entry" /> });
		registry.add({ id: 'ep-weights-action', label: 'Stat Weights', testId: 'ep-weights-action', onClick: () => {} });

		expect(container.children).toHaveLength(0);
		renderActions(registry);
		expect([...container.children].map(child => child.getAttribute('data-testid') === 'dps-action')).toEqual([true, false, false]);
		expect([...container.children][1].classList.contains('custom-entry')).toBe(true);
		expect([...container.children].map(child => child.getAttribute('data-testid') === 'ep-weights-action')).toEqual([false, false, true]);
		[0, 2].forEach(i => {
			const child = [...container.children][i];
			expect(child.tagName).toBe('BUTTON');
			expect(child.hasAttribute('data-sidebar-action')).toBe(true);
		});
	});

	// A spec rendering its own button through `render` cannot opt out of the unlaunched-sim gate by
	// forgetting to thread the flag.
	it('disables a custom entry that uses the shared button, not just declarative entries', () => {
		const registry = new SidebarRegistry();
		registry.add({ id: 'dps-action', label: 'Simulate', onClick: () => {} });
		registry.add({ id: 'custom', render: () => <SidebarActionButton onClick={() => {}}>Spec thing</SidebarActionButton> });

		renderActions(registry, true);

		expect(buttons().map(button => button.disabled)).toEqual([true, true]);
	});
});
