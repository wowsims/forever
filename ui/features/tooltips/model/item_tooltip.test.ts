import type { VersusChip } from '@features/gear/model/versus_state';
import {
	AreaType,
	ArmorType,
	Class,
	CreatureFamily,
	HandType,
	ItemRandomSuffix,
	ItemType,
	MobType,
	MobTypeStats,
	PseudoStat,
	RangedWeaponType,
	ScalingItemProperties,
	SpellSchool,
	Stat,
	UnitStats,
	WeaponSkill,
	WeaponType,
} from '@generated/proto/common';
import { ProcRate, ProcRateKind, SetBonusProcRate, UIEnchant, UIItem } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { CRIT_RATING_PER_CRIT_PERCENT, EXPERTISE_RATING_PER_EXPERTISE_PERCENT } from '@sim/constants/mechanics';
import { EquippedItem } from '@sim/proto/equipped_item';
import { Stats } from '@sim/proto/stats';
import type { ItemTooltipData, SetTooltipData } from '@sim/proto/tooltips';
import type { GameTooltipLine } from '@ui-kit/GameTooltip';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import character from '../../../../assets/locales/en/character.json';
import tooltips from '../../../../assets/locales/en/tooltips.json';
import english from '../../../../assets/locales/en/translation.json';
import { itemTooltip, type ItemTooltipInput, otherItemTooltip } from './item_tooltip';

