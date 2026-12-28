import {
	Class,
	ConsumableType,
	ConsumesSpec,
	CreatureFamily,
	HandType,
	ItemSlot,
	MobType,
	MobTypeStats,
	Profession,
	PseudoStat,
	Race,
	Stat,
	Target,
	UnitStats,
	WeaponType,
	ZoneStats,
} from '@generated/proto/common';
import { Consumable } from '@generated/proto/db';
import { ResourceType, SpellEffect } from '@generated/proto/spell';
import { UIEnchant, UIItem } from '@generated/proto/ui';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import type { EquippedItem } from '../proto/equipped_item';
import { Stats, UnitStat } from '../proto/stats';
import {
	consumableOrderOf,
	ConsumableSlot,
	consumableSlot,
	consumableUniverse,
	type ConsumableUser,
	handTakesImbue,
	isEnchantRelevantFor,
	orderedByEp,
	relevanceFor,
	relevantConsumableIds,
	withoutUnfitImbues,
} from './consumables';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(() => serveDatabase());

const stats = (granted: Partial<Record<Stat, number>>) => {
	const out = new Array<number>(42).fill(0);
	for (const [stat, value] of Object.entries(granted)) out[Number(stat)] = value!;
	return out;
};

const pseudoStats = (granted: Partial<Record<PseudoStat, number>>) => {
	const out = new Array<number>(36).fill(0);
	for (const [pseudoStat, value] of Object.entries(granted)) out[Number(pseudoStat)] = value!;
	return out;
};

const consumable = (fields: Partial<Consumable>) => Consumable.create({ id: 1, name: 'Test', ...fields });

const effects = new Map<number, SpellEffect>([
	[1, SpellEffect.create({ id: 1, miscValue0: { oneofKind: 'resourceType', resourceType: ResourceType.ResourceTypeMana } })],
	[2, SpellEffect.create({ id: 2, miscValue0: { oneofKind: 'resourceType', resourceType: ResourceType.ResourceTypeHealth } })],
	[3, SpellEffect.create({ id: 3, miscValue0: { oneofKind: 'resourceType', resourceType: ResourceType.ResourceTypeRage } })],
]);
const db = { getSpellEffect: (id: number) => effects.get(id) };

const user = (
	fields: Partial<{
		cls: Class;
		race: Race;
		professions: Profession[];
		profRank: number;
		epStats: Stat[];
		epPseudoStats: PseudoStat[];
		displayPseudoStats: PseudoStat[];
		mainHand: UIItem;
		offHand: UIItem;
	}> = {},
): ConsumableUser => ({
	getClass: () => fields.cls ?? Class.ClassWarrior,
	getRace: () => fields.race ?? Race.RaceOrc,
	hasProfession: (profession, rank = 0) => (fields.professions ?? []).includes(profession) && (!fields.profRank || fields.profRank >= rank),
	getEquippedItem: slot => {
		const item = slot === ItemSlot.ItemSlotMainHand ? fields.mainHand : slot === ItemSlot.ItemSlotOffHand ? fields.offHand : undefined;
		return item ? ({ item } as EquippedItem) : null;
	},
	getSpecConfig: () => ({
		epStats: fields.epStats ?? [Stat.StatStrength, Stat.StatAttackPower],
		epPseudoStats: fields.epPseudoStats,
		displayStats: (fields.displayPseudoStats ?? []).map(pseudoStat => UnitStat.fromPseudoStat(pseudoStat)),
	}),
});

