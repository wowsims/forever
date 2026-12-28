import { AuraStats as AuraStatsProto, SpellStats as SpellStatsProto, UnitMetadata as UnitMetadataProto } from '@generated/proto/api';
import { APLListItem, APLRotation, APLRotation_Type as APLRotationType } from '@generated/proto/apl';
import { Debuffs } from '@generated/proto/buffs';
import {
	ActionID as ActionIdProto,
	AreaType,
	ConsumesSpec,
	CreatureFamily,
	HandType,
	ItemRandomSuffix,
	ItemSlot,
	MobType,
	PseudoStat,
	Race,
	ScalingItemProperties,
	Stat,
	Target,
	TristateEffect,
	UnitStats,
	WeaponSkill,
	WeaponSkillValue,
	WeaponType,
} from '@generated/proto/common';
import { UIDatabase, UIItem as Item } from '@generated/proto/ui';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import * as Mechanics from '../constants/mechanics';
import { ActionId } from '../proto/action_id';
import { EquippedItem } from '../proto/equipped_item';
import { Gear } from '../proto/gear';
import { Stats } from '../proto/stats';
import { adjustImbues, adjustSwapImbues, getTalentTreePoints } from '../proto/utils';
import { createSimStore, type EncounterSlice, patchSlice } from '../state/sim_store';
import { subscribePlayerField } from '../state/subscriptions';
import { playerTalentStringToProto } from '../talents/factory';
import { Player, UnitMetadata } from './player';
import { PlayerSpecs } from './specs';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

// getDebuffStats reads nothing but the raid's debuffs, so the method is called against that one
// dependency.
const debuffStats = (debuffs: Partial<Debuffs>): Stats =>
	Player.prototype.getDebuffStats.call({
		sim: { raid: { getDebuffs: () => Debuffs.create(debuffs) } },
	} as unknown as Player<any>);

describe('Player.setConsumes', () => {
	it('matches main-hand and item-swap imbues to their weapons', () => {
		const sword = Item.create({ weaponType: WeaponType.WeaponTypeSword });
		const mace = Item.create({ weaponType: WeaponType.WeaponTypeMace });
		let storedConsumes = ConsumesSpec.create();
		const player = {
			slice: () => ({ consumables: storedConsumes }),
			getGear: () => ({ adjustImbues: (consumes: ConsumesSpec) => adjustImbues(consumes, sword, mace) }),
			itemSwapSettings: {
				getGear: () => ({ adjustSwapImbues: (consumes: ConsumesSpec) => adjustSwapImbues(consumes, mace, sword) }),
			},
			patch: (_field: string, consumes: ConsumesSpec) => {
				storedConsumes = consumes;
			},
		} as unknown as Player<any>;

		Player.prototype.setConsumes.call(
			player,
			ConsumesSpec.create({
				mhImbueId: 12643,
				ohImbueId: 12404,
				swapMhImbueId: 12404,
				swapOhImbueId: 12643,
			}),
		);

		expect([storedConsumes.mhImbueId, storedConsumes.ohImbueId, storedConsumes.swapMhImbueId, storedConsumes.swapOhImbueId]).toEqual([
			12404, 12643, 12643, 12404,
		]);
	});
});

describe('Player.setWeaponSkills', () => {
	// Against the store's weapon skills, as setConsumes above: the method reads `slice()` and writes through `patch`.
	const withSkills = (skills: WeaponSkillValue[]) => {
		let stored = skills;
		const patch = vi.fn((_field: string, next: WeaponSkillValue[]) => {
			stored = next;
		});
		const player = { slice: () => ({ weaponSkills: stored }), patch } as unknown as Player<any>;
		return { set: (next: WeaponSkillValue[]) => Player.prototype.setWeaponSkills.call(player, next), patch, stored: () => stored };
	};
	const swords = (value: number) => WeaponSkillValue.create({ skill: WeaponSkill.WeaponSkillSwords, value });

	it('changes a skill already set to another value', () => {
		const skills = withSkills([swords(305)]);
		skills.set([swords(310)]);
		expect(skills.stored()).toEqual([swords(310)]);
	});

	it('writes nothing when the skills are the same', () => {
		const skills = withSkills([swords(305)]);
		skills.set([swords(305)]);
		expect(skills.patch).not.toHaveBeenCalled();
	});
});

