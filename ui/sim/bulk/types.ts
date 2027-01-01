import type { BulkMetricResult, DistributionMetrics, PrecisionMetric, ScoreWeights } from '@generated/proto/api';
import type { APLRotation } from '@generated/proto/apl';
import type { Encounter, HealingModel, UnitStats } from '@generated/proto/common';
import type { SavedSettings } from '@generated/proto/ui';

import type { EquippedItem } from '../proto/equipped_item';
import { Gear } from '../proto/gear';
import type { Stats } from '../proto/stats';

export const WEB_ITERATIONS_LIMIT = 10_000_000;
export const NATIVE_ITERATIONS_LIMIT = 100_000_000;

export const WEB_COMBINATIONS_LIMIT = 50_000;
export const NATIVE_COMBINATIONS_LIMIT = 1_000_000;

/** The narrow step while candidates outside the shown rows run, then the sort step. */
export type BulkRankingStepName = 'narrow' | 'sort';

export interface TopGearResult {
	gear: Gear;
	dpsMetrics: DistributionMetrics;
	pairedErrorToBaseline?: number;
	/** On a Score, the ± in percent its Target ± asks of the row, wider by the noise of its deaths. */
	scoreTargetErrorPct?: number;
	/** The mean paired difference to the baseline in the ranked metric over the iterations `pairedErrorToBaseline` pairs. */
	pairedDiffToBaseline?: number;
	tieGroup?: number;
	/** Every metric but the ranked one, at the ± the row's iterations give it. */
	otherMetrics?: BulkMetricResult[];
}

/** A gear set and the talents, rotation and settings it ran with. Only rows from the reference request carry the paired error and tie group. */
export interface BulkRankedResult extends TopGearResult {
	talents: BulkTalentSetup;
	rotation: BulkRotationSetup;
	/** Null on Gear-mode rows and on the current gear's reference row. */
	gearSetup: BulkGearSetup | null;
	/** Null on Gear-mode rows. */
	settings: BulkPlayerSettingsSetup | null;
}

export interface BulkPickerEntry {
	/** Index into the batch's item array, or -1/-2 for the two equipped slots this group covers. */
	index: number;
	item: EquippedItem;
}

/** What a run that ranked on a Score weighed, and how precisely it ran. */
export interface BulkScoreRun {
	weights: ScoreWeights;
	/** The Target ± in percent every row ran to, or 0 on a run whose rows did not: one with a count, and Drops, whose clear rows stop early. */
	targetErrorPct: number;
}

export interface BulkResults {
	/** The metric the requests ranked on (`BulkSimOverrides.rankingMetric`), which every row's `dpsMetrics` measure. */
	metric: PrecisionMetric;
	/** Set on a run that ranked on a Score alone. */
	score?: BulkScoreRun;
	chains: BulkRankedResult[][];
	/** The row every gain is measured against: the current gear's, or the best row when the batch did not sim the current setup. */
	originalGearResults: BulkRankedResult;
	/** False when the reference is the best row. */
	referenceIsCurrent: boolean;
	/** The gear worn when the batch ran, which the rows list their item changes against. */
	currentGear: Gear;
	/** Frozen at run end: the tie brackets were built with it, so the per-row margins have to agree. */
	iterations: number;
}

export interface BulkTalentSetup {
	/** Empty for the current talents, which the views label themselves. */
	name: string;
	talentsString: string;
	isCurrent: boolean;
}

export interface BulkGearSetup {
	/** Empty for the current gear, which the views label themselves. */
	gearSet: string;
	gear: Gear;
	/** Set on a setup a request sends without its ring enchants: the gear it holds, which its result rows carry. */
	ownGear?: Gear;
	/** The gear set's own gear, before the enchant presets' enchants. */
	gearSetGear?: Gear;
	bonusStats: Stats;
	/** The name the user gave the Builds bundle that sends it. It is absent when that bundle has none. */
	bundle?: string;
}

export interface BulkRotationSetup {
	/** Empty for the current rotation, which the views label themselves. */
	name: string;
	isCurrent: boolean;
	/** As picked, before a Simple or Auto rotation is resolved for a gear set and talents. */
	rotation: APLRotation;
}

export interface BulkEncounterSetup {
	/** Empty for the current encounter, which the views label themselves. */
	name: string;
	isCurrent: boolean;
	encounter: Encounter;
	/** The healing model a tank's preset or saved encounter holds. It is absent on the current encounter and for a spec that is not a tank. */
	healingModel?: HealingModel;
}

export interface BulkPlayerSettingsSetup {
	/** Empty for the current settings, which the views label themselves. */
	name: string;
	isCurrent: boolean;
	/** Null for the current settings, which send none. */
	settings: SavedSettings | null;
}

export interface BulkBuildOverride {
	talentsString: string;
	rotation: APLRotation;
	bonusStats: UnitStats;
}

export interface BulkSimOverrides {
	encounter?: Encounter;
	/** The healing model the player sims with, over the one of the settings the request runs under. It is absent to keep that one. */
	healingModel?: HealingModel;
	/** The settings the request runs under: the live ones with the bundle's picked groups laid over them. It is absent for the current settings. */
	settings?: SavedSettings;
	build?: BulkBuildOverride;
	/** The gear the request sims as its baseline in place of the live gear. It is absent in Gear mode and on a Builds batch's reference request. */
	baselineGear?: Gear;
	/** Sent in place of the generated ones, their ring enchants stripped without Enchanting. A candidate that repeats the baseline is dropped. */
	candidates?: readonly Gear[];
	/**
	 * How many results the sim ranks and returns. It is 5 when absent, and 0 ranks every candidate.
	 * A cap that covers every candidate skips culling.
	 */
	topResults?: number;
	/** Ranks every candidate against the baseline alone and returns every one, each at its own count. `topResults` goes unread. */
	rankToBaseline?: boolean;
	/** The Target ± in percent the request runs to, whatever Simulate's precision mode and target. */
	targetErrorPct?: number;
	/** The metric the candidates rank on. It is DPS when absent. */
	rankingMetric?: PrecisionMetric;
	/** The weights of the Score, with it as the ranking metric. */
	scoreWeights?: ScoreWeights;
}

export interface BulkEncounterResults {
	/** Empty for the current encounter, which the views label themselves. */
	name: string;
	isCurrent: boolean;
	/** Seconds. */
	duration: number;
	durationVariation: number | null;
	results: BulkResults;
}

/** One Drops source card's upgrades simmed together as one gear set, in a request of its own. */
export interface BulkDropsCombined {
	/** The items the set wears, best gain first. */
	itemIds: readonly number[];
	/** The card's upgrades a slot or Unique-Equipped conflict kept out of the set. */
	leftOutIds: readonly number[];
	/** The set's paired difference in the ranked metric to that request's own baseline. */
	gain: number;
	/** The gain's 95% confidence margin from its paired error, or 0 on a row the sim could not pair. */
	margin: number;
	/** That baseline's average of the ranked metric. */
	baselineAvg: number;
}
