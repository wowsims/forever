import { procRateFactorText, targetsName } from '@features/gear/model/proc_rate';
import { conditionName, type VersusChip, versusStatLines } from '@features/gear/model/versus_state';
import { ArmorType, Class, HandType, ItemType, PseudoStat, RangedWeaponType, SpellSchool, Stat, type UnitStats, WeaponType } from '@generated/proto/common';
import { type ProcRate, ProcRateKind, RepLevel, type SetBonusProcRate, type UIEnchant as Enchant, type UIItem as Item } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { getMobTypeI18nKey } from '@i18n/entity_mapping';
import {
	translateArmorType,
	translateRangedWeaponType,
	translateSpellSchool,
	translateStat,
	translateWeaponSkill,
	translateWeaponType,
} from '@i18n/localization';
import { PlayerClasses } from '@sim/player/classes';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { classNames, REP_LEVEL_NAMES } from '@sim/proto/names';
import { pseudoStatArrayOf, statArrayOf, statMapOf, UnitStat, unitStatAmounts } from '@sim/proto/stats';
import type { ItemTooltipData, SetTooltipData } from '@sim/proto/tooltips';
import { textClassNameForClass } from '@sim/proto/utils';
import { escapeRegExp } from '@sim/utils/misc';
import type { GameTooltipLine, GameTooltipProps, GameTooltipSegment } from '@ui-kit/GameTooltip';

/** An item's tooltip under its name: the lines, and the price a vendor pays. */
export interface ItemTooltipParts {
	lines: Array<GameTooltipLine>;
	price?: GameTooltipProps['price'];
}

export interface ItemTooltipInput {
	equipped: EquippedItem;
	data?: ItemTooltipData;
	set?: SetTooltipData;
	/** The proc rates of the set's bonuses. */
	setRates?: ReadonlyArray<SetBonusProcRate>;
	/** The items the player wears, which the set counts. */
	worn: ReadonlySet<number>;
	/** The player's class, which greys out the other classes an item allows; none to grey out none. */
	playerClass?: Class;
	/** The item's versus chips against the encounter, which grey out what no target matches; none to grey out nothing. */
	versus?: ReadonlyArray<VersusChip>;
	/** The applied enchant as the game names it on the item, and its icon. */
	enchantName?: string;
	enchantIcon?: string;
	itemName: (itemId: number) => string;
	/** A spell's text worked out for the player; nothing for a spell without text. */
	spellText: (spellId: number) => string | undefined;
}

const t = (key: string, values: Record<string, unknown> = {}): string => i18n.t(key, { ns: 'tooltips', defaultValue: key, ...values });

const equipText = (key: string, values: Record<string, unknown>) => t('equip', { text: t(`equip_stats.${key}`, values) });

const SLOT_KEYS: Partial<Record<ItemType, string>> = {
	[ItemType.ItemTypeHead]: 'head',
	[ItemType.ItemTypeNeck]: 'neck',
	[ItemType.ItemTypeShoulder]: 'shoulder',
	[ItemType.ItemTypeBack]: 'back',
	[ItemType.ItemTypeChest]: 'chest',
	[ItemType.ItemTypeWrist]: 'wrist',
	[ItemType.ItemTypeHands]: 'hands',
	[ItemType.ItemTypeWaist]: 'waist',
	[ItemType.ItemTypeLegs]: 'legs',
	[ItemType.ItemTypeFeet]: 'feet',
	[ItemType.ItemTypeFinger]: 'finger',
	[ItemType.ItemTypeTrinket]: 'trinket',
	[ItemType.ItemTypeRanged]: 'ranged',
};

const HAND_KEYS: Partial<Record<HandType, string>> = {
	[HandType.HandTypeOneHand]: 'one_hand',
	[HandType.HandTypeMainHand]: 'main_hand',
	[HandType.HandTypeOffHand]: 'off_hand',
	[HandType.HandTypeTwoHand]: 'two_hand',
};

