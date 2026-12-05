import { FakeSource } from '@testing/inputs';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { ConnectedBooleanPicker } from './ConnectedBooleanPicker';
import type { BooleanPickerConfig } from './types';

type Settings = FakeSource<boolean>;

const configFor = (extra: Partial<BooleanPickerConfig<Settings>> = {}): BooleanPickerConfig<Settings> => ({
	id: 'use-item-swap',
	label: 'Enable Item Swap',
	storeSubscribe: settings => settings.subscribe,
	getValue: settings => settings.value,
	setValue: (settings, value) => settings.set(value),
	...extra,
});

const checkbox = () => screen.getByRole('checkbox') as HTMLButtonElement;
const isChecked = (el: HTMLElement) => el.getAttribute('aria-checked') === 'true';

describe('ConnectedBooleanPicker', () => {
	it('shows the source value and writes back through setValue', () => {
		const settings = new FakeSource(true);
		render(<ConnectedBooleanPicker modObject={settings} config={configFor()} />);
		expect(isChecked(checkbox())).toBe(true);

		fireEvent.click(checkbox());
		expect(settings.value).toBe(false);
		expect(isChecked(checkbox())).toBe(false);
	});

	it('subscribes once and unsubscribes on unmount', () => {
		const settings = new FakeSource(false);
		const { unmount } = render(<ConnectedBooleanPicker modObject={settings} config={configFor()} />);
		expect(settings.listenerCount).toBe(1);
		unmount();
		expect(settings.listenerCount).toBe(0);
	});
});
