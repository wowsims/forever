import { savedGroupStorageKey } from '@features/settings/model/settings_groups';
import { Race } from '@generated/proto/common';
import { SimHostProvider } from '@sim/context/SimHostContext';
import { fakeHost } from '@testing/sim/fake_host';
import { renderHook } from '@testing-library/react';
import type { ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useSavedGroup } from './useSavedSettings';

vi.mock('@sim/state/subscriptions', async () => (await import('@testing/sim/subscriptions')).mockSubscriptions());

let key = '';
let prefix = '';

const host = () => fakeHost({ getSavedSettingsStorageKey: () => key, getStorageKey: (keyPart: string) => `${prefix}${keyPart}` });
const store = (storageKey: string, entries: Record<string, unknown>) => window.localStorage.setItem(storageKey, JSON.stringify(entries));

const load = <T,>(hook: () => T) =>
	renderHook(hook, {
		wrapper: ({ children }: { children: ReactNode }) => <SimHostProvider host={host()}>{children}</SimHostProvider>,
	}).result.current;

beforeEach(() => {
	// A fresh key per test: `useTypedLocalStorage` caches the raw string per key across a file.
	key = `tbc-test-savedSettings-${Math.random()}`;
	prefix = `tbc-test-${Math.random()}-`;
});

describe('useSavedGroup', () => {
	it("reads its own group's entries", () => {
		store(savedGroupStorageKey(host(), 'character'), { Orc: { race: 'RaceOrc' } });
		store(savedGroupStorageKey(host(), 'buffs'), { Raid: { raidBuffs: { arcaneIntellect: true } } });
		store(key, { Whole: { race: 'RaceTroll' } });

		const { entries } = load(() => useSavedGroup('character'));
		expect(entries.map(entry => entry.name)).toEqual(['Orc']);
		expect(entries[0].data.race).toBe(Race.RaceOrc);
	});

	it("leaves out another group's fields that an entry holds", () => {
		store(savedGroupStorageKey(host(), 'buffs'), { Raid: { race: 'RaceOrc', raidBuffs: { arcaneIntellect: true } } });

		const [{ data }] = load(() => useSavedGroup('buffs')).entries;
		expect(data.raidBuffs?.arcaneIntellect).toBe(true);
		expect(data.race).toBe(Race.RaceUnknown);
	});
});
