import { PseudoStat, Stat } from '@generated/proto/common';
import {
	CRIT_RATING_PER_CRIT_PERCENT,
	DODGE_RATING_PER_DODGE_PERCENT,
	EXPERTISE_RATING_PER_EXPERTISE_PERCENT,
	HASTE_RATING_PER_HASTE_PERCENT,
	HIT_RATING_PER_HIT_PERCENT,
} from '@sim/constants/mechanics';
import { Stats } from '@sim/proto/stats';

// The raw score adds 0.0303848 times DTPS reduction and 25.4540 times TMI reduction to DPS.
// The calculator normalizes DPS to Strength and DTPS/TMI to Armor. These ratios convert those EPs
// back to score units using the reference slopes from the four-race sweep.
export const BearEpRatios = [0.4593469511, 0, 0, 0.0040125963, 0.1950737265, 0];

// Both blends use one Agility as the reference. The 2.5-second Bear swing converts DPS to flat weapon damage EP (EV-0317).
export const DefensiveEp = Stats.fromMap(
	{
		[Stat.StatStrength]: 0.57451275,
		[Stat.StatAgility]: 1,
		[Stat.StatStamina]: 2.32643926,
		[Stat.StatAttackPower]: 0.26515973,
		[Stat.StatFeralAttackPower]: 0.26515973,
		[Stat.StatHitRating]: 10.33269649 / HIT_RATING_PER_HIT_PERCENT,
		[Stat.StatCritRating]: 6.75505786 / CRIT_RATING_PER_CRIT_PERCENT,
		[Stat.StatHasteRating]: 2.92435161 / HASTE_RATING_PER_HASTE_PERCENT,
		[Stat.StatExpertiseRating]: 17.69807416 / EXPERTISE_RATING_PER_EXPERTISE_PERCENT,
		[Stat.StatArmorPenetration]: 0.09411837,
		[Stat.StatSpellPiercing]: 0.06078075,
		[Stat.StatDefenseRating]: 2.05738229,
		[Stat.StatDodgeRating]: 11.00060671 / DODGE_RATING_PER_DODGE_PERCENT,
		[Stat.StatArmor]: 0.17860492,
		[Stat.StatBonusArmor]: 0.17860492,
		[Stat.StatArmorNoMods]: 0.03882716,
		[Stat.StatHealth]: 0.11845613,
		[Stat.StatHP5]: 0.49987924,
		[Stat.StatFireResistance]: 2.15979655,
		[Stat.StatShadowResistance]: 0.1881813,
	},
	{
		[PseudoStat.PseudoStatMainHandDps]: 3.71223626,
		[PseudoStat.PseudoStatFeralCombatSkill]: 2.68114712,
		[PseudoStat.PseudoStatSchoolHitPercentNature]: 0.21458231,
	},
);

export const OffensiveEp = Stats.fromMap(
	{
		[Stat.StatStrength]: 1.14902551,
		[Stat.StatAgility]: 1,
		[Stat.StatStamina]: 1.33207816,
		[Stat.StatAttackPower]: 0.53031947,
		[Stat.StatFeralAttackPower]: 0.53031947,
		[Stat.StatHitRating]: 19.03739827 / HIT_RATING_PER_HIT_PERCENT,
		[Stat.StatCritRating]: 12.45114073 / CRIT_RATING_PER_CRIT_PERCENT,
		[Stat.StatHasteRating]: 5.71013812 / HASTE_RATING_PER_HASTE_PERCENT,
		[Stat.StatExpertiseRating]: 34.59371228 / EXPERTISE_RATING_PER_EXPERTISE_PERCENT,
		[Stat.StatArmorPenetration]: 0.18823675,
		[Stat.StatSpellPiercing]: 0.11003387,
		[Stat.StatDefenseRating]: 1.11906854,
		[Stat.StatDodgeRating]: 5.55985261 / DODGE_RATING_PER_DODGE_PERCENT,
		[Stat.StatArmor]: 0.10268794,
		[Stat.StatBonusArmor]: 0.10268794,
		[Stat.StatArmorNoMods]: 0.02232347,
		[Stat.StatHealth]: 0.06782966,
		[Stat.StatHP5]: 0.28677681,
		[Stat.StatFireResistance]: 1.23347567,
		[Stat.StatShadowResistance]: 0.10886205,
	},
	{
		[PseudoStat.PseudoStatMainHandDps]: 7.42447252,
		[PseudoStat.PseudoStatFeralCombatSkill]: 5.20675475,
		[PseudoStat.PseudoStatSchoolHitPercentNature]: 0.40077601,
	},
);