// The slot an item the item database does not hold goes in, by its inventory type. A bag and a quiver write their
// slots instead, and a cloak writes no armor type.
const INVENTORY_SLOT_KEYS: Record<number, string> = {
	1: 'head',
	2: 'neck',
	3: 'shoulder',
	4: 'shirt',
	5: 'chest',
	6: 'waist',
	7: 'legs',
	8: 'feet',
	9: 'wrist',
	10: 'hands',
	11: 'finger',
	12: 'trinket',
	13: 'one_hand',
	14: 'off_hand',
	15: 'ranged',
	16: 'back',
	17: 'two_hand',
	19: 'tabard',
	20: 'chest',
	21: 'main_hand',
	22: 'off_hand',
	23: 'held_in_off_hand',
	24: 'ammo',
	25: 'thrown',
	26: 'ranged',
	28: 'relic',
};
const INVENTORY_TYPE_BACK = 16;

const BINDING_KEYS: Record<number, string> = { 1: 'picked_up', 2: 'equipped', 3: 'used' };

const PRIMARY_STATS = [Stat.StatStrength, Stat.StatAgility, Stat.StatStamina, Stat.StatIntellect, Stat.StatSpirit, Stat.StatBonusArmor];

const RESISTANCE_STATS = [Stat.StatArcaneResistance, Stat.StatFireResistance, Stat.StatFrostResistance, Stat.StatNatureResistance, Stat.StatShadowResistance];

// The ratings the game writes as a share of a percent: 14 crit rating is 1%.
const PERCENT_STATS: Array<[Stat, string]> = [
	[Stat.StatHitRating, 'hit'],
	[Stat.StatCritRating, 'crit'],
	[Stat.StatHasteRating, 'haste'],
	[Stat.StatExpertiseRating, 'expertise'],
	[Stat.StatDodgeRating, 'dodge'],
	[Stat.StatParryRating, 'parry'],
	[Stat.StatBlockRating, 'block'],
];

const SCHOOL_STATS: Array<[Stat, SpellSchool]> = [
	[Stat.StatArcaneDamage, SpellSchool.SpellSchoolArcane],
	[Stat.StatFireDamage, SpellSchool.SpellSchoolFire],
	[Stat.StatFrostDamage, SpellSchool.SpellSchoolFrost],
	[Stat.StatHolyDamage, SpellSchool.SpellSchoolHoly],
	[Stat.StatNatureDamage, SpellSchool.SpellSchoolNature],
	[Stat.StatShadowDamage, SpellSchool.SpellSchoolShadow],
];

const RELIC_TYPES: ReadonlySet<RangedWeaponType> = new Set([
	RangedWeaponType.RangedWeaponTypeIdol,
	RangedWeaponType.RangedWeaponTypeLibram,
	RangedWeaponType.RangedWeaponTypeTotem,
	RangedWeaponType.RangedWeaponTypeSigil,
]);

const OTHER_STATS = [Stat.StatArmorPenetration, Stat.StatHealth, Stat.StatMana];

const number = (value: number) => String(Number(value.toFixed(2)));
// A share as the game writes one on an item, to one decimal: 1.0%.
const percent = (value: number) => value.toFixed(1);

/** The time in an item spell's cooldown the way the game writes it: 30 Sec, 5 Min, 1 Hour. */
const cooldownText = (ms: number) => {
	const seconds = ms / 1000;
	if (seconds >= 7200) return t('time.hours', { n: number(seconds / 3600) });
	if (seconds >= 3600) return t('time.hour', { n: number(seconds / 3600) });
	if (seconds >= 60) return t('time.min', { n: number(seconds / 60) });
	return t('time.sec', { n: number(seconds) });
};

// Relics and thrown weapons go in the ranged slot but name themselves, as the game does.
const rangedSlotKey = (item: Item) => {
	if (item.type !== ItemType.ItemTypeRanged) return undefined;
	if (item.rangedWeaponType === RangedWeaponType.RangedWeaponTypeThrown) return 'thrown';
	if (RELIC_TYPES.has(item.rangedWeaponType)) return 'relic';
	return undefined;
};

