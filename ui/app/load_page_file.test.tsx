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
	vi.clearAllMocks();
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

it('leaves a page the user is already leaving alone', async () => {
	const leaving = loadPageFile(async () => {
		window.dispatchEvent(new Event('beforeunload'));
		throw FAILURE;
	});
	expect(await leaving).toBeUndefined();
	expect(reload).not.toHaveBeenCalled();
	expect(screen.queryByTestId('missing-page-file')).toBeNull();
});

it('stops reloading when the server answers with two builds in turn', async () => {
	await act(async () => {
		for (const commit of ['a', 'b', 'a', 'b']) {
			restoreRelease();
			restoreRelease = withRelease({ date: '2026-11-01', commit: commit.repeat(40), gameVersion: '', specs: {} });
			document.body.innerHTML = '<div id="root"></div>';
			await loadPageFile(missing);
		}
	});
	expect(reload).toHaveBeenCalledTimes(2);
});

it('reports the error of a file that loaded and then threw', async () => {
	const thrown = new TypeError("Cannot read properties of undefined (reading 'gear')");
	const throwing = () => Promise.reject(thrown);
	await loadPageFile(throwing);
	await act(async () => {
		await loadPageFile(throwing);
	});
	expect(captureException.mock.calls).toEqual([[thrown]]);
});

it('does not reload a tab that cannot remember it did', async () => {
	vi.spyOn(sessionStorage, 'getItem').mockImplementation(() => {
		throw new Error('storage is off');
	});
	await act(async () => {
		await loadPageFile(missing);
	});
	expect(reload).not.toHaveBeenCalled();
	expect(screen.getByTestId('missing-page-file')).toBeDefined();
});