describe('Player.setTalentsString', () => {
	// A paladin string saved before the 2026-10-30 rework: five points where Sanctified Judgement now takes three, and three
	// where Shield Specialization takes two.
	const STALE = '05-0000000300000000-00005';
	const setTalents = (talentsString: string) => {
		const patch = vi.fn();
		const player = { getTalentsString: () => '', patch, playerSpec: PlayerSpecs.RetributionPaladin, talents: null };
		Player.prototype.setTalentsString.call(player as unknown as Player<any>, talentsString);
		return patch;
	};

	it('caps each talent at its points and drops digits past the tree before storing the string', () => {
		expect(setTalents(STALE)).toHaveBeenCalledWith('talentsString', '05-00000002-00003');
	});

	it('writes nothing when the capped string is the one held', () => {
		const patch = vi.fn();
		const player = { getTalentsString: () => '05-00000002-00003', patch, playerSpec: PlayerSpecs.RetributionPaladin, talents: null };
		Player.prototype.setTalentsString.call(player as unknown as Player<any>, STALE);
		expect(patch).not.toHaveBeenCalled();
	});
});

describe('Player.getDebuffStats', () => {
	// Judgement of the Crusader raises Holy damage taken and nothing else: Improved Seal of the
	// Crusader, the crit half, has no node in any Forever trait tree, so the sheet credits no crit.
	// Faerie Fire stands for a debuff that moves no stat on the sheet at all.
	it.each<[string, Partial<Debuffs>]>([
		['Judgement of the Crusader', { judgementOfTheCrusader: TristateEffect.TristateEffectRegular }],
		['Faerie Fire', { faerieFire: true }],
	])('credits %s with no crit', (_name, debuffs) => {
		const stats = debuffStats(debuffs);

		expect(stats.getPseudoStat(PseudoStat.PseudoStatMeleeCritPercent)).toBe(0);
		expect(stats.getPseudoStat(PseudoStat.PseudoStatRangedCritPercent)).toBe(0);
		expect(stats.getPseudoStat(PseudoStat.PseudoStatSpellCritPercent)).toBe(0);
	});
});

describe('Player.getRandomSuffixes', () => {
	// A spec whose default EP weights are all zero rates every suffix at 0 EP.
	const suffixesOf = (options: Array<number>) =>
		Player.prototype.getRandomSuffixes.call(
			{
				sim: { db: { getRandomSuffixById: (id: number) => (id < 100 ? ItemRandomSuffix.create({ id }) : undefined) } },
				computeRandomSuffixEP: () => 0,
			} as unknown as Player<any>,
			Item.create({ randomSuffixOptions: options }),
		);

	it('lists every suffix the database knows, whatever its EP', () => {
		expect(suffixesOf([1, 2, 3]).map(suffix => suffix.id)).toEqual([1, 2, 3]);
	});

	it('skips an option missing from the database', () => {
		expect(suffixesOf([1, 100, 2]).map(suffix => suffix.id)).toEqual([1, 2]);
	});
});

