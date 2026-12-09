import { PseudoStat, Stat } from '@generated/proto/common';
import { type EpReferencePick, EpReferencePicks, type IndividualSimSettings, SavedStatWeightSettings } from '@generated/proto/ui';

import { CURRENT_API_VERSION } from '../constants/other';
import type { Player } from '../player/player';
import { UnitStat } from '../proto/stats';
import type { Env } from '../state/env';
import { patchKeyed, seedKeyed, SimStore, StatWeightsSlice } from '../state/sim_store';
import { subscribeStatWeightsChange } from '../state/subscriptions';
import { isUnchangedPatch } from '../utils/collections';
import { precisionFromProto, type PrecisionSettings, precisionToProto } from './precision';

export const STAT_WEIGHTS_PRECISION_DEFAULTS: PrecisionSettings = { precisionMode: 'target', iterations: 0, target: 0.1, maxIterationMultiplier: 0 };

export type EpReferenceGroup = keyof EpReferencePicks;

/** The picked reference stat of each group. A group with no pick takes the spec's. */
export type EpReferenceStats = Record<EpReferenceGroup, Stat | undefined>;

export const EP_REFERENCE_FIELDS = { damage: 'dpsRefStat', healing: 'healRefStat', mitigation: 'tankRefStat' } as const satisfies Record<
	EpReferenceGroup,
	string
>;

const EP_REFERENCE_GROUPS = Object.keys(EP_REFERENCE_FIELDS) as EpReferenceGroup[];

export const epReferencePicks = (player: Player<any>): EpReferenceStats => ({
	damage: player.getRefStat(EP_REFERENCE_FIELDS.damage),
	healing: player.getRefStat(EP_REFERENCE_FIELDS.healing),
	mitigation: player.getRefStat(EP_REFERENCE_FIELDS.mitigation),
});

export const epReferencePicksToProto = (player: Player<any>): EpReferencePicks => {
	const pickOf = (stat: Stat | undefined): EpReferencePick | undefined => (stat === undefined ? undefined : { stat });
	const { damage, healing, mitigation } = epReferencePicks(player);
	return EpReferencePicks.create({ damage: pickOf(damage), healing: pickOf(healing), mitigation: pickOf(mitigation) });
};

/** Settings without epReferences hold the picks in the three older fields, where 0 is no pick. */
export const loadEpReferencePicks = (player: Player<any>, settings: IndividualSimSettings) => {
	for (const group of EP_REFERENCE_GROUPS) {
		const field = EP_REFERENCE_FIELDS[group];
		player.setRefStat(field, settings.epReferences ? settings.epReferences[group]?.stat : settings[field] || undefined);
	}
};

// Stat-weight modal settings. Values live in the sim store
// (`statWeights[player.storeKey]`) with a version counter. The class persists itself to
// localStorage on every change.
export class StatWeightActionSettings {
	private readonly storageKey: string;
	private readonly env: Env;
	readonly store: SimStore;
	readonly storeKey: number;

	constructor(player: Player<any>, storageKey: string) {
		this.storageKey = storageKey;
		this.env = player.sim.env;
		this.store = player.sim.store;
		this.storeKey = player.storeKey;

		seedKeyed(this.store, 'statWeights', this.storeKey, {
			excludedStats: [],
			excludedPseudoStats: [],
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
		this.write({ excludedStats: [], excludedPseudoStats: [], ...STAT_WEIGHTS_PRECISION_DEFAULTS });
	}

	load() {
		const storageValue = this.env.storage.getItem(this.storageKey);
		if (storageValue) {
			const settingsProto = SavedStatWeightSettings.fromJsonString(storageValue, { ignoreUnknownFields: true });
			this.write({
				excludedStats: settingsProto.excludedStats || [],
				excludedPseudoStats: settingsProto.excludedPseudoStats || [],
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
