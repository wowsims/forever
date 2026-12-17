import { PseudoStat, Stat } from '@generated/proto/common';
import { Stats } from '@sim/proto/stats';

// The raw score adds 0.0303848 times DTPS reduction and 25.4540 times TMI reduction to DPS.
// The calculator normalizes DPS to Strength and DTPS/TMI to Armor. These ratios convert those EPs
// back to score units using the reference slopes from the four-race sweep.
export const BearEpRatios = [0.4593469511, 0, 0, 0.0040125963, 0.1950737265, 0];

// 2,048 matched pulls per stat step and race at 7,640 base boss damage and 985 healing per second.
// Hit is measured from 7% to 8%. Expertise uses 5.5% to 6.5%, up to the boss dodge cap.
// Strength gives 2.2 AP with Kings. Item armor scales by 4.6 in Dire Bear Form.
export const BearEp = Stats.fromMap(
	{
		[Stat.StatStrength]: 0.459347,
		[Stat.StatAgility]: 0.439837,
		[Stat.StatStamina]: 1.110559,
		[Stat.StatAttackPower]: 0.208794,
		[Stat.StatHitRating]: 0.733454,
		[Stat.StatCritRating]: 0.345006,
		[Stat.StatHasteRating]: 0.14917,
		[Stat.StatArmorPenetration]: 0.073036,
		[Stat.StatExpertiseRating]: 2.149009,
		[Stat.StatDefenseRating]: 1.870627,
		[Stat.StatDodgeRating]: 0.222519,
		[Stat.StatArmor]: 0.202107,
		[Stat.StatBonusArmor]: 0.202107,
		[Stat.StatHealth]: 0.052131,
		[Stat.StatPhysicalDamage]: 1.046865,
		[Stat.StatArmorNoMods]: 0.043936,
		[Stat.StatIntellect]: 0.000966,
		[Stat.StatHP5]: 0.052395,
	},
	{
		[PseudoStat.PseudoStatMainHandDps]: 2.923117,
		[PseudoStat.PseudoStatFeralCombatSkill]: 6.772068,
	},
);

// Fitted raid DPS per point from the Hyjal progression replay, with zero raid damage credited on wipes.
export const PreBisProgressionEp = Stats.fromMap(
	{
		[Stat.StatStrength]: 0.4471819,
		[Stat.StatAgility]: 1.2851783,
		[Stat.StatStamina]: 2.2544012,
		[Stat.StatAttackPower]: 0.2032645,
		[Stat.StatFeralAttackPower]: 0.2032645,
		[Stat.StatHitRating]: 0.7876309,
		[Stat.StatExpertiseRating]: 1.0532924,
		[Stat.StatCritRating]: 0.3055546,
		[Stat.StatDodgeRating]: 1.327318,
		[Stat.StatDefenseRating]: 4.0819572,
		[Stat.StatArmor]: 0.3635493,
		[Stat.StatBonusArmor]: 0.3635493,
		[Stat.StatArmorNoMods]: 0.0790325,
		[Stat.StatHasteRating]: 0.4156077,
		[Stat.StatArmorPenetration]: 0.0632904,
		[Stat.StatPhysicalDamage]: 0.6330882,
		[Stat.StatHealth]: 0.1138586,
		[Stat.StatShadowResistance]: 0.224,
		[Stat.StatNatureResistance]: 0.488,
		[Stat.StatFireResistance]: 0,
		[Stat.StatFrostResistance]: 0.094,
		[Stat.StatArcaneResistance]: 0.0022,
		[Stat.StatMP5]: 0,
	},
	{
		[PseudoStat.PseudoStatMainHandDps]: 2.0957686,
		[PseudoStat.PseudoStatFeralCombatSkill]: 5.8015803,
	},
);