describe('Player.getBestRandomSuffix', () => {
	// Each suffix rated at the EP the map gives its id. The item's random property points are 16.
	const bestOf = (epById: Record<number, number>) => {
		const ratedAt: number[] = [];
		const best = Player.prototype.getBestRandomSuffix.call(
			{
				getRandomSuffixes: (item: Item) => item.randomSuffixOptions.map(id => ItemRandomSuffix.create({ id })),
				computeRandomSuffixEP: (suffix: ItemRandomSuffix, randPropPoints: number) => {
					ratedAt.push(randPropPoints);
					return epById[suffix.id];
				},
			} as unknown as Player<any>,
			Item.create({ randomSuffixOptions: Object.keys(epById).map(Number), scalingOptions: { 0: ScalingItemProperties.create({ randPropPoints: 16 }) } }),
		);
		return { id: best?.id, ratedAt };
	};

	it('picks the suffix rated highest, at the random property points of the item', () => {
		expect(bestOf({ 1: 3, 2: 7, 3: 5 })).toEqual({ id: 2, ratedAt: [16, 16, 16] });
	});

	it('picks the highest when every suffix rates below zero', () => {
		expect(bestOf({ 1: -3, 2: -1 }).id).toBe(2);
	});

	it('keeps the first of suffixes rated alike', () => {
		expect(bestOf({ 1: 4, 2: 4 }).id).toBe(1);
	});

	it('has none for an item without suffixes', () => {
		expect(bestOf({}).id).toBeUndefined();
	});
});

describe('Player.setEpWeights', () => {
	// Two suffixes, one worth Stamina and one worth Strength, on an item whose random property points are 10000.
	const allocation = (stat: Stat) => Object.assign(new Array<number>(Stat.StatStamina + Stat.StatStrength + 40).fill(0), { [stat]: 10000 });
	const STAMINA_SUFFIX = ItemRandomSuffix.create({ id: 1, unitStats: UnitStats.create({ stats: allocation(Stat.StatStamina) }) });
	const STRENGTH_SUFFIX = ItemRandomSuffix.create({ id: 2, unitStats: UnitStats.create({ stats: allocation(Stat.StatStrength) }) });
	const suffixItem = Item.create({
		id: 5,
		randomSuffixOptions: [STAMINA_SUFFIX.id, STRENGTH_SUFFIX.id],
		scalingOptions: { 0: ScalingItemProperties.create({ randPropPoints: 10000 }) },
	});

	it('rates a suffix at the new weights for a subscriber told of the change', async () => {
		serveDatabase(UIDatabase.create({ randomSuffixes: [STAMINA_SUFFIX, STRENGTH_SUFFIX] }));
		const { player } = await makeIndividualSim();
		player.setEpWeights(Stats.fromMap({ [Stat.StatStamina]: 1 }));
		expect(player.getBestRandomSuffix(suffixItem)?.id).toBe(STAMINA_SUFFIX.id);

		let seen: number | undefined;
		subscribePlayerField(player, 'epWeights')(() => (seen = player.getBestRandomSuffix(suffixItem)?.id));
		player.setEpWeights(Stats.fromMap({ [Stat.StatStrength]: 1 }));

		expect(seen).toBe(STRENGTH_SUFFIX.id);
	});
});