const slotParts = (item: Item): Array<string | undefined> => {
	if (item.weaponType === WeaponType.WeaponTypeOffHand) return [t('slots.held_in_off_hand')];
	const slotKey = item.type === ItemType.ItemTypeWeapon ? HAND_KEYS[item.handType] : SLOT_KEYS[item.type];
	let type: string | undefined;
	if (item.type === ItemType.ItemTypeWeapon && item.weaponType !== WeaponType.WeaponTypeUnknown) type = translateWeaponType(item.weaponType);
	else if (item.type === ItemType.ItemTypeRanged && item.rangedWeaponType !== RangedWeaponType.RangedWeaponTypeUnknown)
		type = translateRangedWeaponType(item.rangedWeaponType);
	else if (item.armorType !== ArmorType.ArmorTypeUnknown && item.type !== ItemType.ItemTypeBack) type = translateArmorType(item.armorType);
	return [(rangedSlotKey(item) ?? slotKey) && t(`slots.${rangedSlotKey(item) ?? slotKey}`), type];
};

/** The slot an item goes in, as its tooltip names it: "Main Hand", "Trinket". */
export const itemSlotName = (item: Item): string | undefined => slotParts(item)[0];

// A weapon's damage, with its school where it is not physical, as a wand's "35 - 66 Fire Damage".
const weaponLines = (item: Item): Array<GameTooltipLine> => {
	if (!item.weaponSpeed || !item.weaponDamageMax) return [];
	const dps = (item.weaponDamageMin + item.weaponDamageMax) / 2 / item.weaponSpeed;
	const range = { min: Math.round(item.weaponDamageMin), max: Math.round(item.weaponDamageMax) };
	return [
		{
			left: item.spellSchool ? t('damage_school', { ...range, school: translateSpellSchool(item.spellSchool) }) : t('damage', range),
			right: t('speed', { speed: item.weaponSpeed.toFixed(2) }),
		},
		{ left: t('dps', { dps: dps.toFixed(2) }) },
	];
};

