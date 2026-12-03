import { Stat } from '@generated/proto/common';
import { SavedStatWeightSettings } from '@generated/proto/ui';
import { describe, expect, it } from 'vitest';

import type { Player } from '../player/player';
import { UnitStat } from '../proto/stats';
import { createSimStore } from '../state/sim_store';
import { STAT_WEIGHTS_PRECISION_DEFAULTS, StatWeightActionSettings } from './stat_weight_settings';

const KEY = 'stat-weight-settings-test';

const settingsOn = (storage: Map<string, string>) => {
	const player = {
		storeKey: 0,
		sim: {
			store: createSimStore(),
			env: { storage: { getItem: (key: string) => storage.get(key) ?? null, setItem: (key: string, value: string) => storage.set(key, value) } },
		},
	} as unknown as Player<any>;
	return new StatWeightActionSettings(player, KEY);
};

describe('StatWeightActionSettings precision', () => {
	it('starts on Target ± with the default target and no multiplier cap', () => {
		expect(settingsOn(new Map()).precision).toEqual({ precisionMode: 'target', iterations: 0, target: 0.1, maxIterationMultiplier: 0 });
	});

	it('loads back what it stored, next to the excluded stats', () => {
		const storage = new Map<string, string>();
		const saved = settingsOn(storage);
		saved.setStatExcluded(UnitStat.fromStat(Stat.StatStrength), true);
		saved.setPrecision({ precisionMode: 'target', iterations: 4000, target: 0.005, maxIterationMultiplier: 4 });

		const loaded = settingsOn(storage);
		loaded.load();

		expect(loaded.precision).toEqual({ precisionMode: 'target', iterations: 4000, target: 0.005, maxIterationMultiplier: 4 });
		expect(loaded.excludedStats).toEqual([Stat.StatStrength]);
	});

	it('reads unset precision fields as the defaults', () => {
		const storage = new Map([[KEY, SavedStatWeightSettings.toJsonString(SavedStatWeightSettings.create({ excludedStats: [Stat.StatAgility] }))]]);
		const loaded = settingsOn(storage);
		loaded.load();

		expect(loaded.precision).toEqual({ precisionMode: 'target', iterations: 0, target: 0.1, maxIterationMultiplier: 0 });
		expect(loaded.excludedStats).toEqual([Stat.StatAgility]);
	});

	it('loads a cleared multiplier back as no cap', () => {
		const storage = new Map<string, string>();
		const saved = settingsOn(storage);
		saved.setPrecision({ precisionMode: 'target', maxIterationMultiplier: 4 });
		saved.setPrecision({ maxIterationMultiplier: 0 });

		const loaded = settingsOn(storage);
		loaded.load();

		expect(loaded.precision.maxIterationMultiplier).toBe(0);
	});

	it('reads a stored mode name the proto does not list as the default mode, and keeps the other fields', () => {
		const stored = JSON.stringify({
			excludedStats: ['StatAgility'],
			precisionMode: 'target',
			iterations: 4000,
			targetCi: 0.005,
			maxIterationMultiplier: 4,
		});
		const loaded = settingsOn(new Map([[KEY, stored]]));
		loaded.load();

		expect(loaded.precision).toEqual({ precisionMode: 'target', iterations: 4000, target: 0.005, maxIterationMultiplier: 4 });
		expect(loaded.excludedStats).toEqual([Stat.StatAgility]);
	});

	it('does not rewrite storage for a patch that changes nothing', () => {
		const storage = new Map<string, string>();
		const settings = settingsOn(storage);
		settings.setPrecision({ target: STAT_WEIGHTS_PRECISION_DEFAULTS.target });

		expect(storage.has(KEY)).toBe(false);
	});
});
