import { EpMetric } from '@generated/proto/api';
import { PseudoStat, Stat } from '@generated/proto/common';
import type { PrecisionSettings } from '@sim/settings/precision';
import { describe, expect, it } from 'vitest';

import { buildEpPlan, EP_METRICS, epReferenceChoices, epReferences, shownEpMetrics, weighableStats } from './ep_plan';

const ALL = { damage: true, healing: true, threat: true };
const DAMAGE = { damage: true, healing: false, threat: false };
const HEALING = { damage: false, healing: true, threat: false };

const HEALER = {
	epStats: [Stat.StatIntellect, Stat.StatHealingPower],
	epReferenceStat: Stat.StatHealingPower,
	dpsRefStat: Stat.StatSpellDamage,
};

const iterations: PrecisionSettings = { precisionMode: 'iterations', iterations: 4000, target: 0.02, maxIterationMultiplier: 4 };
const target: PrecisionSettings = { ...iterations, precisionMode: 'target' };

const metricsOf = (shown: typeof ALL, isHealingSpec = true) => shownEpMetrics(shown, isHealingSpec).map(({ metric }) => metric);

describe('EP_METRICS', () => {
	it('holds each metric at its own index', () => {
		expect(EP_METRICS.map(({ metric }) => metric)).toEqual([0, 1, 2, 3, 4, 5]);
	});
});

describe('shownEpMetrics', () => {
	it('weighs healing for a healing spec only', () => {
		expect(metricsOf(ALL)).toEqual(EP_METRICS.map(({ metric }) => metric));
		expect(metricsOf(ALL, false)).not.toContain(EpMetric.EpMetricHps);
		expect(metricsOf(HEALING, false)).toEqual([]);
	});
});

describe('epReferences', () => {
	it('takes the pick, then the spec’s reference for the group, then the default', () => {
		expect(epReferences(HEALER)).toEqual({ damage: Stat.StatSpellDamage, healing: Stat.StatHealingPower, mitigation: Stat.StatArmor });
		expect(epReferences({ ...HEALER, dpsRefStat: undefined, tankRefStat: Stat.StatStamina })).toMatchObject({
			damage: Stat.StatHealingPower,
			mitigation: Stat.StatStamina,
		});
		expect(epReferences(HEALER, { damage: Stat.StatIntellect, healing: Stat.StatIntellect, mitigation: Stat.StatStamina })).toEqual({
			damage: Stat.StatIntellect,
			healing: Stat.StatIntellect,
			mitigation: Stat.StatStamina,
		});
	});

	it('counts Strength, the stat numbered 0, as a pick', () => {
		expect(epReferences(HEALER, { damage: Stat.StatStrength }).damage).toBe(Stat.StatStrength);
	});
});

describe('weighableStats', () => {
	it('adds the references of the shown metrics only, and keeps the spec’s beside another pick', () => {
		const weighable = (shown: typeof ALL, picks = {}) => weighableStats(HEALER, shownEpMetrics(shown, true), epReferences(HEALER, picks));

		expect(weighable(HEALING)).toEqual(HEALER.epStats);
		expect(weighable(DAMAGE)).toEqual([...HEALER.epStats, Stat.StatSpellDamage]);
		expect(weighable(DAMAGE, { damage: Stat.StatSpirit })).toEqual([...HEALER.epStats, Stat.StatSpellDamage, Stat.StatSpirit]);
	});
});

describe('epReferenceChoices', () => {
	it('offers the spec’s stats and its reference for the group', () => {
		expect(epReferenceChoices(HEALER, 'damage')).toEqual([...HEALER.epStats, Stat.StatSpellDamage]);
		expect(epReferenceChoices(HEALER, 'healing')).toEqual(HEALER.epStats);
		expect(epReferenceChoices(HEALER, 'mitigation')).toEqual([...HEALER.epStats, Stat.StatArmor]);
	});
});

describe('buildEpPlan', () => {
	const planOf = (precision: PrecisionSettings, excluded = { excludedStats: [] as Stat[], excludedPseudoStats: [] as PseudoStat[] }) =>
		buildEpPlan({
			metrics: shownEpMetrics(ALL, true),
			references: { damage: Stat.StatSpellDamage, healing: Stat.StatHealingPower, mitigation: Stat.StatArmor },
			epStats: [Stat.StatIntellect, Stat.StatHealingPower, Stat.StatSpellDamage, Stat.StatArmor],
			epPseudoStats: [PseudoStat.PseudoStatSpellHitPercent, PseudoStat.PseudoStatSpellCritPercent],
			excluded,
			precision,
		});

	it('holds DPS, HPS and TPS to the target, each metric against its group’s reference', () => {
		const plan = planOf(target);

		expect(plan.target).toEqual({ epCi: 0.02, maxIterationMultiplier: 4 });
		expect(plan.metrics).toEqual([
			{ metric: EpMetric.EpMetricDps, reference: Stat.StatSpellDamage, targeted: true },
			{ metric: EpMetric.EpMetricHps, reference: Stat.StatHealingPower, targeted: true },
			{ metric: EpMetric.EpMetricTps, reference: Stat.StatSpellDamage, targeted: true },
			{ metric: EpMetric.EpMetricDtps, reference: Stat.StatArmor, targeted: false },
			{ metric: EpMetric.EpMetricTmi, reference: Stat.StatArmor, targeted: false },
			{ metric: EpMetric.EpMetricDeath, reference: Stat.StatArmor, targeted: false },
		]);
	});

	it('has no target and no targeted metric in iterations mode', () => {
		const plan = planOf(iterations);

		expect(plan.target).toBeUndefined();
		expect(plan.metrics.some(({ targeted }) => targeted)).toBe(false);
	});

	it('leaves the excluded stats out but for the metrics’ references', () => {
		const plan = planOf(target, {
			excludedStats: [Stat.StatIntellect, Stat.StatHealingPower, Stat.StatSpellDamage, Stat.StatArmor],
			excludedPseudoStats: [PseudoStat.PseudoStatSpellCritPercent],
		});

		expect(plan.stats).toEqual([Stat.StatHealingPower, Stat.StatSpellDamage, Stat.StatArmor]);
		expect(plan.pseudoStats).toEqual([PseudoStat.PseudoStatSpellHitPercent]);
	});
});
