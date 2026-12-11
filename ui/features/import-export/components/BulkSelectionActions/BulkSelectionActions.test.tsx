import { setDropsSources } from '@features/bulk/model/drops/settings';
import { setBulkMode } from '@features/bulk/model/mode';
import { IndividualSimSettings } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { seedBulkSettings } from '@sim/settings/bulk_settings';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { fireEvent, screen, waitFor } from '@testing-library/react';
import { beforeAll, describe, expect, it, vi } from 'vitest';

// The exporter dialog reaches the addon importer, which asks GitHub for its version when its module loads.
// Answered offline here, in `vi.hoisted` so it runs before the imports, no request is left open when the window
// closes.
vi.hoisted(() => {
	(globalThis as unknown as { fetch: unknown }).fetch = () => Promise.reject(new Error('offline'));
});

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

import { renderWithHost } from '@testing/react';

import { EXPORT_CATEGORY_OPTIONS, JSON_EXPORTER } from '../../exporters';
import { JSON_IMPORTER } from '../../importers';
import { BulkSelectionActions } from './BulkSelectionActions';

const SCHOLOMANCE = 'drop:2057:10508';

beforeAll(() => serveDatabase());

// A warrior in Drops with one source selected.
const renderReady = async () => {
	const { host, player } = await makeIndividualSim();
	seedBulkSettings(player);
	setBulkMode(player, 'drops');
	setDropsSources(player, [SCHOLOMANCE]);
	renderWithHost(<BulkSelectionActions />, host);
};

const enabled = async (testId: string) => {
	const button = screen.getByTestId(testId);
	await waitFor(() => expect(button.hasAttribute('disabled')).toBe(false));
	return button;
};

describe('BulkSelectionActions', () => {
	it('keeps both buttons disabled until the sim is ready', () => {
		renderWithHost(<BulkSelectionActions />, { sim: { waitForInit: () => new Promise(() => {}) } });
		expect(screen.getByTestId('bulk-selection-export').hasAttribute('disabled')).toBe(true);
		expect(screen.getByTestId('bulk-selection-import').hasAttribute('disabled')).toBe(true);
	});

	it('opens the JSON export with only Batch ticked, and the text holds the selection and no gear', async () => {
		await renderReady();
		fireEvent.click(await enabled('bulk-selection-export'));

		expect(screen.getByTestId('sim-dialog-title').textContent).toBe(JSON_EXPORTER.title);
		const ticked = (label: string) => screen.getByRole('checkbox', { name: label }).getAttribute('aria-checked');
		expect(EXPORT_CATEGORY_OPTIONS.map(option => ticked(option.label))).toEqual(EXPORT_CATEGORY_OPTIONS.map(() => 'false'));
		expect(ticked(i18n.t('export.categories.batch.label'))).toBe('true');
		const settings = IndividualSimSettings.fromJsonString(screen.getByTestId<HTMLTextAreaElement>('exporter-textarea').value);
		expect(settings.batch?.drops?.sources).toEqual([SCHOLOMANCE]);
		expect(settings.player?.equipment).toBeUndefined();
	});

	it('opens the JSON importer', async () => {
		await renderReady();
		fireEvent.click(await enabled('bulk-selection-import'));

		expect(screen.getByTestId('sim-dialog-title').textContent).toBe(JSON_IMPORTER.title);
		expect(screen.getByTestId('importer-textarea')).toBeTruthy();
	});
});
