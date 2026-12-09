import { StatWeightsResult } from '@generated/proto/api';
import { Class, PseudoStat, Stat } from '@generated/proto/common';
import i18n from '@i18n/config';
import * as Mechanics from '@sim/constants/mechanics';
import type { Player } from '@sim/player/player';
import { Stats, UnitStat } from '@sim/proto/stats';
import type { StatWeightActionSettings } from '@sim/settings/stat_weight_settings';
import { unitStatIndex } from '@testing/storybook/fixtures/stat-weights';
import { render } from '@testing-library/react';
import { Table } from '@ui-kit/Table';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { StatWeightRow } from './StatWeightRow';

const AGILITY = UnitStat.fromStat(Stat.StatAgility);

const player = { playerClass: { classID: Class.ClassWarrior }, getClass: () => Class.ClassWarrior } as unknown as Player<any>;

const helpText = (stat: UnitStat, result: StatWeightsResult | null) => {
	const view = render(
		<Table>
			<tbody>
				<StatWeightRow
					stat={stat}
					metrics={[]}
					result={result}
					epRatios={[1, 0, 0, 0, 0, 0]}
					combinedEp={null}
					epWeights={new Stats()}
					settings={{} as StatWeightActionSettings}
					player={player}
					lockedReason={() => undefined}
					isExcluded={() => false}
					includable
					showThreatMetrics={false}
				/>
			</tbody>
		</Table>,
	);
	const text = view.queryByRole('button')?.getAttribute('aria-label');
	view.unmount();
	return text;
};

const helpTextAfter = (stat: UnitStat, stepBelow: number, stepAbove: number) =>
	helpText(stat, StatWeightsResult.create({ stats: [{ unitStat: unitStatIndex(stat), stepBelow, stepAbove }] }));

describe('StatWeightRow with the locale loaded', () => {
	beforeAll(() => {
		i18n.addResourceBundle('en', 'translation', english, true, true);
	});
	afterAll(() => {
		i18n.removeResourceBundle('en', 'translation');
	});

	it('has no help icon before a run, nor for a stat the run did not weigh', () => {
		expect(helpText(AGILITY, null)).toBeUndefined();
		expect(helpText(AGILITY, StatWeightsResult.create())).toBeUndefined();
	});

	it('gives only the step the sim moved the stat, in percent for a percent stat', () => {
		const crit = Mechanics.CRIT_RATING_PER_CRIT_PERCENT;
		const hit = Mechanics.HIT_RATING_PER_HIT_PERCENT;
		expect(helpTextAfter(UnitStat.fromStat(Stat.StatCritRating), -crit, crit)).toBe('Simulated step: ±1%');
		expect(helpTextAfter(UnitStat.fromStat(Stat.StatHitRating), 0, hit)).toBe('Simulated step: +1%');
		expect(helpTextAfter(UnitStat.fromPseudoStat(PseudoStat.PseudoStatRangedCritPercent), -1, 1)).toBe('Simulated step: ±1%');
		expect(helpTextAfter(UnitStat.fromPseudoStat(PseudoStat.PseudoStatSchoolHitPercentFire), -1, 1)).toBe('Simulated step: ±1%');
		expect(helpTextAfter(AGILITY, -10, 10)).toBe('Simulated step: ±10');
		expect(helpTextAfter(UnitStat.fromPseudoStat(PseudoStat.PseudoStatMainHandDps), -5, 5)).toBe('Simulated step: ±5');
		expect(helpTextAfter(UnitStat.fromStat(Stat.StatArmorPenetration), -100, 100)).toBe('Simulated step: ±100');
	});
});
