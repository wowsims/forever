import { readTourOutcome } from '@features/onboarding/model/tour_steps';
import { withoutStorage } from '@testing/blocked_storage';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { browserEnv } from './browser_env';

afterEach(() => {
	vi.restoreAllMocks();
	localStorage.clear();
});

describe('browserEnv.storage', () => {
	it.each(withoutStorage)('holds nothing and throws nothing where the browser $name', ({ block }) => {
		block();
		const { storage } = browserEnv;
		expect(() => storage.setItem('key', 'value')).not.toThrow();
		expect(storage.getItem('key')).toBeNull();
		expect(() => storage.removeItem('key')).not.toThrow();
		// Else the tour would open on every page.
		expect(readTourOutcome(storage, 'tour')).toBe('skipped');
	});

	it('still throws when the storage is full, so a caller can make room', () => {
		vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
			throw new DOMException('The quota has been exceeded.', 'QuotaExceededError');
		});
		expect(() => browserEnv.storage.setItem('key', 'value')).toThrow('quota');
	});
});