describe('consumable relevance', () => {
	const offered = (candidate: Consumable, player: ConsumableUser) => relevantConsumableIds([candidate], consumableSlot(candidate), player, db).length === 1;

	it('keeps a consumable off a class, a profession or a race the game files do not allow it', () => {
		const mightyRage = consumable({
			classAllowlist: [Class.ClassWarrior, Class.ClassDruid],
			unitStats: UnitStats.create({ stats: stats({ [Stat.StatStrength]: 60 }) }),
		});
		expect(offered(mightyRage, user())).toBe(true);
		expect(offered(mightyRage, user({ cls: Class.ClassRogue }))).toBe(false);

		const sapper = consumable({ type: ConsumableType.ConsumableTypeExplosive, requiredProfession: Profession.Engineering });
		expect(offered(sapper, user())).toBe(false);
		expect(offered(sapper, user({ professions: [Profession.Engineering] }))).toBe(true);

		// Dark Iron Bomb 16005: Engineering 285.
		const darkIronBomb = consumable({ type: ConsumableType.ConsumableTypeExplosive, requiredProfession: Profession.Engineering, reqProfRank: 285 });
		expect(offered(darkIronBomb, user({ professions: [Profession.Engineering] }))).toBe(true);
		expect(offered(darkIronBomb, user({ professions: [Profession.Engineering], profRank: 300 }))).toBe(true);
		expect(offered(darkIronBomb, user({ professions: [Profession.Engineering], profRank: 250 }))).toBe(false);

		const orcOnly = consumable({ type: ConsumableType.ConsumableTypeExplosive, raceAllowlist: [Race.RaceOrc] });
		expect(offered(orcOnly, user())).toBe(true);
		expect(offered(orcOnly, user({ race: Race.RaceHuman }))).toBe(false);
	});

	it('offers a stat consumable by a stat the spec weighs, Stamina bringing the resistances', () => {
		const giants = consumable({ type: ConsumableType.ConsumableTypeElixir, unitStats: UnitStats.create({ stats: stats({ [Stat.StatStrength]: 25 }) }) });
		const arthas = consumable({
			type: ConsumableType.ConsumableTypeElixir,
			unitStats: UnitStats.create({ stats: stats({ [Stat.StatShadowResistance]: 10 }) }),
		});
		expect(offered(giants, user())).toBe(true);
		expect(offered(giants, user({ epStats: [Stat.StatIntellect] }))).toBe(false);
		expect(offered(arthas, user())).toBe(false);
		expect(offered(arthas, user({ epStats: [Stat.StatStamina] }))).toBe(true);
	});

	it('offers flat physical damage to a spec that weighs Attack Power', () => {
		const frenzy = consumable({
			type: ConsumableType.ConsumableTypePotion,
			unitStats: UnitStats.create({ stats: stats({ [Stat.StatPhysicalDamage]: 40 }) }),
		});
		expect(offered(frenzy, user({ epStats: [Stat.StatAttackPower] }))).toBe(true);
		expect(offered(frenzy, user({ epStats: [Stat.StatIntellect] }))).toBe(false);
	});

	it('offers an all-channel crit percent to a melee spec and to a caster that shows spell crit', () => {
		// Elixir of the Mongoose 13452: A_MOD_CRIT_PCT 2, melee, ranged and spell crit alike.
		const mongoose = consumable({
			type: ConsumableType.ConsumableTypeElixir,
			unitStats: UnitStats.create({
				pseudoStats: pseudoStats({
					[PseudoStat.PseudoStatMeleeCritPercent]: 2,
					[PseudoStat.PseudoStatRangedCritPercent]: 2,
					[PseudoStat.PseudoStatSpellCritPercent]: 2,
				}),
			}),
		});
		const rogue = user({ cls: Class.ClassRogue, epStats: [Stat.StatAgility], displayPseudoStats: [PseudoStat.PseudoStatMeleeCritPercent] });
		const mage = user({ cls: Class.ClassMage, epStats: [Stat.StatIntellect], displayPseudoStats: [PseudoStat.PseudoStatSpellCritPercent] });
		expect(offered(mongoose, rogue)).toBe(true);
		expect(offered(mongoose, mage)).toBe(true);
	});

	it('offers a restore by the resource the spec spends', () => {
		const mana = consumable({ type: ConsumableType.ConsumableTypePotion, effectIds: [1] });
		const health = consumable({ type: ConsumableType.ConsumableTypePotion, effectIds: [2] });
		const rage = consumable({ type: ConsumableType.ConsumableTypePotion, effectIds: [3] });
		expect(offered(mana, user())).toBe(false);
		expect(offered(mana, user({ epStats: [Stat.StatIntellect] }))).toBe(true);
		expect(offered(health, user())).toBe(false);
		expect(offered(health, user({ epStats: [Stat.StatStamina] }))).toBe(true);
		expect(offered(rage, user())).toBe(true);
		expect(offered(rage, user({ epStats: [Stat.StatIntellect] }))).toBe(false);
	});

	it('offers a consumable of another kind to everyone, but not a stat consumable that grants nothing', () => {
		expect(offered(consumable({ type: ConsumableType.ConsumableTypeDevice }), user())).toBe(true);
		expect(offered(consumable({ type: ConsumableType.ConsumableTypeExplosive }), user())).toBe(true);
		expect(offered(consumable({ type: ConsumableType.ConsumableTypeOther }), user())).toBe(false);
		expect(offered(consumable({ type: ConsumableType.ConsumableTypeElixir }), user())).toBe(false);
	});

	it('offers a consumable that damages enemies to every spec whatever its type and stats', () => {
		// Oil of Immolation 8956: an Other that grants no stat and burns the enemies around its user.
		const oil = consumable({ type: ConsumableType.ConsumableTypeOther, damages: true });
		expect(offered(oil, user())).toBe(true);
		expect(offered(oil, user({ cls: Class.ClassMage, epStats: [Stat.StatIntellect] }))).toBe(true);
	});
});

