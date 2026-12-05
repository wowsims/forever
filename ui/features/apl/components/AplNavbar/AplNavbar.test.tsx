import { Tabs } from '@base-ui/react/tabs';
import type { AplPaneId } from '@features/apl/model/apl_panes';
import { FakeIntersectionObserver } from '@testing/apl/dom';
import { render } from '@testing-library/react';
import { act } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('@i18n/config', () => ({ default: { t: (key: string) => key } }));
vi.mock('@features/apl/components/RotationTypePicker', () => ({
	RotationTypePicker: ({ testId }: { testId?: string }) => <div data-testid={testId} />,
}));

const ratios = (...values: Array<number>) => values.map(intersectionRatio => ({ intersectionRatio }));

const header = document.createElement('div');

const { StickyHeaderContext } = await import('@ui-kit/hooks/useStickyToolbar');
const { AplNavbar } = await import('./AplNavbar');

const mount = (activeId: AplPaneId = 'apl-priority-list', onSelect = vi.fn()) => ({
	onSelect,
	...render(
		<StickyHeaderContext value={header}>
			<Tabs.Root value={activeId} onValueChange={next => onSelect(next as AplPaneId)}>
				<AplNavbar />
			</Tabs.Root>
		</StickyHeaderContext>,
	),
});

beforeEach(() => {
	FakeIntersectionObserver.instances = [];
	vi.stubGlobal('IntersectionObserver', FakeIntersectionObserver);
});
afterEach(() => vi.unstubAllGlobals());

describe('AplNavbar', () => {
	it('carries stuck while the row no longer fits below the header', () => {
		const { container } = mount();
		const root = container.querySelector('[data-testid="apl-rotation-navbar"]')!;
		Object.defineProperty(root, 'clientHeight', { value: 40 });
		act(() => FakeIntersectionObserver.instances.at(-1)!.fire(...ratios(0.5)));
		expect(root.hasAttribute('data-stuck')).toBe(true);
		act(() => FakeIntersectionObserver.instances.at(-1)!.fire(...ratios(1)));
		expect(root.hasAttribute('data-stuck')).toBe(false);
	});

	it('reads the last record of a delivery, not the first', () => {
		const { container } = mount();
		const root = container.querySelector('[data-testid="apl-rotation-navbar"]')!;
		Object.defineProperty(root, 'clientHeight', { value: 40 });
		act(() => FakeIntersectionObserver.instances.at(-1)!.fire(...ratios(1, 0.5)));
		expect(root.hasAttribute('data-stuck')).toBe(true);
		act(() => FakeIntersectionObserver.instances.at(-1)!.fire(...ratios(0.5, 1)));
		expect(root.hasAttribute('data-stuck')).toBe(false);
	});

	it('stays unstuck while the row is not laid out, whatever the ratio says', () => {
		const { container } = mount();
		act(() => FakeIntersectionObserver.instances.at(-1)!.fire(...ratios(0)));
		expect(container.querySelector('[data-testid="apl-rotation-navbar"]')!.hasAttribute('data-stuck')).toBe(false);
	});

	// Built inside a hidden tab, the ratio goes 0 -> pinned without ever passing through 1, so a
	// threshold of [1] alone never fires again.
	it('watches for the pin with both thresholds', () => {
		Object.defineProperty(header, 'offsetHeight', { value: 63, configurable: true });
		mount();
		expect(FakeIntersectionObserver.instances).toHaveLength(1);
		expect(FakeIntersectionObserver.instances[0].options).toEqual({ rootMargin: '-64px 0px 0px 0px', threshold: [0, 1] });
	});

	it('re-measures the header and rebuilds the observer when the lg breakpoint changes', () => {
		const listeners = new Set<() => void>();
		const query = {
			matches: false,
			addEventListener: (_type: string, listener: () => void) => listeners.add(listener),
			removeEventListener: (_type: string, listener: () => void) => listeners.delete(listener),
		};
		vi.stubGlobal('matchMedia', () => query);
		Object.defineProperty(header, 'offsetHeight', { value: 65, configurable: true });

		mount();
		expect(FakeIntersectionObserver.instances[0].options).toMatchObject({ rootMargin: '-66px 0px 0px 0px' });

		Object.defineProperty(header, 'offsetHeight', { value: 63, configurable: true });
		query.matches = true;
		act(() => listeners.forEach(listener => listener()));

		expect(FakeIntersectionObserver.instances).toHaveLength(2);
		expect(FakeIntersectionObserver.instances[1].options).toMatchObject({ rootMargin: '-64px 0px 0px 0px' });
		expect(FakeIntersectionObserver.instances[0].disconnect).toHaveBeenCalled();
	});
});