describe('Player.computeItemEP on weapon skill', () => {
	const MH_WEIGHT = 10;
	const OH_WEIGHT = 4;
	const weights = Stats.fromMap({}, { [PseudoStat.PseudoStatMainHandWeaponSkill]: MH_WEIGHT, [PseudoStat.PseudoStatOffHandWeaponSkill]: OH_WEIGHT });
	const skill = (weaponSkill: WeaponSkill, value: number) => [WeaponSkillValue.create({ skill: weaponSkill, value })];
	const item = (id: number, weaponSkills: WeaponSkillValue[], weaponType = WeaponType.WeaponTypeUnknown, handType = HandType.HandTypeUnknown) =>
		Item.create({ id, weaponType, handType, scalingOptions: { 0: ScalingItemProperties.create({ weaponSkills }) } });
	const oneHand = (id: number, weaponType: WeaponType, weaponSkills: WeaponSkillValue[] = []) => item(id, weaponSkills, weaponType, HandType.HandTypeOneHand);
	const sword = oneHand(1, WeaponType.WeaponTypeSword);
	const mace = oneHand(2, WeaponType.WeaponTypeMace);
	const twoHandedSword = item(3, [], WeaponType.WeaponTypeSword, HandType.HandTypeTwoHand);
	const swordGloves = item(10, skill(WeaponSkill.WeaponSkillSwords, 5));

	// A player wearing `equipped`, which a test may change between calls to the same player.
	const playerWearing = (equipped: Partial<Record<ItemSlot, Item>>) =>
		Object.assign(Object.create(Player.prototype), {
			sim: { encounter: { getAreaTypes: () => [] } },
			itemEPCache: Array.from({ length: ItemSlot.ItemSlotRanged + 1 }, () => new Map<string, number>()),
			getEpWeights: () => weights,
			getEpChannels: () => [],
			getEquippedItem: (slot: ItemSlot) => (equipped[slot] ? new EquippedItem({ item: equipped[slot] }) : null),
		}) as Player<any>;
	const itemEP = (gear: Item, slot: ItemSlot, equipped: Partial<Record<ItemSlot, Item>>) => playerWearing(equipped).computeItemEP(gear, slot);

	it("values the skill at each hand's weight where that hand's weapon uses it", () => {
		expect(itemEP(swordGloves, ItemSlot.ItemSlotHands, { [ItemSlot.ItemSlotMainHand]: sword, [ItemSlot.ItemSlotOffHand]: sword })).toBeCloseTo(
			5 * MH_WEIGHT + 5 * OH_WEIGHT,
		);
		expect(itemEP(swordGloves, ItemSlot.ItemSlotHands, { [ItemSlot.ItemSlotMainHand]: sword, [ItemSlot.ItemSlotOffHand]: mace })).toBeCloseTo(
			5 * MH_WEIGHT,
		);
		expect(itemEP(swordGloves, ItemSlot.ItemSlotHands, { [ItemSlot.ItemSlotMainHand]: mace, [ItemSlot.ItemSlotOffHand]: sword })).toBeCloseTo(
			5 * OH_WEIGHT,
		);
	});

	it('gives the skill nothing where no weapon uses it, a two-hander using its own two-handed skill', () => {
		expect(itemEP(swordGloves, ItemSlot.ItemSlotHands, { [ItemSlot.ItemSlotMainHand]: mace, [ItemSlot.ItemSlotOffHand]: mace })).toBe(0);
		expect(itemEP(swordGloves, ItemSlot.ItemSlotHands, { [ItemSlot.ItemSlotMainHand]: twoHandedSword })).toBe(0);
		expect(itemEP(swordGloves, ItemSlot.ItemSlotHands, {})).toBe(0);
	});

	it("takes the item itself as the weapon of its own hand's slot", () => {
		const swordOfSwords = oneHand(20, WeaponType.WeaponTypeSword, skill(WeaponSkill.WeaponSkillSwords, 5));
		const equipped = { [ItemSlot.ItemSlotMainHand]: mace, [ItemSlot.ItemSlotOffHand]: sword };
		expect(itemEP(swordOfSwords, ItemSlot.ItemSlotMainHand, equipped)).toBeCloseTo(5 * MH_WEIGHT + 5 * OH_WEIGHT);
		expect(itemEP(swordOfSwords, ItemSlot.ItemSlotOffHand, { [ItemSlot.ItemSlotMainHand]: mace })).toBeCloseTo(5 * OH_WEIGHT);
	});

	it('leaves the off hand empty for a two-hander in the main hand slot', () => {
		const twoHanderOfSwords = item(21, skill(WeaponSkill.WeaponSkillSwords, 5), WeaponType.WeaponTypeMace, HandType.HandTypeTwoHand);
		expect(itemEP(twoHanderOfSwords, ItemSlot.ItemSlotMainHand, { [ItemSlot.ItemSlotOffHand]: sword })).toBe(0);
	});

	it('values the skill again after the equipped weapons change', () => {
		const equipped: Partial<Record<ItemSlot, Item>> = { [ItemSlot.ItemSlotMainHand]: sword };
		const player = playerWearing(equipped);
		expect(player.computeItemEP(swordGloves, ItemSlot.ItemSlotHands)).toBeCloseTo(5 * MH_WEIGHT);
		equipped[ItemSlot.ItemSlotMainHand] = mace;
		expect(player.computeItemEP(swordGloves, ItemSlot.ItemSlotHands)).toBe(0);
	});
});

