import { PseudoStat, Stat } from '@generated/proto/common';
import { SavedStatWeightSettings } from '@generated/proto/ui';
import { describe, expect, it } from 'vitest';

import type { Player } from '../player/player';
import { UnitStat } from '../proto/stats';
import { createSimStore } from '../state/sim_store';
import { STAT_WEIGHTS_PRECISION_DEFAULTS, StatWeightActionSettings } from './stat_weight_settings';

const KEY = 'stat-weight-settings-test';

// The settings of a spec weighing epStats, which by default weighs Spirit.
const settingsOn = (storage: Map<string, string>, epStats: Stat[] = [Stat.StatSpirit]) => {
	const player = {
		storeKey: 0,
		sim: {
			store: createSimStore(),
			env: { storage: { getItem: (key: string) => storage.get(key) ?? null, setItem: (key: string, value: string) => storage.set(key, value) } },
		},
	} as unknown as Player<any>;
	return new StatWeightActionSettings(player, KEY, epStats);
};

describe('StatWeightActionSettings precision', () => {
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

	it('starts with the weapon skill rows excluded, keeps a stored choice to include one, and excludes them again on defaults', () => {
		const weaponSkills = [PseudoStat.PseudoStatMainHandWeaponSkill, PseudoStat.PseudoStatOffHandWeaponSkill];
		const storage = new Map<string, string>();
		const saved = settingsOn(storage);
		expect(saved.excludedPseudoStats).toEqual(weaponSkills);

		saved.setStatExcluded(UnitStat.fromPseudoStat(PseudoStat.PseudoStatMainHandWeaponSkill), false);
		const loaded = settingsOn(storage);
		loaded.load();
		expect(loaded.excludedPseudoStats).toEqual([PseudoStat.PseudoStatOffHandWeaponSkill]);

		loaded.applyDefaults();
		expect(loaded.excludedPseudoStats).toEqual(weaponSkills);
	});

	it('starts with Spirit excluded where the spec does not weigh it, and excludes it again on defaults', () => {
		expect(settingsOn(new Map()).excludedStats).toEqual([]);

		const settings = settingsOn(new Map(), [Stat.StatStrength]);
		expect(settings.excludedStats).toEqual([Stat.StatSpirit]);
		settings.setStatExcluded(UnitStat.fromStat(Stat.StatSpirit), false);
		expect(settings.excludedStats).toEqual([]);
		settings.applyDefaults();
		expect(settings.excludedStats).toEqual([Stat.StatSpirit]);
	});

	it('adds the default exclusions once to settings saved before them, and keeps a later choice to include one', () => {
		const old = SavedStatWeightSettings.create({ excludedStats: [Stat.StatAgility], excludedPseudoStats: [PseudoStat.PseudoStatOffHandWeaponSkill] });
		const storage = new Map([[KEY, SavedStatWeightSettings.toJsonString(old)]]);
		const loaded = settingsOn(storage, [Stat.StatStrength]);
		loaded.load();
		expect(loaded.excludedStats).toEqual([Stat.StatAgility, Stat.StatSpirit]);
		expect(loaded.excludedPseudoStats).toEqual([PseudoStat.PseudoStatOffHandWeaponSkill, PseudoStat.PseudoStatMainHandWeaponSkill]);

		loaded.setStatExcluded(UnitStat.fromStat(Stat.StatSpirit), false);
		const reloaded = settingsOn(storage, [Stat.StatStrength]);
		reloaded.load();
		expect(reloaded.excludedStats).toEqual([Stat.StatAgility]);
	});

	it('does not rewrite storage for a patch that changes nothing', () => {
		const storage = new Map<string, string>();
		const settings = settingsOn(storage);
		settings.setPrecision({ target: STAT_WEIGHTS_PRECISION_DEFAULTS.target });

		expect(storage.has(KEY)).toBe(false);
	});
});