// The lines the game writes for an item's bonus stats: the armor, a shield's block, the primary stats, bonus armor and
// resistances in white, the rest as green Equip lines, which the game writes below the requirements. An attack power
// bonus is melee and ranged both (item stat 38), so the ranged line carries only a ranged bonus beyond it. Spell damage
// and healing share one line, which names both amounts where they differ, and either alone takes a line of its own.
// What the item's Equip spells add to its stats (folded) is left out, as the game writes it only in their text.
const statLines = (equipped: EquippedItem, folded: Record<number, number> = {}): { white: Array<GameTooltipLine>; green: Array<GameTooltipLine> } => {
	const stats = equipped.calcStats();
	const value = (stat: Stat) => {
		const left = stats.getStat(stat) - (folded[stat] ?? 0);
		return Math.abs(left) < 1e-6 ? 0 : left;
	};
	// Defense rating reads as defense skill.
	const asPercent = (stat: Stat) => UnitStat.fromStat(stat).convertRatingToPercent(value(stat))!;
	const white: Array<GameTooltipLine> = [];
	const green: Array<GameTooltipLine> = [];
	const armor = value(Stat.StatArmor);
	if (armor > 0) white.push({ left: t('armor', { armor: Math.round(armor) }) });
	const shield = equipped.item.weaponType === WeaponType.WeaponTypeShield;
	if (shield && value(Stat.StatBlockValue) > 0) white.push({ left: t('block', { value: Math.round(value(Stat.StatBlockValue)) }) });
	const signed = (stat: Stat) => {
		// The game names bonus armor "Armor", as it does the item's own: +150 Armor.
		const name = translateStat(stat === Stat.StatBonusArmor ? Stat.StatArmor : stat);
		if (value(stat) !== 0) white.push({ left: t('stat', { value: Math.round(value(stat)), stat: name }) });
	};
	PRIMARY_STATS.forEach(signed);
	// The game writes mana and health regeneration in green above the resistances, with no "Equip:".
	if (value(Stat.StatMP5) > 0) white.push({ left: t('restores_mana', { value: number(value(Stat.StatMP5)) }), tone: 'green' });
	if (value(Stat.StatHP5) > 0) white.push({ left: t('restores_health', { value: number(value(Stat.StatHP5)) }), tone: 'green' });
	RESISTANCE_STATS.forEach(signed);

	const equip = (key: string, values: Record<string, unknown>) => green.push({ left: equipText(key, values), tone: 'green' });
	for (const [stat, key] of PERCENT_STATS) {
		if (value(stat) > 0) equip(key, { value: percent(asPercent(stat)) });
	}
	if (value(Stat.StatParryRating) < 0) equip('parry_loss', { value: percent(-asPercent(Stat.StatParryRating)) });
	if (value(Stat.StatDefenseRating) > 0) equip('defense', { value: number(asPercent(Stat.StatDefenseRating)) });
	const attackPower = value(Stat.StatAttackPower);
	if (attackPower > 0) equip('attack_power', { value: Math.round(attackPower) });
	if (value(Stat.StatRangedAttackPower) > attackPower) equip('ranged_attack_power', { value: Math.round(value(Stat.StatRangedAttackPower) - attackPower) });
	if (value(Stat.StatFeralAttackPower) > 0) equip('feral_attack_power', { value: Math.round(value(Stat.StatFeralAttackPower)) });
	const spellDamage = value(Stat.StatSpellDamage);
	const healing = value(Stat.StatHealingPower);
	if (spellDamage > 0 && healing > 0 && Math.round(healing) === Math.round(spellDamage)) equip('spell_damage', { value: Math.round(spellDamage) });
	else if (spellDamage > 0 && healing > 0) equip('healing_and_damage', { healing: Math.round(healing), damage: Math.round(spellDamage) });
	else if (spellDamage > 0) equip('damage', { value: Math.round(spellDamage) });
	for (const [stat, school] of SCHOOL_STATS) {
		if (value(stat) > 0) equip('school_damage', { value: Math.round(value(stat)), school: translateSpellSchool(school) });
	}
	if (spellDamage <= 0 && healing > 0) equip('healing', { value: Math.round(healing) });
	if (!shield && value(Stat.StatBlockValue) > 0) equip('block_value', { value: Math.round(value(Stat.StatBlockValue)) });
	if (value(Stat.StatSpellPiercing) > 0) equip('spell_piercing', { value: Math.round(value(Stat.StatSpellPiercing)) });
	for (const stat of OTHER_STATS) {
		if (value(stat) > 0) equip('other', { value: Math.round(value(stat)), stat: translateStat(stat) });
	}
	if (value(Stat.StatPhysicalDamage) > 0) equip('weapon_damage', { value: Math.round(value(Stat.StatPhysicalDamage)) });
	for (const { skill, value: points } of equipped.item.scalingOptions[0]?.weaponSkills ?? []) {
		if (points > 0) equip('weapon_skill', { skill: translateWeaponSkill(skill), value: points });
	}
	// A random suffix's dodge ("of Eluding"), which the game writes as its equip spell's text.
	const dodge = pseudoStatArrayOf(equipped.randomSuffix?.unitStats)[PseudoStat.PseudoStatDodgePercent] ?? 0;
	if (dodge > 0) equip('dodge', { value: number(dodge) });
	return { white, green };
};

// Under the name, as the game writes them: the item level, how the item binds, how many the player may have, and its slot
// with the armor or weapon type at the right.
const headLines = (
	itemLevel: number | undefined,
	data: ItemTooltipData | undefined,
	unique: number | undefined,
	slot: string | undefined,
	type: string | undefined,
): Array<GameTooltipLine> => {
	const lines: Array<GameTooltipLine> = [];
	if (itemLevel) lines.push({ left: t('item_level', { ilvl: itemLevel }), tone: 'gold' });
	const bindingKey = data?.b ? BINDING_KEYS[data.b] : undefined;
	if (bindingKey) lines.push({ left: t(`binding.${bindingKey}`) });
	if (unique) lines.push({ left: unique < 0 ? t('unique_equipped') : unique > 1 ? t('unique_count', { n: unique }) : t('unique') });
	if (slot || type) lines.push({ left: slot, right: type });
	return lines;
};