// The test setup loads no locale, and the lines are the game's English.
beforeAll(() => {
	i18n.addResourceBundle('en', 'translation', english, true, true);
	i18n.addResourceBundle('en', 'tooltips', tooltips, true, true);
	i18n.addResourceBundle('en', 'character', character, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
	i18n.removeResourceBundle('en', 'tooltips');
	i18n.removeResourceBundle('en', 'character');
});

const equippedItem = (item: Partial<UIItem>, stats: Partial<Record<Stat, number>>, enchant?: UIEnchant) =>
	new EquippedItem({
		item: UIItem.create({ scalingOptions: { 0: ScalingItemProperties.create({ ilvl: item.ilvl }) }, stats: Stats.fromMap(stats).asProtoArray(), ...item }),
		enchant,
	});

const parts = (input: Partial<ItemTooltipInput> & Pick<ItemTooltipInput, 'equipped'>) =>
	itemTooltip({ worn: new Set(), itemName: id => `Item ${id}`, spellText: id => `Spell ${id}.`, ...input });
const lines = (input: Partial<ItemTooltipInput> & Pick<ItemTooltipInput, 'equipped'>) => parts(input).lines;

// Each line as it reads: the right-hand text after a bar, a group's first line after a dash, or two where a blank line sets it apart.
const text = (tooltip: ReadonlyArray<GameTooltipLine>) =>
	tooltip.map(line => {
		const left = (line.left ?? '') + (line.segments?.map(segment => segment.text).join('') ?? '');
		return `${line.spaced ? { gap: '— ', line: '—— ' }[line.spaced] : ''}${line.right ? `${left} | ${line.right}` : left}`;
	});
// Each line as it reads, without the dash that starts a group.
const undashedLines = (input: Partial<ItemTooltipInput> & Pick<ItemTooltipInput, 'equipped'>) => text(lines(input)).map(entry => entry.replace(/^— /, ''));
// The text a line greys out.
const muted = (line: GameTooltipLine | undefined) => line?.segments?.filter(segment => segment.muted).map(segment => segment.text.trim());
const line = (tooltip: Array<GameTooltipLine>, left: string) => tooltip.find(entry => entry.left === left);

const arcaniteReaper = (enchant?: UIEnchant) =>
	equippedItem(
		{
			ilvl: 63,
			reqLvl: 58,
			type: ItemType.ItemTypeWeapon,
			handType: HandType.HandTypeTwoHand,
			weaponType: WeaponType.WeaponTypeAxe,
			weaponDamageMin: 153,
			weaponDamageMax: 256,
			weaponSpeed: 3.8,
		},
		{ [Stat.StatStamina]: 13, [Stat.StatAttackPower]: 62, [Stat.StatRangedAttackPower]: 62 },
		enchant,
	);

const crusader = UIEnchant.create({ effectId: 1900, name: 'Enchant Weapon - Crusader', spellId: 20007 });

describe('itemTooltip', () => {
	it('writes what an item is, its stats and enchant, then the level it asks for and its effects', () => {
		const tooltip = parts({ equipped: arcaniteReaper(crusader), data: { b: 2, s: 73036 }, enchantName: 'Crusader', enchantIcon: 'crusader.jpg' });
		expect(tooltip.price?.copper).toBe(73036);
		expect(text(tooltip.lines)).toEqual([
			'Item Level 63',
			'Binds when equipped',
			'Two-Hand | Axe',
			'153 - 256 Damage | Speed 3.80',
			'(53.82 damage per second)',
			'+13 Stamina',
			'Enchanted: Crusader',
			'— Requires Level 58',
			'Equip: +62 Attack Power.',
		]);
		expect(line(tooltip.lines, 'Item Level 63')?.tone).toBe('gold');
		expect(line(tooltip.lines, 'Enchanted: Crusader')).toMatchObject({ tone: 'green', icon: 'crusader.jpg' });
	});

	it('names an enchant the tooltip files lack by what it adds', () => {
		expect(text(lines({ equipped: arcaniteReaper(crusader) }))).toContain('Enchanted: Crusader');
	});

	it('writes expertise as a percent, as it does hit and crit', () => {
		const gloves = equippedItem({ ilvl: 58, type: ItemType.ItemTypeHands }, { [Stat.StatExpertiseRating]: 2 * EXPERTISE_RATING_PER_EXPERTISE_PERCENT });
		expect(text(lines({ equipped: gloves }))).toContain('— Equip: Reduces chance to be Dodged or Parried by 2.0%.');
	});

	describe('a set piece', () => {
		const set: SetTooltipData = { n: 'Devilsaur Armor', p: [15062, 15063], b: [[2, 460230]] };
		const gauntlets = equippedItem(
			{ id: 15063, ilvl: 58, type: ItemType.ItemTypeHands, armorType: ArmorType.ArmorTypeLeather, setId: 143 },
			{ [Stat.StatArmor]: 103, [Stat.StatCritRating]: CRIT_RATING_PER_CRIT_PERCENT },
		);
		const setLines = (worn: Array<number>) => {
			const tooltip = lines({
				equipped: gauntlets,
				set,
				worn: new Set(worn),
				itemName: id => (id === 15062 ? 'Devilsaur Leggings' : 'Devilsaur Gauntlets'),
			});
			return tooltip.slice(tooltip.findIndex(entry => entry.left?.startsWith('Devilsaur Armor')));
		};

		it('lights the pieces worn, and greys a bonus with its count until enough are', () => {
			expect(setLines([15063])).toEqual([
				{ left: 'Devilsaur Armor (1/2)', tone: 'gold', spaced: 'line' },
				{ left: 'Devilsaur Leggings', tone: 'grey', indent: true },
				{ left: 'Devilsaur Gauntlets', tone: 'yellow', indent: true },
				{ left: '(2) Set: Spell 460230.', tone: 'grey', spaced: 'line' },
			]);
			expect(setLines([])[0].left).toBe('Devilsaur Armor (0/2)');
		});

		it('writes an active bonus green without its count', () => {
			expect(setLines([15062, 15063]).at(-1)).toEqual({ left: 'Set: Spell 460230.', tone: 'green', spaced: 'line' });
		});

		it('lists only the pieces the game does, and lights the one a worn variant takes the place of', () => {
			const heroism: SetTooltipData = { n: 'Battlegear of Heroism', p: [1, 2], v: { 11: 1, 12: 1 }, b: [[2, 5]] };
			const tooltip = lines({ equipped: gauntlets, set: heroism, worn: new Set([12]) });
			expect(tooltip.slice(tooltip.findIndex(entry => entry.left?.startsWith('Battlegear')))).toEqual([
				{ left: 'Battlegear of Heroism (1/2)', tone: 'gold', spaced: 'line' },
				{ left: 'Item 1', tone: 'yellow', indent: true },
				{ left: 'Item 2', tone: 'grey', indent: true },
				{ left: '(2) Set: Spell 5.', tone: 'grey', spaced: 'line' },
			]);
		});

		it('writes the crit it adds to one decimal, as the game does', () => {
			expect(text(lines({ equipped: gauntlets }))).toContain('— Equip: Improves your chance to get a critical strike by 1.0%.');
		});
	});

	it('writes what the item asks of the player, in the game order', () => {
		const cap = equippedItem({ ilvl: 47, reqLvl: 50, type: ItemType.ItemTypeHead, classAllowlist: [Class.ClassHunter] }, {});
		const data: ItemTooltipData = { k: { n: 'Engineering', r: 215 }, g: { n: 'The League of Arathor', r: 6 }, u: -1 };
		expect(text(lines({ equipped: cap, data }))).toEqual([
			'Item Level 47',
			'Unique-Equipped',
			'Head',
			'Classes: Hunter',
			'— Requires Level 50',
			'Requires Engineering (215)',
			'Requires The League of Arathor - Revered',
		]);
	});

	it('colours each class, and greys out those the player is not', () => {
		const cloak = equippedItem({ ilvl: 60, type: ItemType.ItemTypeBack, classAllowlist: [Class.ClassWarrior, Class.ClassRogue] }, {});
		const classes = (playerClass?: Class) => line(lines({ equipped: cloak, playerClass }), 'Classes:')?.segments?.filter(segment => segment.className);
		expect(classes()).toEqual([
			{ text: 'Warrior', className: 'text-class-warrior', muted: false },
			{ text: 'Rogue', className: 'text-class-rogue', muted: false },
		]);
		expect(classes(Class.ClassRogue)?.map(name => name.muted)).toEqual([true, false]);
	});

	describe('a versus item', () => {
		const seal = equippedItem(
			{
				ilvl: 61,
				type: ItemType.ItemTypeTrinket,
				mobTypes: [MobType.MobTypeUndead, MobType.MobTypeDemon],
				scalingOptions: {
					0: ScalingItemProperties.create({
						ilvl: 61,
						// As the database holds Mark of the Champion: one entry per mob type, attack power as melee and ranged.
						mobTypeStats: [MobType.MobTypeUndead, MobType.MobTypeDemon].map(mobType =>
							MobTypeStats.create({
								mobTypes: [mobType],
								unitStats: Stats.fromMap({ [Stat.StatAttackPower]: 150, [Stat.StatRangedAttackPower]: 150 }).toProto(),
							}),
						),
					}),
				},
			},
			{},
		);
		const chip = (value: MobType, state: VersusChip['state']): VersusChip => ({ kind: 'mobType', value, state, matched: 0, total: 1 });

		it('writes a line for each mob type, greyed out when no target of that type matches', () => {
			const versusLines = (versus?: Array<VersusChip>) => lines({ equipped: seal, versus }).slice(-2);
			expect(versusLines().map(line => [line.left, line.tone])).toEqual([
				['Equip: +150 Attack Power against Undead.', 'green'],
				['Equip: +150 Attack Power against Demons.', 'green'],
			]);
			expect(versusLines([chip(MobType.MobTypeUndead, 'off'), chip(MobType.MobTypeDemon, 'partial')]).map(line => line.tone)).toEqual(['grey', 'green']);
		});

		const effectLines = (data: ItemTooltipData, item = seal) =>
			undashedLines({ equipped: item, data }).filter(entry => /^(Equip|Chance on hit):/.test(entry));

		it('writes its own versus stats above its spells, as the game does', () => {
			expect(effectLines({ e: [[2, 1, 0]] })).toEqual([
				'Equip: +150 Attack Power against Undead.',
				'Equip: +150 Attack Power against Demons.',
				'Chance on hit: Spell 1.',
			]);
		});

		it('leaves out the versus stats Equip spells add to the item, which the game writes only in the spell', () => {
			const folded = (value: number) => ({ [Stat.StatAttackPower]: value, [Stat.StatRangedAttackPower]: value });
			// Undead goes whole, and Demon keeps what the item gives beyond the spell.
			expect(effectLines({ e: [[1, 1, 0]], m: { [MobType.MobTypeUndead]: folded(150), [MobType.MobTypeDemon]: folded(120) } })).toEqual([
				'Equip: +30 Attack Power against Demons.',
				'Equip: Spell 1.',
			]);
		});

		it('writes attack power and spell damage against one mob type on lines of their own', () => {
			const nightmare = equippedItem(
				{
					scalingOptions: {
						0: ScalingItemProperties.create({
							mobTypeStats: [
								MobTypeStats.create({
									mobTypes: [MobType.MobTypeUndead],
									unitStats: Stats.fromMap({
										[Stat.StatAttackPower]: 51,
										[Stat.StatRangedAttackPower]: 51,
										[Stat.StatSpellDamage]: 30,
									}).toProto(),
								}),
							],
						}),
					},
				},
				{},
			);
			expect(effectLines({}, nightmare)).toEqual([
				'Equip: +51 Attack Power against Undead.',
				'Equip: Increases damage done to Undead by magical spells and effects by up to 30.',
			]);
		});

		it('greys out only the sentence of a spell line that names a type no target matches', () => {
			const ironfoe = equippedItem({ ilvl: 64, type: ItemType.ItemTypeWeapon, mobTypes: [MobType.MobTypeHumanoid] }, {});
			const proc = 'Attacks have a chance to grant 2 extra attacks. Attacks against Humanoids are 2 times as likely to activate this effect.';
			const procLine = (state: VersusChip['state']) =>
				lines({ equipped: ironfoe, data: { e: [[2, 1, 0]] }, spellText: () => proc, versus: [chip(MobType.MobTypeHumanoid, state)] }).at(-1);
			expect(muted(procLine('off'))).toEqual(['Attacks against Humanoids are 2 times as likely to activate this effect.']);
			expect(procLine('on')).toMatchObject({ left: `Chance on hit: ${proc}`, tone: 'green' });
		});
	});

	describe('a proc rate', () => {
		const { ProcRateKindChance: CHANCE, ProcRateKindPpm: PPM } = ProcRateKind;
		const weapon = (procRate: Partial<ProcRate>, item: Partial<UIItem> = {}) =>
			equippedItem({ ilvl: 63, type: ItemType.ItemTypeWeapon, procRate: ProcRate.create(procRate), ...item }, {});
		const effectLine = (equipped: EquippedItem, data: ItemTooltipData, versus?: Array<VersusChip>, spellText = (id: number) => `Spell ${id}.`) =>
			lines({ equipped, data, versus, spellText }).filter(entry => /^(Equip|Chance on hit):/.test(entry.left ?? entry.segments?.[0]?.text ?? ''));

		it("writes Ironfoe's chance, its chance against Orcs and its ICD, the Orcs part greyed out when no target is one", () => {
			const proc =
				'Attacks have a chance to grant 2 extra attacks on your next swing. Attacks against Orcs are 2 times as likely to activate this effect.';
			const ironfoe = weapon(
				{ kind: CHANCE, rate: 3, icdMs: 100, spells: [1301046], factor: 2, factorFamilies: [CreatureFamily.CreatureFamilyOrc] },
				{ creatureFamilies: [CreatureFamily.CreatureFamilyOrc] },
			);
			const procLine = (state: VersusChip['state']) =>
				effectLine(
					ironfoe,
					{ e: [[1, 1301046, 0]] },
					[{ kind: 'family', value: CreatureFamily.CreatureFamilyOrc, state, matched: 0, total: 1 }],
					() => proc,
				)[0];
			expect(text([procLine('on')])).toEqual([`— Equip: ${proc} (Proc chance: 3%, 6% against Orcs, 100ms ICD)`]);
			expect(procLine('on').segments).toBeUndefined();
			expect(muted(procLine('off'))).toEqual(['Attacks against Orcs are 2 times as likely to activate this effect.', ', 6% against Orcs']);
			expect(text([procLine('off')])).toEqual(text([procLine('on')]));
		});

		it("greys Hand of Justice's sentence naming Dwarves and its chance against them when no target is one", () => {
			const proc = '1% chance on Melee hit to gain 1 extra attack. Attacks against Dwarves are 3 times as likely to activate this effect.';
			const hand = weapon({ kind: CHANCE, rate: 1, spells: [15600], factor: 3, factorFamilies: [CreatureFamily.CreatureFamilyDwarf] });
			const [procLine] = effectLine(
				hand,
				{ e: [[1, 15600, 0]] },
				[{ kind: 'family', value: CreatureFamily.CreatureFamilyDwarf, state: 'off', matched: 0, total: 1 }],
				() => proc,
			);
			expect(muted(procLine)).toEqual(['Attacks against Dwarves are 3 times as likely to activate this effect.', ', 3% against Dwarves']);
		});

		it('writes procs per minute, an ICD of a second or more in seconds, and an area factor', () => {
			const ppmLine = (procRate: Partial<ProcRate>) => text(effectLine(weapon({ kind: PPM, spells: [21992], ...procRate }), { e: [[2, 21992, 0]] }));
			expect(ppmLine({ rate: 6 })).toEqual(['— Chance on hit: Spell 21992. (6 PPM)']);
			expect(ppmLine({ rate: 0.5, icdMs: 1500 })).toEqual(['— Chance on hit: Spell 21992. (0.5 PPM, 1.5s ICD)']);
			expect(ppmLine({ rate: 2, factor: 2, factorAreas: [AreaType.AreaTypeStrongholdsCities] })).toEqual([
				'— Chance on hit: Spell 21992. (2 PPM, 4 PPM in Strongholds and Cities)',
			]);
		});

		it('puts the rate on the line of the spell it rolls on, not the first proc line', () => {
			const shield = weapon({ kind: CHANCE, rate: 2, spells: [18816] });
			const data: ItemTooltipData = {
				e: [
					[1, 18815, 0],
					[1, 18816, 0],
				],
			};
			expect(text(effectLine(shield, data))).toEqual(['— Equip: Spell 18815.', 'Equip: Spell 18816. (Proc chance: 2%)']);
		});

		it('writes no rate on a line whose spell the rate names none of', () => {
			expect(text(effectLine(weapon({ kind: PPM, rate: 1 }), { e: [[2, 21992, 0]] }))).toEqual(['— Chance on hit: Spell 21992.']);
		});

		it("writes an enchant's rate on its line", () => {
			const enchanted = arcaniteReaper(UIEnchant.create({ ...crusader, procRate: ProcRate.create({ kind: PPM, rate: 1, spells: [20007] }) }));
			expect(text(lines({ equipped: enchanted, enchantName: 'Crusader' }))).toContain('Enchanted: Crusader (1 PPM)');
		});

		it("writes a set bonus's rate on the bonus of the spell it rolls on, lit or greyed with the bonus", () => {
			const set: SetTooltipData = { n: "Spider's Kiss", p: [13218, 13183], b: [[2, 17332]] };
			const setRates = [SetBonusProcRate.create({ setId: 65, pieces: 2, rate: ProcRate.create({ kind: CHANCE, rate: 5, spells: [17332] }) })];
			const bonus = (worn: Array<number>) => lines({ equipped: equippedItem({ id: 13218, setId: 65 }, {}), set, setRates, worn: new Set(worn) }).at(-1);
			expect(bonus([13218, 13183])).toEqual({ left: 'Set: Spell 17332. (Proc chance: 5%)', tone: 'green', spaced: 'line' });
			expect(bonus([13218])).toEqual({ left: '(2) Set: Spell 17332. (Proc chance: 5%)', tone: 'grey', spaced: 'line' });
		});
	});

	it('names a relic and a thrown weapon by what they are, not as a ranged weapon', () => {
		const ranged = (rangedWeaponType: RangedWeaponType) =>
			text(lines({ equipped: equippedItem({ ilvl: 40, type: ItemType.ItemTypeRanged, rangedWeaponType }, {}) }))[1];
		expect(ranged(RangedWeaponType.RangedWeaponTypeTotem)).toBe('Relic | Totem');
		expect(ranged(RangedWeaponType.RangedWeaponTypeThrown)).toMatch(/^Thrown/);
	});

	it("writes a wand's school in its damage", () => {
		const wand = equippedItem(
			{
				ilvl: 41,
				type: ItemType.ItemTypeRanged,
				rangedWeaponType: RangedWeaponType.RangedWeaponTypeWand,
				spellSchool: SpellSchool.SpellSchoolFire,
				weaponDamageMin: 35,
				weaponDamageMax: 66,
				weaponSpeed: 1.5,
			},
			{},
		);
		expect(text(lines({ equipped: wand }))).toContain('35 - 66 Fire Damage | Speed 1.50');
	});

	it('writes spell damage and healing on one line that names both amounts where they differ, and either alone on its own line', () => {
		const equipLines = (stats: Partial<Record<Stat, number>>) => undashedLines({ equipped: equippedItem({}, stats) });
		expect(equipLines({ [Stat.StatSpellDamage]: 50, [Stat.StatHealingPower]: 150 })).toEqual([
			'Equip: Increases healing done by up to 150 and damage done by up to 50 for all magical spells and effects.',
		]);
		expect(equipLines({ [Stat.StatSpellDamage]: 18, [Stat.StatHealingPower]: 6 })).toEqual([
			'Equip: Increases healing done by up to 6 and damage done by up to 18 for all magical spells and effects.',
		]);
		expect(equipLines({ [Stat.StatSpellDamage]: 50, [Stat.StatHealingPower]: 50 })).toEqual([
			'Equip: Increases damage and healing done by magical spells and effects by up to 50.',
		]);
		expect(equipLines({ [Stat.StatSpellDamage]: 12 })).toEqual(['Equip: Increases damage done by magical spells and effects by up to 12.']);
		expect(equipLines({ [Stat.StatHealingPower]: 150 })).toEqual(['Equip: Increases healing done by spells and effects by up to 150.']);
	});

	it('writes the parry an item takes away as a decrease', () => {
		const gloves = equippedItem({}, { [Stat.StatParryRating]: -15 });
		expect(undashedLines({ equipped: gloves })).toEqual(['Equip: Decreases your chance to Parry an attack by 1.0%.']);
	});

	it('writes bonus armor on a line of its own between the primary stats and the resistances', () => {
		const breastplate = equippedItem({}, { [Stat.StatArmor]: 398, [Stat.StatSpirit]: 14, [Stat.StatBonusArmor]: 150, [Stat.StatFireResistance]: 9 });
		expect(text(lines({ equipped: breastplate }))).toEqual(['398 Armor', '+14 Spirit', '+150 Armor', '+9 Fire Resistance']);
	});

	it('writes a stat the item takes away with its minus, in the place of the stat', () => {
		const boots = equippedItem(
			{},
			{ [Stat.StatStrength]: 8, [Stat.StatSpirit]: -10, [Stat.StatArmor]: 143, [Stat.StatBonusArmor]: -100, [Stat.StatNatureResistance]: -5 },
		);
		expect(text(lines({ equipped: boots }))).toEqual(['143 Armor', '+8 Strength', '-10 Spirit', '-100 Armor', '-5 Nature Resistance']);
	});

	it('writes mana and health regeneration in green between the primary stats and the resistances', () => {
		const vest = equippedItem({ reqLvl: 60 }, { [Stat.StatStamina]: 5, [Stat.StatMP5]: 5, [Stat.StatHP5]: 127, [Stat.StatFireResistance]: 9 });
		const tooltip = lines({ equipped: vest });
		expect(text(tooltip)).toEqual([
			'+5 Stamina',
			'Restores +5 mana per 5 sec.',
			'Restores +127 health per 5 sec.',
			'+9 Fire Resistance',
			'— Requires Level 60',
		]);
		expect(tooltip.slice(1, 3).map(line => line.tone)).toEqual(['green', 'green']);
	});

	it('writes the weapon damage and each weapon skill the item gives', () => {
		const handguards = equippedItem(
			{
				scalingOptions: {
					0: ScalingItemProperties.create({
						weaponSkills: [
							{ skill: WeaponSkill.WeaponSkillAxes, value: 1 },
							{ skill: WeaponSkill.WeaponSkillTwoHandedAxes, value: 2 },
						],
					}),
				},
			},
			{ [Stat.StatPhysicalDamage]: 1 },
		);
		expect(undashedLines({ equipped: handguards })).toEqual([
			'Equip: +1 Weapon Damage.',
			'Equip: Increased Axes +1.',
			'Equip: Increased Two-Handed Axes +2.',
		]);
	});

	it("writes a random suffix's dodge as the game writes its equip spell", () => {
		const pseudoStats = Stats.fromMap({}, { [PseudoStat.PseudoStatDodgePercent]: 1 }).toProto().pseudoStats;
		const ring = equippedItem({}, {}).withRandomSuffix(
			ItemRandomSuffix.create({ id: 1, name: 'of Eluding', unitStats: UnitStats.create({ pseudoStats }) }),
		);
		expect(undashedLines({ equipped: ring })).toEqual(['Equip: Increases your chance to dodge an attack by 1%.']);
	});

	it('leaves out the stats Equip spells add to the item, which the game writes only in the spell', () => {
		const item = equippedItem(
			{},
			{
				[Stat.StatSpellDamage]: 8,
				[Stat.StatHealingPower]: 8,
				[Stat.StatCritRating]: CRIT_RATING_PER_CRIT_PERCENT / 2,
				[Stat.StatAttackPower]: 31,
				[Stat.StatRangedAttackPower]: 31,
			},
		);
		const folded = { [Stat.StatSpellDamage]: 8, [Stat.StatHealingPower]: 8, [Stat.StatAttackPower]: 30, [Stat.StatRangedAttackPower]: 30 };
		// The spell damage goes whole, the attack power keeps what the item gives beyond the spell, and the crit stays.
		expect(undashedLines({ equipped: item, data: { e: [[1, 1, 0]], w: folded } })).toEqual([
			'Equip: Improves your chance to get a critical strike by 0.5%.',
			'Equip: +1 Attack Power.',
			'Equip: Spell 1.',
		]);
	});
});

describe('otherItemTooltip', () => {
	const spellText = (id: number) => `Spell ${id}.`;
	const LEARNING = 1;
	const TAUGHT = 2;

	it('lays out a quiver with its slots, classes and equip effect', () => {
		const quiver: ItemTooltipData = { b: 1, u: 1, l: 75, r: 60, o: 18, t: 'Quiver', c: 18, a: [Class.ClassHunter], e: [[1, 29414, 0]] };
		expect(text(otherItemTooltip(quiver, spellText).lines)).toEqual([
			'Item Level 75',
			'Binds when picked up',
			'Unique',
			'18 Slot Quiver',
			'Classes: Hunter',
			'— Requires Level 60',
			'Equip: Spell 29414.',
		]);
	});

	it('writes ammo in its slot with its type beside it', () => {
		const tooltip = otherItemTooltip({ l: 59, o: 24, t: 'Arrow', d: 20 }, spellText);
		expect(text(tooltip.lines)).toEqual(['Item Level 59', 'Ammo | Arrow', 'Adds 20 damage per second']);
	});

	it("writes a consumable's charges under its use, no item level, and its price", () => {
		const oil: ItemTooltipData = { l: 55, r: 45, e: [[0, 25122, 0, 5]], s: 1000 };
		const tooltip = otherItemTooltip(oil, spellText);
		expect(tooltip.price?.copper).toBe(1000);
		expect(text(tooltip.lines)).toEqual(['— Requires Level 45', 'Use: Spell 25122.', '5 Charges']);
		const potion = otherItemTooltip({ e: [[0, 17531, 120000]], u: 5 }, spellText);
		expect(text(potion.lines)).toEqual(['Unique (5)', '— Use: Spell 17531. (2 Min Cooldown)']);
	});

	it("writes a recipe's description as its Use text, then the taught spell's text after a blank line", () => {
		const formula: ItemTooltipData = {
			n: 'Formula',
			f: 'Teaches you an enchant.',
			e: [
				[0, LEARNING, 0],
				[6, TAUGHT, 0],
			],
		};
		const tooltip = otherItemTooltip(formula, id => (id === TAUGHT ? 'Permanently enchant a chest.' : undefined));
		expect(text(tooltip.lines)).toEqual(['— Use: Teaches you an enchant.', '—— Permanently enchant a chest.']);
		expect(tooltip.lines.map(line => line.tone)).toEqual(['green', 'green']);
		// A mount has no description, so its Use line is bare.
		const horn = otherItemTooltip({ n: 'Horn', e: formula.e }, id => (id === TAUGHT ? 'Summons a wolf.' : undefined));
		expect(text(horn.lines)).toEqual(['— Use:', '—— Summons a wolf.']);
	});

	it('writes no cooldown on the Use line that carries the description, as on a mount', () => {
		const horn: ItemTooltipData = {
			f: 'Teaches you how to summon this mount.',
			e: [
				[0, LEARNING, 3000],
				[6, TAUGHT, 0],
			],
		};
		const tooltip = otherItemTooltip(horn, id => (id === TAUGHT ? 'Summons a wolf.' : undefined));
		expect(text(tooltip.lines)).toEqual(['— Use: Teaches you how to summon this mount.', '—— Summons a wolf.']);
	});

	it('keeps the description as flavour where the taught spell comes before the use spell, as on a Lashling Bud', () => {
		const bud: ItemTooltipData = {
			f: 'Teaches you how to summon this companion.',
			e: [
				[6, TAUGHT, 0],
				[0, LEARNING, 0],
			],
		};
		const tooltip = otherItemTooltip(bud, id => (id === TAUGHT ? 'Summons a lashling.' : undefined));
		expect(text(tooltip.lines)).toEqual(['— Summons a lashling.', '"Teaches you how to summon this companion."']);
	});
});
