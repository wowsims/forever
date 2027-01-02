import { PseudoStat, Stat } from '@generated/proto/common';
import { Stats } from '@sim/proto/stats';

// Rating weights are per point.
// Cat: Night Elf, 180s, the Phase 1 Thaloruun gear and Cat talents, with hit weighed at 6%.
// Hybrid Bear: four races, 180s ±5s, the Hybrid gear and talents, with hit at 7–8% and expertise at 5.5–6.5%.
// Bear adds 0.6809523132780807 times TMI reduction and 0.021943136856483227 times physical EHP in DPS-equivalent units.
// HP5 adds no EHP, so its Bear weight is Defense's times their TMI ratio in TestDefaultEp.
export const CatEp = Stats.fromMap(
	{
		[Stat.StatStrength]: 0.7317744631984523,
		[Stat.StatAgility]: 0.78135156523301175,
		[Stat.StatIntellect]: 0.019882407826706652,
		[Stat.StatSpirit]: 0.015734820670105256,
		[Stat.StatAttackPower]: 0.3038334838698809,
		[Stat.StatHitRating]: 0.54218637106450329,
		[Stat.StatCritRating]: 0.58465058231286282,
		[Stat.StatHasteRating]: 0.39000475352142444,
		[Stat.StatArmorPenetration]: 0.10421271802277134,
		[Stat.StatExpertiseRating]: 0.55662756421774173,
		[Stat.StatMP5]: 0.032335018105263499,
		[Stat.StatPhysicalDamage]: 2.1179704840510771,
	},
	{
		[PseudoStat.PseudoStatMainHandDps]: 2.6986638567828121,
		[PseudoStat.PseudoStatFeralCombatSkill]: 3.5595594221279643,
	},
);
const HybridBearEp = Stats.fromMap(
	{
		[Stat.StatStrength]: 0.42180737046904571,
		[Stat.StatAgility]: 0.3421522795778138,
		[Stat.StatStamina]: 1.0195506528230021,
		[Stat.StatHP5]: 0.0096,
		[Stat.StatIntellect]: 0.00078995084079949685,
		[Stat.StatAttackPower]: 0.19174686753624698,
		[Stat.StatHitRating]: 0.76595503128327558,
		[Stat.StatCritRating]: 0.32686593029331917,
		[Stat.StatHasteRating]: 0.28299290102469654,
		[Stat.StatArmorPenetration]: 0.076942239137796131,
		[Stat.StatExpertiseRating]: 1.4908756993816326,
		[Stat.StatDefenseRating]: 0.44509948787822168,
		[Stat.StatDodgeRating]: 0,
		[Stat.StatArmor]: 0.20223136852452989,
		[Stat.StatBonusArmor]: 0.20223136852452961,
		[Stat.StatHealth]: 0.078520181776663769,
		[Stat.StatPhysicalDamage]: 1.1856849521257626,
		[Stat.StatArmorNoMods]: 0.043895084366266171,
	},
	{
		[PseudoStat.PseudoStatMainHandDps]: 2.6844561455074536,
		[PseudoStat.PseudoStatFeralCombatSkill]: 2.1799893988195431,
	},
);

// Hybrid averages the two role components on their shared scale.
export const HybridEp = CatEp.scale(0.5).add(HybridBearEp.scale(0.5));