const allOff = (chips: ReadonlyArray<VersusChip>): boolean => chips.length > 0 && chips.every(chip => chip.state === 'off');

const versusTone = (versus: ReadonlyArray<VersusChip> | undefined, kind: VersusChip['kind'], value: number): 'grey' | 'green' =>
	allOff(versus?.filter(chip => chip.kind === kind && chip.value === value) ?? []) ? 'grey' : 'green';

// The bonus an item gives against a mob type, as the game writes it: for each mob type an Equip line for attack power,
// one for spell damage and one the other stats share, greyed out when no target matches. What the item's Equip spells
// add to it (folded) is left out, as the game writes it only in their text.
const mobTypeLines = (item: Item, folded: Record<number, Record<number, number>> = {}, versus: ReadonlyArray<VersusChip> | undefined): Array<GameTooltipLine> =>
	(item.scalingOptions[0]?.mobTypeStats ?? []).flatMap(entry =>
		entry.mobTypes.flatMap(mobType => {
			const left: Record<number, number> = {};
			for (const [stat, value] of Object.entries(statMapOf(entry.unitStats))) {
				const rest = value - (folded[mobType]?.[Number(stat)] ?? 0);
				if (rest > 1e-6) left[Number(stat)] = rest;
			}
			const target = t(`mob_types.${getMobTypeI18nKey(mobType)}`);
			const {
				[Stat.StatAttackPower]: attackPower = 0,
				[Stat.StatRangedAttackPower]: ranged = 0,
				[Stat.StatSpellDamage]: spellDamage = 0,
				...others
			} = left;
			const lines: Array<string> = [];
			if (attackPower > 0) lines.push(equipText('versus_attack_power', { value: Math.round(attackPower), target }));
			if (spellDamage > 0) lines.push(equipText('versus_spell_damage', { value: Math.round(spellDamage), target }));
			if (ranged > attackPower) others[Stat.StatRangedAttackPower] = ranged - attackPower;
			const rest = versusStatLines(others).join(', ');
			if (rest) lines.push(t('versus_equip', { stats: rest, targets: target }));
			const tone = versusTone(versus, 'mobType', mobType);
			return lines.map(line => ({ left: line, tone }));
		}),
	);

// The bonus an item gives in an area, written as an Equip line, for an item whose game files give it no spell to say so.
// It greys out when no target matches.
const areaLines = (item: Item, versus: ReadonlyArray<VersusChip> | undefined): Array<GameTooltipLine> =>
	(item.scalingOptions[0]?.areaStats ?? []).map(entry => ({
		left: t('versus_equip_area', { stats: versusStatsText(entry.unitStats), area: conditionName({ kind: 'area', value: entry.areaType }) }),
		tone: versusTone(versus, 'area', entry.areaType),
	}));

// An attack power bonus is melee and ranged both, so the ranged one is written only beyond it, as on the item's own stats.
const versusStatsText = (unitStats: UnitStats | undefined) => {
	const stats = statMapOf(unitStats);
	const rangedShown = (stats[Stat.StatRangedAttackPower] ?? 0) > (stats[Stat.StatAttackPower] ?? 0);
	return unitStatAmounts(unitStats)
		.filter(({ stat }) => rangedShown || stat !== Stat.StatRangedAttackPower)
		.map(({ name, amount }) => `${amount} ${name}`)
		.join(', ');
};

