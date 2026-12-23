import { withRelease } from '@testing/build_info';
import { act, screen } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { loadPageFile } from './load_page_file';

vi.mock('@i18n/config', () => ({ default: { t: (key: string) => key } }));
const captureException = vi.hoisted(() => vi.fn());
vi.mock('@sentry/react', async importOriginal => ({ ...(await importOriginal<object>()), captureException }));

const reload = vi.fn();
const FAILURE = new TypeError('Failed to fetch dynamically imported module: https://www.wowsims.com/forever/bundle/spec-AAAAAAAA.chunk.js');
const missing = () => Promise.reject(FAILURE);
let restoreRelease: () => void;

beforeEach(() => {
	vi.stubGlobal('location', { reload });
	vi.spyOn(console, 'error').mockImplementation(() => {});
	restoreRelease = withRelease({ date: '2026-11-01', commit: 'a'.repeat(40), gameVersion: '', specs: {} });
	document.body.innerHTML = '<div id="root"></div>';
});

afterEach(() => {
	restoreRelease();
	sessionStorage.clear();
	document.body.innerHTML = '';
	vi.clearAllMocks();
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});

it('answers with the file', async () => {
	expect(await loadPageFile(async () => 'spec')).toBe('spec');
	expect(reload).not.toHaveBeenCalled();
});

it('reloads the page once for a missing file, then shows a message and reports it', async () => {
	expect(await loadPageFile(missing)).toBeUndefined();
	expect(reload).toHaveBeenCalledTimes(1);
	expect(captureException).not.toHaveBeenCalled();

	await act(async () => {
		expect(await loadPageFile(missing)).toBeUndefined();
	});
	expect(reload).toHaveBeenCalledTimes(1);
	expect(screen.getByTestId('missing-page-file')).toBeDefined();
	// Sentry's inbound filter drops an event that holds the browser's message.
	const [error, { extra }] = captureException.mock.calls[0];
	expect(error.message).not.toContain('dynamically imported module');
	expect(extra.reason).toContain(FAILURE.message);
});

it('does not reload a tab that cannot remember it did', async () => {
	vi.stubGlobal('sessionStorage', {
		getItem: () => {
			throw new Error('storage is off');
		},
		clear: () => {},
	});
	await act(async () => {
		await loadPageFile(missing);
	});
	expect(reload).not.toHaveBeenCalled();
	expect(screen.getByTestId('missing-page-file')).toBeDefined();
});