describe('handTakesImbue', () => {
	const item = (weaponType: WeaponType, handType = HandType.HandTypeOneHand) => UIItem.create({ weaponType, handType });
	// Dense Sharpening Stone 12404: SpellEquippedItems subclass mask 33219.
	const sharpeningStone = consumable({ type: ConsumableType.ConsumableTypeImbue, weaponSubclassMask: 33219 });
	// Dense Weightstone 12643: 9264.
	const weightstone = consumable({ type: ConsumableType.ConsumableTypeImbue, weaponSubclassMask: 9264 });
	// Brilliant Wizard Oil 20749: inventory type mask 6430720.
	const oil = consumable({ type: ConsumableType.ConsumableTypeImbue, weaponInventoryTypeMask: 6430720 });
	// Conductive Shield Coating 228980: inventory type mask 16384.
	const coating = consumable({ type: ConsumableType.ConsumableTypeImbue, weaponInventoryTypeMask: 16384 });

	it('takes a stone by the weapon subclass', () => {
		expect(handTakesImbue(sharpeningStone, item(WeaponType.WeaponTypeSword))).toBe(true);
		expect(handTakesImbue(sharpeningStone, item(WeaponType.WeaponTypeAxe, HandType.HandTypeTwoHand))).toBe(true);
		expect(handTakesImbue(sharpeningStone, item(WeaponType.WeaponTypeMace))).toBe(false);
		expect(handTakesImbue(weightstone, item(WeaponType.WeaponTypeMace, HandType.HandTypeTwoHand))).toBe(true);
		expect(handTakesImbue(weightstone, item(WeaponType.WeaponTypeDagger))).toBe(false);
		expect(handTakesImbue(sharpeningStone, item(WeaponType.WeaponTypeShield))).toBe(false);
	});

	it('takes an oil or a shield coating by the inventory type', () => {
		expect(handTakesImbue(oil, item(WeaponType.WeaponTypeDagger, HandType.HandTypeMainHand))).toBe(true);
		expect(handTakesImbue(oil, item(WeaponType.WeaponTypeStaff, HandType.HandTypeTwoHand))).toBe(true);
		expect(handTakesImbue(oil, item(WeaponType.WeaponTypeShield, HandType.HandTypeOffHand))).toBe(false);
		expect(handTakesImbue(coating, item(WeaponType.WeaponTypeShield, HandType.HandTypeOffHand))).toBe(true);
		expect(handTakesImbue(coating, item(WeaponType.WeaponTypeSword, HandType.HandTypeOffHand))).toBe(false);
	});

	it('takes nothing on an empty hand', () => {
		expect(handTakesImbue(oil, undefined)).toBe(false);
	});

	it('decides for each hand on its own which imbues withoutUnfitImbues leaves out', () => {
		const imbues = new Map([
			[1, sharpeningStone],
			[2, coating],
		]);
		const sword = item(WeaponType.WeaponTypeSword);
		const shield = item(WeaponType.WeaponTypeShield, HandType.HandTypeOffHand);
		const holding = (mainHand: UIItem, offHand: UIItem) =>
			({ getEquippedItem: (slot: ItemSlot) => ({ item: slot === ItemSlot.ItemSlotMainHand ? mainHand : offHand }) }) as never;
		const db = { getConsumable: (id: number) => imbues.get(id) } as never;
		const imbuesOf = (mh: number, oh: number) => {
			const picked = ConsumesSpec.create({ foodId: 9, mhImbueId: mh, ohImbueId: oh, mhWeaponImbueId: mh, ohWeaponImbueId: oh });
			Object.assign(picked, { swapMhImbueId: mh, swapOhImbueId: oh, swapMhWeaponImbueId: mh, swapOhWeaponImbueId: oh });
			const kept = withoutUnfitImbues(picked, holding(sword, shield), holding(shield, sword), db);
			return [
				kept.foodId,
				[kept.mhImbueId, kept.ohImbueId, kept.mhWeaponImbueId, kept.ohWeaponImbueId],
				[kept.swapMhImbueId, kept.swapOhImbueId, kept.swapMhWeaponImbueId, kept.swapOhWeaponImbueId],
			];
		};
		const [none, both] = [
			[0, 0, 0, 0],
			[1, 2, 1, 2],
		];
		expect(imbuesOf(1, 2)).toEqual([9, both, none]);
		expect(imbuesOf(2, 1)).toEqual([9, none, [2, 1, 2, 1]]);
	});
});