// A spell line's sentences, the one naming a mob type, family or area no target matches greyed out, such as Ironfoe's
// "Attacks against Orcs are 2 times as likely to activate this effect."; nothing when no sentence greys.
const versusSegments = (text: string, versus: ReadonlyArray<VersusChip> | undefined): Array<GameTooltipSegment> | undefined => {
	if (!versus?.length) return undefined;
	const names = (state: (chip: VersusChip) => boolean) =>
		versus
			.filter(state)
			.flatMap(chip =>
				chip.kind === 'mobType' || chip.kind === 'family' ? [conditionName(chip), targetsName(chip.kind, chip.value)] : [conditionName(chip)],
			)
			.map(name => new RegExp(`\\b${escapeRegExp(name)}`, 'i'));
	const off = names(chip => chip.state === 'off');
	const live = names(chip => chip.state !== 'off');
	const sentences = text.split(/(?<=[.!?])\s+/);
	const segments = sentences.map((sentence, index) => ({
		text: index < sentences.length - 1 ? `${sentence} ` : sentence,
		muted: off.some(name => name.test(sentence)) && !live.some(name => name.test(sentence)),
	}));
	return segments.some(segment => segment.muted) ? segments : undefined;
};

// Whether the rate is the sim's for the line of the spell, or for an enchant's line with none given.
const ratedOn = (rate: ProcRate | undefined, spellId?: number): rate is ProcRate =>
	!!rate && rate.rate > 0 && (spellId === undefined ? rate.spells.length > 0 : rate.spells.includes(spellId));

const icdText = (ms: number) => (ms < 1000 ? t('proc_rate.icd_ms', { n: ms }) : t('proc_rate.icd_sec', { n: number(ms / 1000) }));

// The rate the sim rolls the proc at, after its line: "(Proc chance: 3%, 6% against Orcs, 100ms ICD)". The rate
// against the factor's targets or in its areas greys out when every chip naming them is off.
const procRateSegments = (rate: ProcRate, versus: ReadonlyArray<VersusChip> | undefined): Array<GameTooltipSegment> => {
	const kind = rate.kind === ProcRateKind.ProcRateKindChance ? 'chance' : 'ppm';
	const segments: Array<GameTooltipSegment> = [{ text: ` (${t(`proc_rate.${kind}`, { rate: number(rate.rate) })}` }];
	const factor = procRateFactorText(rate, number);
	if (factor) {
		const conditions: Array<Pick<VersusChip, 'kind' | 'value'>> = [
			...rate.factorMobTypes.map(value => ({ kind: 'mobType' as const, value })),
			...rate.factorFamilies.map(value => ({ kind: 'family' as const, value })),
			...rate.factorAreas.map(value => ({ kind: 'area' as const, value })),
		];
		const chips = versus?.filter(chip => conditions.some(condition => condition.kind === chip.kind && condition.value === chip.value)) ?? [];
		segments.push({ text: `, ${factor}`, muted: allOff(chips) });
	}
	segments.push({ text: `${rate.icdMs > 0 ? `, ${icdText(rate.icdMs)}` : ''})` });
	return segments;
};

const plainText = (segments: ReadonlyArray<GameTooltipSegment>): string => segments.map(segment => segment.text).join('');

// A green line's text with the proc rate after it, the sentences versusSegments greys and the rate's greyed factor
// as segments, and as plain text where nothing greys.
const greenLine = (text: string, rate: Array<GameTooltipSegment>, sentenceVersus?: ReadonlyArray<VersusChip>): GameTooltipLine => {
	const sentences = versusSegments(text, sentenceVersus);
	if (!sentences && !rate.some(segment => segment.muted)) return { left: text + plainText(rate), tone: 'green' };
	return { segments: [...(sentences ?? [{ text }]), ...rate], tone: 'green' };
};

// The classes that may use the item, each in its colour.
const classLines = (classes: ReadonlyArray<Class>, playerClass?: Class): Array<GameTooltipLine> => {
	const names = classes
		.filter(cls => cls !== Class.ClassUnknown)
		.flatMap((cls, index) => [
			{ text: index > 0 ? ', ' : ' ' },
			{
				text: classNames.get(cls) ?? '',
				className: textClassNameForClass(PlayerClasses.fromProto(cls)),
				muted: playerClass !== undefined && cls !== playerClass,
			},
		]);
	return names.length ? [{ left: t('classes'), segments: names }] : [];
};

