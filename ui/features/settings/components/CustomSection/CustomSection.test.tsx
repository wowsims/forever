import { SimHostProvider } from '@sim/context/SimHostContext';
import type { CustomSection as CustomSectionConfig } from '@sim/spec_config';
import { act, render } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

// The real source selects from a zustand store on `player.sim`; the source is stubbed and driven
// directly.
const source = vi.hoisted(() => {
	const listeners = new Set<() => void>();
	return { listeners, notify: () => listeners.forEach(listener => listener()) };
});
vi.mock('@sim/state/subscriptions', async () => {
	const { mockSubscriptions } = await import('@testing/sim/subscriptions');
	const { noopSubscribe } = await import('@testing/sim/fake_host');
	return mockSubscriptions(noopSubscribe, {
		subscribePlayerChange: () => (onChange: () => void) => {
			source.listeners.add(onChange);
			return () => source.listeners.delete(onChange);
		},
	});
});

// Both take a live player and are covered by their own suites.
vi.mock('@features/inputs/components/ConnectedIconInput', () => ({
	ConnectedIconInput: ({ config }: { config: { layout?: string } }) => (
		<div className="icon-picker-root" data-testid="icon-picker-root" data-layout={config.layout} />
	),
}));
vi.mock('@features/inputs/components/ConnectedInput', () => ({
	ConnectedInput: ({ config }: { config: { id: string; layout?: string } }) => (
		<div data-testid="input-picker-stub" data-id={config.id} data-layout={config.layout} />
	),
}));

const { CustomSection } = await import('./CustomSection');

/** Stands in for the player: the one flag the `when` predicates below ask about. */
const player = { shown: true };

const mount = (section: Partial<CustomSectionConfig<any>>) => {
	const { container } = render(
		<SimHostProvider host={{ player } as never}>
			<CustomSection section={{ id: 'totems', title: 'Totems', ...section } as CustomSectionConfig<any>} />
		</SimHostProvider>,
	);
	return container.querySelector('[data-testid="content-block"]') as HTMLElement;
};

describe('CustomSection', () => {
	beforeEach(() => {
		player.shown = true;
		source.listeners.clear();
	});

	it('renders no block at all when `when` is false at mount', () => {
		expect(mount({ when: () => false })).toBeNull();
	});

	it('unmounts and remounts the block as the player changes', () => {
		const block = () => document.querySelector('[data-testid="content-block"]');
		mount({ when: ((subject: typeof player) => subject.shown) as unknown as CustomSectionConfig<any>['when'] });
		expect(block()).toBeTruthy();

		act(() => {
			player.shown = false;
			source.notify();
		});
		expect(block()).toBeNull();

		act(() => {
			player.shown = true;
			source.notify();
		});
		expect(block()).toBeTruthy();
	});
});