describe('Player.holdsWeaponIn', () => {
	const sword = Item.create({ id: 1, weaponType: WeaponType.WeaponTypeSword });
	const shield = Item.create({ id: 2, weaponType: WeaponType.WeaponTypeShield });
	const heldInOffHand = Item.create({ id: 3, weaponType: WeaponType.WeaponTypeOffHand });
	const holdsOffHandWeapon = (offHand: Item | undefined, swapOffHand?: Item, swapEnabled = false) =>
		Player.prototype.holdsWeaponIn.call(
			{
				getEquippedItem: () => (offHand ? new EquippedItem({ item: offHand }) : null),
				itemSwapSettings: {
					getEnableItemSwap: () => swapEnabled,
					getItem: () => (swapOffHand ? new EquippedItem({ item: swapOffHand }) : null),
				},
			} as unknown as Player<any>,
			ItemSlot.ItemSlotOffHand,
		);

	it('counts a weapon in the off hand, and no shield, held-in-off-hand item or empty hand', () => {
		expect(holdsOffHandWeapon(sword)).toBe(true);
		expect(holdsOffHandWeapon(shield)).toBe(false);
		expect(holdsOffHandWeapon(heldInOffHand)).toBe(false);
		expect(holdsOffHandWeapon(undefined)).toBe(false);
	});

	it('counts a weapon the item swap holds only while the item swap is on', () => {
		expect(holdsOffHandWeapon(shield, sword, true)).toBe(true);
		expect(holdsOffHandWeapon(shield, sword, false)).toBe(false);
		expect(holdsOffHandWeapon(shield, shield, true)).toBe(false);
	});
});

