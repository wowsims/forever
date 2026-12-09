import { PseudoStat, Stat } from '@generated/proto/common';
import { Stats } from '@sim/proto/stats';
import { describe, expect, it } from 'vitest';

import { epWeightsWithoutExcluded } from './ep_math';

describe('epWeightsWithoutExcluded', () => {
	const newWeights = Stats.fromMap({ [Stat.StatStrength]: 10, [Stat.StatAgility]: 20 }, { [PseudoStat.PseudoStatMainHandDps]: 30 });
	const oldWeights = Stats.fromMap({ [Stat.StatStrength]: 1, [Stat.StatAgility]: 2 }, { [PseudoStat.PseudoStatMainHandDps]: 3 });

	it('takes the new value for a stat that is not excluded', () => {
		const merged = epWeightsWithoutExcluded(newWeights, oldWeights, { excludedStats: [], excludedPseudoStats: [] });

		expect(merged.getStat(Stat.StatStrength)).toBe(10);
		expect(merged.getPseudoStat(PseudoStat.PseudoStatMainHandDps)).toBe(30);
	});

	it('keeps the old value for an excluded stat and only that stat', () => {
		const merged = epWeightsWithoutExcluded(newWeights, oldWeights, { excludedStats: [Stat.StatStrength], excludedPseudoStats: [] });

		expect(merged.getStat(Stat.StatStrength)).toBe(1);
		expect(merged.getStat(Stat.StatAgility)).toBe(20);
	});

	it('keeps the old value for an excluded pseudo-stat and only that pseudo-stat', () => {
		const merged = epWeightsWithoutExcluded(newWeights, oldWeights, { excludedStats: [], excludedPseudoStats: [PseudoStat.PseudoStatMainHandDps] });

		expect(merged.getPseudoStat(PseudoStat.PseudoStatMainHandDps)).toBe(3);
		expect(merged.getStat(Stat.StatStrength)).toBe(10);
	});
});
