import { AreaType, CreatureFamily, MobType, PseudoStat, Stat, Target } from '@generated/proto/common';
import { UIItem } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { Stats } from '@sim/proto/stats';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import english from '../../../../assets/locales/en/translation.json';
import { familyState, itemVersusChips, mobTypeState, namesVersus, versusUnitStatLines } from './versus_state';

// VersusChips.test.tsx covers the on, partial and off states through the rendered chips. These cases are the ones a
// chip cannot show.
const target = (mobType: MobType, creatureFamily = CreatureFamily.CreatureFamilyUnknown) => Target.create({ mobType, creatureFamily });

describe('mobTypeState', () => {
	it('never matches a target of unknown mob type', () => {
		expect(mobTypeState(MobType.MobTypeUnknown, [target(MobType.MobTypeUnknown)])).toEqual({ state: 'off', matched: 0, total: 1 });
	});

	it("counts a target of a family and no mob type of its own as the family's mob type", () => {
		const targets = [
			target(MobType.MobTypeUnknown, CreatureFamily.CreatureFamilyFireElemental),
			target(MobType.MobTypeUnknown, CreatureFamily.CreatureFamilyAquatic),
		];

		expect(mobTypeState(MobType.MobTypeElemental, targets)).toEqual({ state: 'partial', matched: 1, total: 2 });
	});

	it("counts a target of its own mob type as that type alone, whatever its family's", () => {
		expect(mobTypeState(MobType.MobTypeHumanoid, [target(MobType.MobTypeUndead, CreatureFamily.CreatureFamilyTroll)])).toEqual({
			state: 'off',
			matched: 0,
			total: 1,
		});
	});
});

describe('familyState', () => {
	it('never matches a target with no family', () => {
		expect(familyState(CreatureFamily.CreatureFamilyUnknown, [target(MobType.MobTypeBeast)])).toEqual({ state: 'off', matched: 0, total: 1 });
	});
});

describe('namesVersus', () => {
	it('names versus for an item that names only an area', () => {
		const item = UIItem.create({ areaTypes: [AreaType.AreaTypeSnowy] });

		expect(namesVersus(item)).toBe(true);
		expect(itemVersusChips(item, [], [AreaType.AreaTypeSnowy])).toEqual([
			{ kind: 'area', value: AreaType.AreaTypeSnowy, state: 'on', matched: 1, total: 1 },
		]);
	});
});

// The test setup loads no locale, so the English strings are added to show the stat names. VersusChips.test.tsx shows a
// percent equal on all three channels as one Crit.
describe('versusUnitStatLines', () => {
	beforeAll(() => i18n.addResourceBundle('en', 'translation', english, true, true));
	afterAll(() => i18n.removeResourceBundle('en', 'translation'));
	const percents = (values: Partial<Record<PseudoStat, number>>) => Stats.fromMap({}, values).toProto();

	it('leaves out a ranged percent equal to the melee one, which holds the melee share', () => {
		const hit = percents({ [PseudoStat.PseudoStatMeleeHitPercent]: 2, [PseudoStat.PseudoStatRangedHitPercent]: 2 });
		expect(versusUnitStatLines(hit)).toEqual(['+2% Melee Hit']);
	});

	it('writes the stats before the percents, and reads arrays cut short and an unset message', () => {
		expect(versusUnitStatLines({ stats: [0, 0, 0, 0, 0], pseudoStats: [0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 3], apiVersion: 0 })).toEqual([
			'+3% Spell Crit',
		]);
		expect(versusUnitStatLines(Stats.fromMap({ [Stat.StatStamina]: 10 }, { [PseudoStat.PseudoStatDodgePercent]: 1 }).toProto())).toEqual([
			'+10 Stamina',
			'+1% Dodge',
		]);
		expect(versusUnitStatLines(undefined)).toEqual([]);
	});
});