describe('Player.getResolvedAplRotationForBuild', () => {
	const SPEC = PlayerSpecs.DpsWarrior;
	const LIVE = '30303001102';
	const LIVE_TALENTS = playerTalentStringToProto(SPEC, LIVE);
	const LIVE_GEAR = new Gear({});
	const OTHER_GEAR = new Gear({ [ItemSlot.ItemSlotBack]: new EquippedItem({ item: Item.create({ id: 30 }) }) });
	const CUSTOM = APLRotation.create({ type: APLRotationType.TypeAPL, priorityList: [APLListItem.create({ hide: true })] });
	const simple = (name: string) => APLRotation.create({ type: APLRotationType.TypeSimple, simple: { specRotationJson: JSON.stringify({ name }) } });

	// Only what resolving a rotation reads, with the live talents already parsed into the cache.
	const makePlayer = ({
		type,
		rotation = APLRotation.create({ type }),
		generate = null,
	}: {
		type: APLRotationType;
		rotation?: APLRotation;
		generate?: ((player: Player<any>) => APLRotation) | null;
	}) =>
		Object.assign(Object.create(Player.prototype), {
			slice: () => ({ talentsString: LIVE, gear: LIVE_GEAR }),
			aplRotation_: rotation,
			autoRotationGenerator: type === APLRotationType.TypeAuto ? generate : null,
			simpleRotationGenerator: type === APLRotationType.TypeSimple ? generate : null,
			specTypeFunctions: { rotationCreate: () => ({}), rotationFromJson: (json: unknown) => json },
			playerSpec: SPEC,
			talents: LIVE_TALENTS,
		}) as Player<any>;

	it("resolves an Auto rotation from the given talents and leaves the player's talents alone", () => {
		const generated = APLRotation.create({ type: APLRotationType.TypeAuto, priorityList: [APLListItem.create({ hide: true })] });
		const seen: unknown[] = [];
		const player = makePlayer({
			type: APLRotationType.TypeAuto,
			generate: p => {
				seen.push(p.getTalentsString(), p.getTalentTreePoints(), p.getTalents());
				return generated;
			},
		});

		expect(player.getResolvedAplRotationForBuild({ talentsString: '05-3', gear: LIVE_GEAR, rotation: player.aplRotation })).toEqual(generated);
		expect(seen).toEqual(['05-3', getTalentTreePoints('05-3'), playerTalentStringToProto(SPEC, '05-3')]);
		expect(player.getTalentsString()).toBe(LIVE);
		expect(player.getTalents()).toBe(LIVE_TALENTS);
	});

	it('resolves a Simple rotation from the given talents', () => {
		const seen: string[] = [];
		const player = makePlayer({
			type: APLRotationType.TypeSimple,
			generate: p => {
				seen.push(p.getTalentsString());
				return APLRotation.create();
			},
		});

		player.getResolvedAplRotationForBuild({ talentsString: '05-3', gear: LIVE_GEAR, rotation: player.aplRotation });

		expect(seen).toEqual(['05-3']);
	});

	it('resolves an Auto rotation from the given gear, and leaves the player’s gear alone', () => {
		const seen: Gear[] = [];
		const player = makePlayer({
			type: APLRotationType.TypeAuto,
			generate: p => {
				seen.push(p.getGear());
				return APLRotation.create();
			},
		});

		player.getResolvedAplRotationForBuild({ talentsString: LIVE, gear: OTHER_GEAR, rotation: player.aplRotation });

		expect(seen).toHaveLength(1);
		expect(seen[0]).toBe(OTHER_GEAR);
		expect(player.getGear()).toBe(LIVE_GEAR);
	});

	it('resolves the given Simple rotation, not the player’s own', () => {
		const seen: unknown[] = [];
		const player = makePlayer({
			type: APLRotationType.TypeSimple,
			rotation: simple('live'),
			generate: p => {
				seen.push(p.getSimpleRotation());
				return APLRotation.create();
			},
		});

		player.getResolvedAplRotationForBuild({ talentsString: LIVE, gear: LIVE_GEAR, rotation: simple('picked') });

		expect(seen).toEqual([{ name: 'picked' }]);
		expect(player.getSimpleRotation()).toEqual({ name: 'live' });
	});

	it('returns a given custom APL as it is', () => {
		const player = makePlayer({ type: APLRotationType.TypeAuto, generate: () => APLRotation.create({ type: APLRotationType.TypeAuto }) });

		expect(player.getResolvedAplRotationForBuild({ talentsString: LIVE, gear: LIVE_GEAR, rotation: CUSTOM })).toBe(CUSTOM);
	});
});