describe('relevanceFor', () => {
	const manaPotion = consumable({ id: 2, type: ConsumableType.ConsumableTypePotion, effectIds: [1] });
	const rogueOnly = consumable({
		id: 4,
		type: ConsumableType.ConsumableTypeElixir,
		classAllowlist: [Class.ClassRogue],
		unitStats: UnitStats.create({ stats: stats({ [Stat.StatAgility]: 5 }) }),
	});
	const statsOf = (shown: Stat[]) => ({ stats: new Set(shown), pseudoStats: new Set<PseudoStat>() });

	it('restores mana while Mana, MP5 or Intellect is shown', () => {
		let shown = statsOf([Stat.StatIntellect]);
		const relevant = relevanceFor([manaPotion], db, () => shown);
		expect(relevant(manaPotion, user())).toBe(true);
		shown = statsOf([Stat.StatSpirit]);
		expect(relevant(manaPotion, user())).toBe(false);
	});

	it('leaves the class, race and profession to consumableAllowed', () => {
		const relevant = relevanceFor([rogueOnly], db, () => statsOf([Stat.StatAgility]));
		expect(relevant(rogueOnly, user())).toBe(true);
	});

	it('takes a stat granted only against some mob types or in some zones as granted', () => {
		const slaying = consumable({
			id: 5,
			type: ConsumableType.ConsumableTypePotion,
			mobTypeStats: [MobTypeStats.create({ mobTypes: [MobType.MobTypeDemon], unitStats: Stats.fromMap({ [Stat.StatAttackPower]: 20 }).toProto() })],
		});
		const natural = consumable({
			id: 6,
			type: ConsumableType.ConsumableTypeFlask,
			zoneStats: [ZoneStats.create({ zoneIds: [101], unitStats: Stats.fromMap({ [Stat.StatHitRating]: 20 }).toProto() })],
		});
		let shown = statsOf([Stat.StatAttackPower, Stat.StatHitRating]);
		const relevant = relevanceFor([slaying, natural], db, () => shown);
		expect(relevant(slaying, user())).toBe(true);
		expect(relevant(natural, user())).toBe(true);
		shown = statsOf([Stat.StatIntellect]);
		expect(relevant(slaying, user())).toBe(false);
		expect(relevant(natural, user())).toBe(false);
	});
});

