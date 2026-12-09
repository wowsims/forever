import { PseudoStat, Stat } from '@generated/proto/common';
import { Stats } from '@sim/proto/stats';

export type ExcludedStats = {
	excludedStats: Stat[];
	excludedPseudoStats: PseudoStat[];
};

export const epWeightsWithoutExcluded = (newWeights: Stats, oldWeights: Stats, { excludedStats, excludedPseudoStats }: ExcludedStats): Stats => {
	let merged = newWeights;
	for (const stat of excludedStats) {
		merged = merged.withStat(stat, oldWeights.getStat(stat));
	}
	for (const pseudoStat of excludedPseudoStats) {
		merged = merged.withPseudoStat(pseudoStat, oldWeights.getPseudoStat(pseudoStat));
	}
	return merged;
};