// What else the item asks of the player, in the game's order: a level, a profession's skill, a standing.
const requirementLines = (level: number, data: ItemTooltipData | undefined): Array<GameTooltipLine> => {
	const lines: Array<GameTooltipLine> = [];
	if (level > 1) lines.push({ left: t('requires_level', { level }) });
	if (data?.k) lines.push({ left: data.k.r ? t('requires_skill', { skill: data.k.n, rank: data.k.r }) : t('requires', { name: data.k.n }) });
	if (data?.g) {
		const standing = REP_LEVEL_NAMES[((data.g.r ?? 0) + 1) as RepLevel];
		lines.push({ left: t('requires_reputation', { faction: data.g.n, standing }) });
	}
	return lines;
};

const teachesAfter = (spells: NonNullable<ItemTooltipData['e']>, index: number) => spells.slice(index + 1).some(([trigger]) => trigger === 6);

// An item that teaches a spell, such as a recipe, a mount or a companion, writes its description as the text of a use
// spell that has none and comes before the taught spell, so not as flavour, and a bare "Use:" without one. Where the
// taught spell comes first, the description stays flavour.
const describesUse = (data: ItemTooltipData | undefined, spellText: (spellId: number) => string | undefined) =>
	!!data?.e?.some(([trigger, spellId], index, spells) => trigger === 0 && !spellText(spellId) && teachesAfter(spells, index));

const spellLines = (
	data: ItemTooltipData | undefined,
	spellText: (spellId: number) => string | undefined,
	versus?: ReadonlyArray<VersusChip>,
	rate?: ProcRate,
): Array<GameTooltipLine> =>
	(data?.e ?? []).flatMap(([trigger, spellId, cooldownMs, charges], index, spells) => {
		const own = spellText(spellId);
		// The description's Use line carries no cooldown in game, though a mount's use spell has a 3 sec one.
		const described = !own && trigger === 0 && teachesAfter(spells, index);
		const text = described ? (data?.f ?? '') : own || undefined;
		if (text === undefined) return [];
		if (trigger === 6) return [{ left: text, tone: 'green', spaced: 'line' }];
		const lines: Array<GameTooltipLine> = [];
		const cooldown = trigger === 0 && cooldownMs > 0 && !described ? ` ${t('cooldown', { time: cooldownText(cooldownMs) })}` : '';
		const full = t(trigger === 0 ? 'use' : trigger === 2 ? 'chance_on_hit' : 'equip', { text }).trimEnd() + cooldown;
		lines.push(greenLine(full, ratedOn(rate, spellId) ? procRateSegments(rate, versus) : [], versus));
		if (charges) lines.push({ left: t('charges', { n: charges }) });
		return lines;
	});

// A set as the game lays it out: a blank line, its name with the count worn and each piece, lit when worn, then a
// blank line and the bonuses, green without their count once active and grey with it until then. An item that takes a
// listed piece's place lights that piece.
const setLines = ({ set, setRates, worn, itemName, spellText, versus }: ItemTooltipInput): Array<GameTooltipLine> => {
	if (!set) return [];
	const lit = new Set([...worn].map(id => set.v?.[id] ?? id));
	const count = set.p.filter(id => lit.has(id)).length;
	const lines: Array<GameTooltipLine> = [{ left: t('set', { name: set.n, worn: count, total: set.p.length }), tone: 'gold', spaced: 'line' }];
	for (const id of set.p) lines.push({ left: itemName(id), tone: lit.has(id) ? 'yellow' : 'grey', indent: true });
	const bonuses = set.b.flatMap(([pieces, spellId]): Array<GameTooltipLine> => {
		const text = spellText(spellId);
		if (!text) return [];
		const rate = setRates?.find(entry => entry.pieces === pieces && ratedOn(entry.rate, spellId))?.rate;
		const rateSegments = rate ? procRateSegments(rate, versus) : [];
		if (count >= pieces) return [greenLine(t('set_bonus_active', { text }), rateSegments)];
		return [{ left: t('set_bonus', { count: pieces, text }) + plainText(rateSegments), tone: 'grey' }];
	});
	return [...lines, ...grouped('line', bonuses)];
};

