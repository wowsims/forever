import { PseudoStat, Stat } from '@generated/proto/common';
import { SavedStatWeightSettings } from '@generated/proto/ui';

import { CURRENT_API_VERSION } from '../constants/other';
import type { Player } from '../player/player';
import { MELEE_HANDS } from '../player/weapon_skill_groups';
import { UnitStat } from '../proto/stats';
import type { Env } from '../state/env';
import { patchKeyed, seedKeyed, SimStore, StatWeightsSlice } from '../state/sim_store';
import { subscribeStatWeightsChange } from '../state/subscriptions';
import { distinct, isUnchangedPatch } from '../utils/collections';
import { precisionFromProto, type PrecisionSettings, precisionToProto } from './precision';

export const STAT_WEIGHTS_PRECISION_DEFAULTS: PrecisionSettings = { precisionMode: 'target', iterations: 0, target: 0.1, maxIterationMultiplier: 0 };

// The stats the EP dialog shows a row for in every spec, beside the spec's own: Spirit, for its health regen.
export const EXTRA_EP_STATS: ReadonlyArray<Stat> = [Stat.StatSpirit];

// Raised when the default exclusions change, so settings saved before gain the new ones once.
const DEFAULT_EXCLUSIONS_VERSION = 1;

// Stat-weight modal settings. Values live in the sim store
// (`statWeights[player.storeKey]`) with a version counter. The class persists itself to
// localStorage on every change.
export class StatWeightActionSettings {
	private readonly storageKey: string;
	private readonly env: Env;
	readonly store: SimStore;
	readonly storeKey: number;
	// The rows left out until checked: an extra EP stat the spec does not weigh, and the weapon skill rows, as in
	// Target ± mode each costs more iterations than any other row.
	private readonly defaultExcludedStats: Stat[];
	private readonly defaultExcludedPseudoStats: PseudoStat[] = MELEE_HANDS.map(hand => hand.weaponSkill);

	constructor(player: Player<any>, storageKey: string, epStats: Stat[]) {
		this.storageKey = storageKey;
		this.env = player.sim.env;
		this.store = player.sim.store;
		this.storeKey = player.storeKey;
		this.defaultExcludedStats = EXTRA_EP_STATS.filter(stat => !epStats.includes(stat));

		seedKeyed(this.store, 'statWeights', this.storeKey, {
			excludedStats: this.defaultExcludedStats.slice(),
			excludedPseudoStats: this.defaultExcludedPseudoStats.slice(),
			...STAT_WEIGHTS_PRECISION_DEFAULTS,
			v: { settings: 0 },
		});
		subscribeStatWeightsChange(this)(() => {
			this.env.storage.setItem(this.storageKey, SavedStatWeightSettings.toJsonString(this.toProto()));
		});
	}

	private get slice(): StatWeightsSlice {
		return this.store.getState().statWeights[this.storeKey];
	}

	// One store write per logical change.
	private write(patch: Partial<Omit<StatWeightsSlice, 'v'>>) {
		patchKeyed(this.store, 'statWeights', this.storeKey, patch, ['settings']);
	}

	get excludedStats(): Stat[] {
		return this.slice.excludedStats.slice();
	}

	get excludedPseudoStats(): PseudoStat[] {
		return this.slice.excludedPseudoStats.slice();
	}

	get precision(): PrecisionSettings {
		const { precisionMode, iterations, target, maxIterationMultiplier } = this.slice;
		return { precisionMode, iterations, target, maxIterationMultiplier };
	}

	setPrecision(patch: Partial<PrecisionSettings>) {
		if (!isUnchangedPatch(this.precision, patch)) this.write(patch);
	}

	applyDefaults() {
		this.write({
			excludedStats: this.defaultExcludedStats.slice(),
			excludedPseudoStats: this.defaultExcludedPseudoStats.slice(),
			...STAT_WEIGHTS_PRECISION_DEFAULTS,
		});
	}

	load() {
		const storageValue = this.env.storage.getItem(this.storageKey);
		if (storageValue) {
			const settingsProto = SavedStatWeightSettings.fromJsonString(storageValue, { ignoreUnknownFields: true });
			const behind = settingsProto.defaultExclusionsVersion < DEFAULT_EXCLUSIONS_VERSION;
			const excludedStats = settingsProto.excludedStats || [];
			const excludedPseudoStats = settingsProto.excludedPseudoStats || [];
			this.write({
				excludedStats: behind ? distinct([...excludedStats, ...this.defaultExcludedStats]) : excludedStats,
				excludedPseudoStats: behind ? distinct([...excludedPseudoStats, ...this.defaultExcludedPseudoStats]) : excludedPseudoStats,
				...precisionFromProto(settingsProto, STAT_WEIGHTS_PRECISION_DEFAULTS),
			});
		}
	}

	toProto(): SavedStatWeightSettings {
		return SavedStatWeightSettings.create({
			apiVersion: CURRENT_API_VERSION,
			excludedStats: this.excludedStats,
			excludedPseudoStats: this.excludedPseudoStats,
			...precisionToProto(this.precision),
			defaultExclusionsVersion: DEFAULT_EXCLUSIONS_VERSION,
		});
	}

	/**
	 * Check if a stat should be excluded from weight calculation.
	 * @param stat
	 * @returns true if stat should be excluded.
	 */
	isStatExcludedFromCalc(stat: Stat): boolean {
		return !!this.excludedStats.includes(stat);
	}

	/**
	 * Check if a pseudostat should be excluded from weight calculation.
	 * @param pseudoStat
	 * @returns true if pseudostat should be excluded.
	 */
	isPseudoStatExcludedFromCalc(pseudoStat: PseudoStat): boolean {
		return !!this.excludedPseudoStats.includes(pseudoStat);
	}

	/**
	 * Check if a unitstat should be excluded from weight calculation.
	 * @param unitstat
	 * @returns true if unitstat should be excluded.
	 */
	isUnitStatExcludedFromCalc(unitstat: UnitStat): boolean {
		return unitstat.isStat() ? this.isStatExcludedFromCalc(unitstat.getStat()) : this.isPseudoStatExcludedFromCalc(unitstat.getPseudoStat());
	}

	/**
	 * Set whether a stat should be excluded from calculation.
	 * @param stat
	 * @param exclude
	 */
	setStatExcluded(stat: UnitStat, exclude: boolean) {
		const updateStatEntry = <T extends Stat | PseudoStat>(s: T, target: T[]) => {
			const currentIdx = target.indexOf(s);
			if (exclude) {
				if (currentIdx === -1) target.push(s);
			} else if (currentIdx !== -1) {
				target.splice(currentIdx, 1);
			}
			return target;
		};
		if (stat.isStat()) {
			this.write({ excludedStats: updateStatEntry(stat.getStat(), this.excludedStats) });
		} else {
			this.write({ excludedPseudoStats: updateStatEntry(stat.getPseudoStat(), this.excludedPseudoStats) });
		}
	}
}