describe('consumableUniverse', () => {
	it('lists every stat and percent a consumable grants, once', () => {
		const mongoose = consumable({
			id: 5,
			type: ConsumableType.ConsumableTypeElixir,
			unitStats: UnitStats.create({ stats: stats({ [Stat.StatAgility]: 25 }), pseudoStats: pseudoStats({ [PseudoStat.PseudoStatMeleeCritPercent]: 2 }) }),
		});
		const giants = consumable({
			id: 6,
			type: ConsumableType.ConsumableTypeElixir,
			unitStats: UnitStats.create({ stats: stats({ [Stat.StatStrength]: 25 }) }),
		});
		const moreAgility = consumable({
			id: 8,
			type: ConsumableType.ConsumableTypeFood,
			unitStats: UnitStats.create({ stats: stats({ [Stat.StatAgility]: 10 }) }),
		});
		const manaPotion = consumable({ id: 7, type: ConsumableType.ConsumableTypePotion, effectIds: [1] });
		const keys = consumableUniverse([mongoose, giants, moreAgility, manaPotion], db).map(stat => stat.getKey());
		expect(keys).toHaveLength(3);
		expect(new Set(keys)).toEqual(new Set(['StatStrength', 'StatAgility', 'PseudoStatMeleeCritPercent']));
	});

	it('lists a stat granted only against some mob types or in some zones', () => {
		const slaying = consumable({
			id: 9,
			type: ConsumableType.ConsumableTypePotion,
			mobTypeStats: [MobTypeStats.create({ mobTypes: [MobType.MobTypeDemon], unitStats: Stats.fromMap({ [Stat.StatAttackPower]: 20 }).toProto() })],
		});
		const natural = consumable({
			id: 10,
			type: ConsumableType.ConsumableTypeFlask,
			zoneStats: [ZoneStats.create({ zoneIds: [101], unitStats: Stats.fromMap({ [Stat.StatHitRating]: 20 }).toProto() })],
		});
		const keys = consumableUniverse([slaying, natural], db).map(stat => stat.getKey());
		expect(new Set(keys)).toEqual(new Set(['StatAttackPower', 'StatHitRating']));
	});
});

describe('isEnchantRelevantFor', () => {
	const melee = { epStats: [Stat.StatStrength, Stat.StatAttackPower, Stat.StatStamina], epPseudoStats: [PseudoStat.PseudoStatDodgePercent] };
	const caster = { epStats: [Stat.StatIntellect, Stat.StatSpellDamage], epPseudoStats: [] };
	const relevant = (enchant: UIEnchant, specConfig: { epStats: Stat[]; epPseudoStats: PseudoStat[] } = melee) =>
		isEnchantRelevantFor(enchant, { ...specConfig, displayStats: [] });
	const statEnchant = (effectId: number, stat: Stat) => UIEnchant.create({ effectId, unitStats: UnitStats.create({ stats: stats({ [stat]: 3 }) }) });
	const striking = UIEnchant.create({ effectId: 1897, weaponDamage: 5 });

	it('keeps an enchant granting a stat the spec weighs and drops one granting only stats it does not', () => {
		expect(relevant(statEnchant(3, Stat.StatStrength))).toBe(true);
		expect(relevant(statEnchant(4, Stat.StatIntellect))).toBe(false);
	});

	it("keeps an enchant granting one of every spec's stats in a spec that does not weigh it", () => {
		expect(relevant(statEnchant(7, Stat.StatSpirit))).toBe(true);
		expect(relevant(statEnchant(7, Stat.StatSpirit), caster)).toBe(true);
	});

	it('widens the weighed stats as the consumables do: stamina brings the resistances', () => {
		expect(relevant(statEnchant(5, Stat.StatFireResistance))).toBe(true);
		expect(relevant(statEnchant(5, Stat.StatFireResistance), caster)).toBe(false);
	});

	it('keeps a percent the spec weighs', () => {
		const dodge = UIEnchant.create({ effectId: 6, unitStats: UnitStats.create({ pseudoStats: pseudoStats({ [PseudoStat.PseudoStatDodgePercent]: 1 }) }) });
		expect(relevant(dodge)).toBe(true);
		expect(relevant(dodge, caster)).toBe(false);
	});

	it('counts flat weapon damage as physical damage, which weighing attack power covers', () => {
		expect(relevant(striking)).toBe(true);
		expect(relevant(striking, caster)).toBe(false);
	});
});

describe('orderedByEp', () => {
	const strong = consumable({ id: 1, name: 'Strong', lvl: 10, unitStats: UnitStats.create({ stats: stats({ [Stat.StatStrength]: 10 }) }) });
	const critical = consumable({
		id: 2,
		name: 'Critical',
		lvl: 20,
		unitStats: UnitStats.create({ pseudoStats: pseudoStats({ [PseudoStat.PseudoStatMeleeCritPercent]: 1 }) }),
	});
	const proc = consumable({ id: 3, name: 'Proc', lvl: 60 });
	const ids = (consumables: Array<Consumable>) => consumables.map(({ id }) => id);
	const anywhere = (consumables: Array<Consumable>, weights: Stats) =>
		ids(orderedByEp(consumables, consumable => consumable, { weights, epChannels: [], mobType: undefined, zoneId: 0 }));

	it('orders by the EP the stats and percents add, highest first', () => {
		const weights = Stats.fromMap({ [Stat.StatStrength]: 1 }, { [PseudoStat.PseudoStatMeleeCritPercent]: 20 });
		expect(anywhere([strong, critical], weights)).toEqual([2, 1]);
	});

	it('puts one granting no stat after every one that does, whatever its level', () => {
		expect(anywhere([proc, strong, critical], new Stats())).toEqual([2, 1, 3]);
	});
});

