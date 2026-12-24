import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { holidayOn, startHoliday } from './holiday';

const shown = () => document.documentElement.dataset.holiday;

describe('holidayOn', () => {
	it('counts both ends and runs across the new year', () => {
		expect(holidayOn(new Date(2030, 11, 22, 23, 59))).toBeUndefined();
		expect(holidayOn(new Date(2030, 11, 23))).toBe('christmas');
		expect(holidayOn(new Date(2031, 0, 3, 23, 59))).toBe('christmas');
		expect(holidayOn(new Date(2031, 0, 4))).toBeUndefined();
	});
});

describe('startHoliday', () => {
	beforeEach(() => {
		vi.useFakeTimers();
	});

	afterEach(() => {
		vi.useRealTimers();
		delete document.documentElement.dataset.holiday;
	});

	it('decorates and clears a page left open at midnight', () => {
		vi.setSystemTime(new Date(2030, 11, 22, 23, 59));
		startHoliday();
		expect(shown()).toBeUndefined();
		vi.advanceTimersByTime(2 * 60_000);
		expect(shown()).toBe('christmas');
		vi.advanceTimersByTime(new Date(2031, 0, 3, 23, 59).getTime() - Date.now());
		expect(shown()).toBe('christmas');
		vi.advanceTimersByTime(2 * 60_000);
		expect(shown()).toBeUndefined();
	});
});