describe('UnitMetadata ranks', () => {
	// 2120 and 2121 are two ranks of Flamestrike, and 25304 is the one rank of Frostbolt these tests register.
	const names: Record<number, string> = { 2120: 'Flamestrike', 2121: 'Flamestrike', 25304: 'Frostbolt' };
	beforeEach(() => {
		vi.spyOn(ActionId, 'getTooltipData').mockImplementation(async id => ({ id: id.spellId, name: names[id.spellId], icon: '' }) as never);
	});

	const actionId = (spellId: number, rank: number, tag = 0) => ActionIdProto.create({ rawId: { oneofKind: 'spellId', spellId }, rank, tag });
	const ranksOf = async (ids: Array<ActionIdProto>) => {
		const metadata = new UnitMetadata();
		await metadata.update(
			UnitMetadataProto.create({
				spells: ids.map(id => SpellStatsProto.create({ id })),
				auras: ids.map(id => AuraStatsProto.create({ id })),
			}),
		);
		const rankMap = (entries: Array<{ id: ActionId }>) => Object.fromEntries(entries.map(({ id }) => [`${id.spellId}|${id.tag}`, id.rank]));
		return { spells: rankMap(metadata.getSpells()), auras: rankMap(metadata.getAuras()) };
	};

	it('keeps the ranks of a spell registered at several', async () => {
		const ranks = { '2120|0': 1, '2121|0': 2 };
		expect(await ranksOf([actionId(2120, 1), actionId(2121, 2)])).toEqual({ spells: ranks, auras: ranks });
	});

	it('drops the rank of a spell registered at one', async () => {
		const ranks = { '25304|0': 0, '2120|0': 1, '2121|0': 2 };
		expect(await ranksOf([actionId(25304, 11), actionId(2120, 1), actionId(2121, 2)])).toEqual({ spells: ranks, auras: ranks });
	});

	// A spell and its DoT, registered as a second spell under another tag, count apart.
	it('counts one spell under two tags as two', async () => {
		const ranks = { '25304|0': 0, '25304|1': 0 };
		expect(await ranksOf([actionId(25304, 11), actionId(25304, 11, 1)])).toEqual({ spells: ranks, auras: ranks });
	});
});

