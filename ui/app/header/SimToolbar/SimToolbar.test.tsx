import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { ToastArea, toastManager } from '@ui-kit/Toast';
import { describe, expect, it, vi } from 'vitest';

import { SimToolbarView } from './SimToolbar';

vi.mock('@i18n/config', () => ({ default: { t: (key: string) => key } }));

const update = { latest: 'v1.2.3', status: { state: 'idle' as const }, onUpdate: () => {} };

// The toast goes to the shared manager, so its area is mounted beside the toolbar.
const renderUpdatable = async () => {
	render(
		<>
			<ToastArea manager={toastManager} />
			<SimToolbarView knownIssues={[]} outdatedNativeSim nativeSimUpdate={update} onOpenSettings={() => {}} />
		</>,
	);
	await screen.findByText('info.native_sim_update_toast');
};

describe('SimToolbarView', () => {
	it('offers the update in a toast that opens the update dialog', async () => {
		await renderUpdatable();

		await act(async () => {
			fireEvent.click(screen.getByRole('button', { name: 'info.native_sim_update_title' }));
		});

		expect(await screen.findByTestId('native-sim-update-dialog')).toBeTruthy();
	});

	it('closes the toast when the dialog opens from the toolbar', async () => {
		await renderUpdatable();

		await act(async () => {
			fireEvent.click(screen.getByTestId('native-sim-update'));
		});

		expect(await screen.findByTestId('native-sim-update-dialog')).toBeTruthy();
		await waitFor(() => expect(screen.queryByText('info.native_sim_update_toast')).toBeNull());
	});
});