const sellPrice = (copper?: number): GameTooltipProps['price'] => (copper ? { label: t('sell_price'), copper } : undefined);

const flavourLines = (data: ItemTooltipData | undefined, spellText: (spellId: number) => string | undefined): Array<GameTooltipLine> =>
	data?.f && !describesUse(data, spellText) ? [{ left: `"${data.f}"`, tone: 'gold' }] : [];

// A group of lines, set apart by space from the one before.
const grouped = (spaced: GameTooltipLine['spaced'], lines: Array<GameTooltipLine>): Array<GameTooltipLine> =>
	lines.map((line, index) => (index === 0 ? { ...line, spaced } : line));

// What an enchant adds, for one the tooltip files do not name: its stats, such as "+7 Agility", or for one without, its
// name without the recipe's "Enchant Weapon - " (Crusader).
export const enchantText = (enchant: Enchant) => {
	const stats = statArrayOf(enchant.unitStats).flatMap((value, stat) =>
		value > 0 ? [t('stat', { value: Math.round(value), stat: translateStat(stat) })] : [],
	);
	if (enchant.weaponDamage > 0) stats.push(t('stat', { value: Math.round(enchant.weaponDamage), stat: t('weapon_damage') }));
	return stats.length ? stats.join(', ') : enchant.name.replace(/^Enchant [^-]+ - /, '');
};

/**
 * An item's tooltip in the game's order. The first group says what it is, with its damage, stats, enchant and classes. The
 * second holds the level and skills it asks for, its Equip and Use lines and its flavour text. Its set comes last.
 */
export const itemTooltip = (input: ItemTooltipInput): ItemTooltipParts => {
	const { equipped, data } = input;
	const item = equipped.item;
	const stats = statLines(equipped, data?.w);
	const [slot, type] = slotParts(item);
	const base = [...headLines(equipped.ilvl, data, data ? data.u : Number(item.unique), slot, type), ...weaponLines(item), ...stats.white];
	if (equipped.enchant) {
		const name = input.enchantName ?? enchantText(equipped.enchant);
		const rate = equipped.enchant.procRate;
		base.push({ ...greenLine(t('enchanted', { name }), ratedOn(rate) ? procRateSegments(rate, input.versus) : []), icon: input.enchantIcon });
	}
	base.push(...classLines(item.classAllowlist, input.playerClass));
	const effects = [
		...requirementLines(item.reqLvl, data),
		...stats.green,
		...mobTypeLines(item, data?.m, input.versus),
		...spellLines(data, input.spellText, input.versus, item.procRate),
	];
	if (!data?.e?.length) effects.push(...areaLines(item, input.versus));
	effects.push(...flavourLines(data, input.spellText));
	return { lines: [...base, ...grouped('gap', effects), ...setLines(input)], price: sellPrice(data?.s) };
};

/** The tooltip of an item the item database does not hold, a consumable or an enchant's item: the parts the tooltips carry. */
export const otherItemTooltip = (data: ItemTooltipData, spellText: (spellId: number) => string | undefined, playerClass?: Class): ItemTooltipParts => {
	const slotKey = data.o ? INVENTORY_SLOT_KEYS[data.o] : undefined;
	let slot: string | undefined;
	let type: string | undefined;
	if (data.c && data.t) slot = t('container', { slots: data.c, type: data.t });
	else if (slotKey) {
		slot = t(`slots.${slotKey}`);
		if (data.o !== INVENTORY_TYPE_BACK) type = data.t;
	}
	return {
		lines: [
			// The game writes an item level only for what goes in a slot, which a potion does not.
			...headLines(data.o ? data.l : undefined, data, data.u, slot, type),
			...(data.d ? [{ left: t('ammo_dps', { dps: number(data.d) }) }] : []),
			...classLines(data.a ?? [], playerClass),
			...grouped('gap', [...requirementLines(data.r ?? 0, data), ...spellLines(data, spellText), ...flavourLines(data, spellText)]),
		],
		price: sellPrice(data.s),
	};
};