describe('Player.computeItemEP', () => {
	describe('versus stats', () => {
		const attackPower = (amount: number) => Stats.fromMap({ [Stat.StatAttackPower]: amount }).toProto();
		const ring = Item.create({
			id: 90010,
			scalingOptions: {
				0: {
					stats: { [Stat.StatAttackPower]: 15 },
					areaStats: [
						{ areaType: AreaType.AreaTypeForestGrassland, unitStats: attackPower(29) },
						{ areaType: AreaType.AreaTypeNight, unitStats: attackPower(7) },
					],
					mobTypeStats: [
						{ mobTypes: [MobType.MobTypeUndead], unitStats: attackPower(81) },
						{ mobTypes: [MobType.MobTypeDemon], unitStats: attackPower(60) },
					],
				},
			},
		});
		const undead = Target.create({ mobType: MobType.MobTypeUndead });
		const demon = Target.create({ mobType: MobType.MobTypeDemon });
		const beast = Target.create({ mobType: MobType.MobTypeBeast });
		const satyr = Target.create({ creatureFamily: CreatureFamily.CreatureFamilySatyr });

		const setup = (weight = 1) => {
			const store = createSimStore();
			const player = Object.assign(Object.create(Player.prototype), {
				sim: { store },
				itemEPCache: Array.from({ length: ItemSlot.ItemSlotRanged + 1 }, () => new Map<string, number>()),
				getEpWeights: () => Stats.fromMap({ [Stat.StatAttackPower]: weight }),
				getEpChannels: () => [],
			}) as Player<any>;
			return (encounter: Partial<EncounterSlice>) => {
				patchSlice(store, 'encounter', { targets: [], areaTypes: [], timeOfDay: AreaType.AreaTypeDay, ...encounter });
				return player.computeItemEP(ring, ItemSlot.ItemSlotFinger1);
			};
		};

		it.each<[string, Partial<EncounterSlice>, number]>([
			['nothing the item names', { targets: [beast] }, 15],
			['a target whose family gives the mob type', { targets: [satyr] }, 15 + 60],
			['one matching target of two, in full', { targets: [beast, undead] }, 15 + 81],
			['targets of both mob types, at the better one', { targets: [demon, undead] }, 15 + 81],
			[
				'the terrain, the time of day and a target together',
				{ targets: [undead], areaTypes: [AreaType.AreaTypeForestGrassland], timeOfDay: AreaType.AreaTypeNight },
				15 + 29 + 7 + 81,
			],
		])('prices %s', (_name, encounter, ep) => {
			expect(setup()(encounter)).toBe(ep);
		});

		it('counts the stats against a matching mob type at a negative weight too', () => {
			expect(setup(-1)({ targets: [undead] })).toBe(-96);
		});

		it('prices the item again after the encounter changes', () => {
			const epIn = setup();
			expect(epIn({ targets: [undead] })).toBe(96);
			expect(epIn({ targets: [beast] })).toBe(15);
			expect(epIn({ areaTypes: [AreaType.AreaTypeForestGrassland] })).toBe(44);
		});
	});

	it('prices a random suffix item with its best suffix, the one it equips with', () => {
		const cape = Item.create({
			id: 10267,
			randomSuffixOptions: [1, 2],
			scalingOptions: { 0: { ilvl: 61, randPropPoints: 16, weaponDamageMin: 0, weaponDamageMax: 0, stats: { [Stat.StatArmor]: 39 }, areaStats: [] } },
		});
		const owl = ItemRandomSuffix.create({ id: 2 });
		const player = {
			sim: { encounter: { getAreaTypes: () => [] } },
			itemEPCache: Array.from({ length: ItemSlot.ItemSlotRanged + 1 }, () => new Map<string, number>()),
			getEpWeights: () => Stats.fromMap({ [Stat.StatArmor]: 1 }),
			getEpChannels: () => [],
			getBestRandomSuffix: () => owl,
			computeRandomSuffixEP: (suffix: ItemRandomSuffix, randPropPoints: number) => (suffix === owl && randPropPoints === 16 ? 20 : 0),
		};

		expect(Player.prototype.computeItemEP.call(player as unknown as Player<any>, cape, ItemSlot.ItemSlotBack)).toBe(59);
	});

	// 13255 Trueaim Gauntlets: 3% hit with ranged weapons, priced at weights that leave Ranged Hit % out.
	const melee = [PseudoStat.PseudoStatMeleeHitPercent, PseudoStat.PseudoStatMeleeCritPercent, PseudoStat.PseudoStatMeleeHastePercent];
	const ranged = [PseudoStat.PseudoStatRangedHitPercent, PseudoStat.PseudoStatRangedCritPercent, PseudoStat.PseudoStatRangedHastePercent];
	const spell = [PseudoStat.PseudoStatSpellHitPercent, PseudoStat.PseudoStatSpellCritPercent, PseudoStat.PseudoStatSpellHastePercent];
	it.each([
		['melee', melee, 0],
		['spell', spell, 0],
		['melee and ranged', [...melee, ...ranged], 3 * Mechanics.HIT_RATING_PER_HIT_PERCENT * 2],
	])('prices ranged-only hit for a spec showing the %s channels at %f', (_name, epChannels, ep) => {
		const gauntlets = Item.create({
			id: 13255,
			scalingOptions: { 0: { ilvl: 59, randPropPoints: 0, weaponDamageMin: 0, weaponDamageMax: 0, stats: {}, areaStats: [] } },
			pseudoStats: Stats.fromMap({}, { [PseudoStat.PseudoStatRangedHitPercent]: 3 }).toProto().pseudoStats,
		});
		const player = {
			sim: { encounter: { getAreaTypes: () => [] } },
			itemEPCache: Array.from({ length: ItemSlot.ItemSlotRanged + 1 }, () => new Map<string, number>()),
			getEpWeights: () => Stats.fromMap({ [Stat.StatHitRating]: 2 }),
			getEpChannels: () => epChannels,
		};

		expect(Player.prototype.computeItemEP.call(player as unknown as Player<any>, gauntlets, ItemSlot.ItemSlotHands)).toBeCloseTo(ep);
	});
});

describe('Player.setRace', () => {
	it('keeps the race when the new one is no race of this build', async () => {
		serveDatabase();
		const { player } = await makeIndividualSim();
		player.setRace(Race.RaceOrc);

		player.setRace(77 as Race);

		expect(player.getRace()).toBe(Race.RaceOrc);
	});
});
