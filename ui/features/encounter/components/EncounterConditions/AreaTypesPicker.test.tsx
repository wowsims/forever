import { AreaType } from '@generated/proto/common';
import type { Encounter } from '@sim/raid/encounter';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { AreaTypesPicker } from './AreaTypesPicker';

const source = vi.hoisted(() => {
	const listeners = new Set<() => void>();
	return {
		subscribe: (onChange: () => void) => {
			listeners.add(onChange);
			return () => listeners.delete(onChange);
		},
		notify: () => Array.from(listeners).forEach(listener => listener()),
	};
});
vi.mock('@sim/hooks/useStoreField', () => ({ useStoreField: () => source.subscribe }));
vi.mock('@ui-kit/hooks/usePortalContainer', () => ({ usePortalContainer: () => null }));
vi.mock('@i18n/config', () => ({ default: { t: (key: string) => key } }));
vi.mock('@i18n/localization', () => ({
	translateAreaType: (value: number) => `area-${value}`,
}));
const trackEvent = vi.hoisted(() => vi.fn());
vi.mock('../../../../tracking/utils', () => ({ trackEvent }));

class FakeEncounter {
	areaTypes: Array<AreaType> = [];
	getAreaTypes() {
		return this.areaTypes;
	}
	setAreaTypes(next: Array<AreaType>) {
		this.areaTypes = [...next].sort((a, b) => a - b);
		source.notify();
	}
}

const mount = (encounter: FakeEncounter) => render(<AreaTypesPicker encounter={encounter as unknown as Encounter} />);
const options = () => within(screen.getByTestId('multi-combo-box-list')).getAllByRole('option');

describe('AreaTypesPicker', () => {
	it('adds and drops kinds of area, tracking each change', () => {
		const encounter = new FakeEncounter();
		encounter.areaTypes = [AreaType.AreaTypeSnowy];
		mount(encounter);

		fireEvent.click(screen.getByTestId('multi-combo-box-trigger'));
		fireEvent.click(options().find(option => option.textContent === `area-${AreaType.AreaTypeMountainous}`)!);
		expect(encounter.areaTypes).toEqual([AreaType.AreaTypeMountainous, AreaType.AreaTypeSnowy]);
		expect(trackEvent).toHaveBeenCalledWith(expect.objectContaining({ category: 'area', label: 'mountainous', value: true }));

		const removes = [...document.querySelectorAll('[aria-label="settings_tab.encounter.area_types.remove"]')];
		expect(removes).toHaveLength(2);
		fireEvent.click(removes[1]);
		expect(encounter.areaTypes).toEqual([AreaType.AreaTypeMountainous]);
		expect(trackEvent).toHaveBeenCalledWith(expect.objectContaining({ category: 'area', label: 'snowy', value: false }));
	});
});