describe('consumableOrderOf', () => {
	it("orders against the first target's family's mob type where it has none of its own", async () => {
		const { sim, player } = await makeIndividualSim();
		sim.encounter.setTargets([Target.create({ creatureFamily: CreatureFamily.CreatureFamilyWolf })]);
		expect(consumableOrderOf(player).mobType).toBe(MobType.MobTypeBeast);
	});
});

describe('relevantConsumableIds', () => {
	it('lists the relevant consumables of one slot, the highest rank of each', () => {
		const consumables = [
			consumable({ id: 13442, name: 'Mighty Rage Potion', type: ConsumableType.ConsumableTypePotion, categoryId: 4, effectIds: [3] }),
			consumable({ id: 13444, name: 'Major Mana Potion', type: ConsumableType.ConsumableTypePotion, categoryId: 4, effectIds: [1] }),
			consumable({ id: 9421, name: 'Major Healthstone', type: ConsumableType.ConsumableTypeConjured, categoryId: 1153, effectIds: [2] }),
		];
		expect(relevantConsumableIds(consumables, ConsumableSlot.Potion, user(), db)).toEqual([13442]);
		expect(relevantConsumableIds(consumables, ConsumableSlot.Conjured, user({ epStats: [Stat.StatStamina] }), db)).toEqual([9421]);
	});

	it('picks the rank among the relevant ones, so an unusable top rank leaves the one below', () => {
		const consumables = [
			consumable({ id: 1, name: 'Rage Potion', type: ConsumableType.ConsumableTypePotion, categoryId: 4, effectIds: [3] }),
			consumable({
				id: 2,
				name: 'Rage Potion II',
				type: ConsumableType.ConsumableTypePotion,
				categoryId: 4,
				effectIds: [3],
				classAllowlist: [Class.ClassRogue],
			}),
		];
		expect(relevantConsumableIds(consumables, ConsumableSlot.Potion, user(), db)).toEqual([1]);
		expect(relevantConsumableIds(consumables, ConsumableSlot.Potion, user({ cls: Class.ClassRogue }), db)).toEqual([2]);
	});

	it('keeps the highest numeral of a name, and every consumable whose name has none', () => {
		const agility = stats({ [Stat.StatAgility]: 5 });
		const consumables = [
			consumable({ id: 3012, name: 'Scroll of Agility', type: ConsumableType.ConsumableTypeScroll, unitStats: UnitStats.create({ stats: agility }) }),
			consumable({ id: 1477, name: 'Scroll of Agility II', type: ConsumableType.ConsumableTypeScroll, unitStats: UnitStats.create({ stats: agility }) }),
			consumable({ id: 10309, name: 'Scroll of Agility IV', type: ConsumableType.ConsumableTypeScroll, unitStats: UnitStats.create({ stats: agility }) }),
			consumable({ id: 4425, name: 'Scroll of Agility III', type: ConsumableType.ConsumableTypeScroll, unitStats: UnitStats.create({ stats: agility }) }),
			consumable({ id: 5633, name: 'Great Rage Potion', type: ConsumableType.ConsumableTypePotion, effectIds: [3] }),
			consumable({ id: 13442, name: 'Mighty Rage Potion', type: ConsumableType.ConsumableTypePotion, effectIds: [3] }),
		];
		const warrior = user({ epStats: [Stat.StatStrength, Stat.StatAgility, Stat.StatAttackPower] });
		expect(relevantConsumableIds(consumables, ConsumableSlot.Extra, warrior, db)).toEqual([10309]);
		expect(relevantConsumableIds(consumables, ConsumableSlot.Potion, warrior, db)).toEqual([5633, 13442]);
	});
});
