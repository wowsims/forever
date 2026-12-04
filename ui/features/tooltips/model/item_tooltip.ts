import { chipName, type VersusChip, versusStatLines } from '@features/gear/model/versus_state';
import { ArmorType, Class, HandType, ItemType, type MobType, RangedWeaponType, SpellSchool, Stat, WeaponType } from '@generated/proto/common';
import { RepLevel, type UIEnchant as Enchant, type UIItem as Item } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { translateArmorType, translateRangedWeaponType, translateSpellSchool, translateStat, translateWeaponType } from '@i18n/localization';
import {
	BLOCK_RATING_PER_BLOCK_PERCENT,
	CRIT_RATING_PER_CRIT_PERCENT,
	DEFENSE_RATING_PER_DEFENSE_LEVEL,
	DODGE_RATING_PER_DODGE_PERCENT,
	HASTE_RATING_PER_HASTE_PERCENT,
	HIT_RATING_PER_HIT_PERCENT,
	PARRY_RATING_PER_PARRY_PERCENT,
} from '@sim/constants/mechanics';
import { PlayerClasses } from '@sim/player/classes';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { classNames, REP_LEVEL_NAMES } from '@sim/proto/names';
import type { ItemTooltipData, SetTooltipData } from '@sim/proto/tooltips';
import { textClassNameForClass } from '@sim/proto/utils';
import type { GameTooltipLine, GameTooltipSegment } from '@ui-kit/GameTooltip';

/** A short tag in the header, with the game's full wording. */
export interface ItemTooltipLabel {
	text: string;
	title: string;
}

/** An item's tooltip: what its header shows, the lines below it, and what its foot shows: the price and the link. */
export interface ItemTooltipParts {
	/** What the item is: its slot, or a bag's size. */
	subline?: string;
	/** Its armor or weapon type, at the right of the slot as the game writes it. */
	sublineRight?: string;
	/** Its item level and the level it asks for. */
	note?: string;
	/** How it binds and how many the player may wear. */
	labels: Array<ItemTooltipLabel>;
	/** The price a vendor pays, in copper. */
	money?: number;
	lines: Array<GameTooltipLine>;
}

export interface ItemTooltipInput {
	equipped: EquippedItem;
	data?: ItemTooltipData;
	set?: SetTooltipData;
	/** The items the player wears, which the set counts. */
	worn: ReadonlySet<number>;
	/** The player's class, which greys out the other classes an item allows; none to grey out none. */
	playerClass?: Class;
	/** The item's versus chips against the encounter, which grey out what no target matches; none to grey out nothing. */
	versus?: ReadonlyArray<VersusChip>;
	/** The type of a set piece, which puts the variants of one piece on one line. */
	itemType: (itemId: number) => ItemType | undefined;
	/** The applied enchant as the game names it on the item, and its icon. */
	enchantName?: string;
	enchantIcon?: string;
	itemName: (itemId: number) => string;
	/** A spell's text worked out for the player; nothing for a spell without text. */
	spellText: (spellId: number) => string | undefined;
}

const t = (key: string, values: Record<string, unknown> = {}): string => i18n.t(key, { ns: 'tooltips', defaultValue: key, ...values });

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

const WHITE_STATS = [
	Stat.StatStrength,
	Stat.StatAgility,
	Stat.StatStamina,
	Stat.StatIntellect,
	Stat.StatSpirit,
	Stat.StatArcaneResistance,
	Stat.StatFireResistance,
	Stat.StatFrostResistance,
	Stat.StatNatureResistance,
	Stat.StatShadowResistance,
];

// The ratings the game writes as a share of a percent: 14 crit rating is 1%.
const PERCENT_STATS: Array<[Stat, string, number]> = [
	[Stat.StatHitRating, 'hit', HIT_RATING_PER_HIT_PERCENT],
	[Stat.StatCritRating, 'crit', CRIT_RATING_PER_CRIT_PERCENT],
	[Stat.StatHasteRating, 'haste', HASTE_RATING_PER_HASTE_PERCENT],
	[Stat.StatDodgeRating, 'dodge', DODGE_RATING_PER_DODGE_PERCENT],
	[Stat.StatParryRating, 'parry', PARRY_RATING_PER_PARRY_PERCENT],
	[Stat.StatBlockRating, 'block', BLOCK_RATING_PER_BLOCK_PERCENT],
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

const OTHER_STATS = [Stat.StatExpertiseRating, Stat.StatArmorPenetration, Stat.StatHealth, Stat.StatMana];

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

// The lines the game writes for an item's bonus stats: the armor, a shield's block, the primary stats and
// resistances in white, the rest as green Equip lines, which the game writes below the requirements. An attack power
// bonus is melee and ranged both (item stat 38), so the ranged line carries only a ranged bonus beyond it. Spell damage
// also heals, so healing above it shares its line, as the game writes both, and healing alone takes a line of its own.
const statLines = (equipped: EquippedItem): { white: Array<GameTooltipLine>; green: Array<GameTooltipLine> } => {
	const stats = equipped.calcStats();
	const value = (stat: Stat) => stats.getStat(stat);
	const white: Array<GameTooltipLine> = [];
	const green: Array<GameTooltipLine> = [];
	const armor = value(Stat.StatArmor) + value(Stat.StatBonusArmor);
	if (armor > 0) white.push({ left: t('armor', { armor: Math.round(armor) }) });
	const shield = equipped.item.weaponType === WeaponType.WeaponTypeShield;
	if (shield && value(Stat.StatBlockValue) > 0) white.push({ left: t('block', { value: Math.round(value(Stat.StatBlockValue)) }) });
	for (const stat of WHITE_STATS) {
		if (value(stat) > 0) white.push({ left: t('stat', { value: Math.round(value(stat)), stat: translateStat(stat) }) });
	}

	const equip = (key: string, values: Record<string, unknown>) => green.push({ left: t('equip', { text: t(`equip_stats.${key}`, values) }), tone: 'green' });
	for (const [stat, key, perPercent] of PERCENT_STATS) {
		if (value(stat) > 0) equip(key, { value: percent(value(stat) / perPercent) });
	}
	if (value(Stat.StatDefenseRating) > 0) equip('defense', { value: number(value(Stat.StatDefenseRating) / DEFENSE_RATING_PER_DEFENSE_LEVEL) });
	const attackPower = value(Stat.StatAttackPower);
	if (attackPower > 0) equip('attack_power', { value: Math.round(attackPower) });
	if (value(Stat.StatRangedAttackPower) > attackPower) equip('ranged_attack_power', { value: Math.round(value(Stat.StatRangedAttackPower) - attackPower) });
	if (value(Stat.StatFeralAttackPower) > 0) equip('feral_attack_power', { value: Math.round(value(Stat.StatFeralAttackPower)) });
	const spellDamage = value(Stat.StatSpellDamage);
	const healing = value(Stat.StatHealingPower);
	if (spellDamage > 0 && healing > spellDamage) equip('healing_and_damage', { healing: Math.round(healing), damage: Math.round(spellDamage) });
	else if (spellDamage > 0) equip('spell_damage', { value: Math.round(spellDamage) });
	for (const [stat, school] of SCHOOL_STATS) {
		if (value(stat) > 0) equip('school_damage', { value: Math.round(value(stat)), school: translateSpellSchool(school) });
	}
	if (spellDamage <= 0 && healing > 0) equip('healing', { value: Math.round(healing) });
	if (value(Stat.StatMP5) > 0) equip('mp5', { value: number(value(Stat.StatMP5)) });
	if (!shield && value(Stat.StatBlockValue) > 0) equip('block_value', { value: Math.round(value(Stat.StatBlockValue)) });
	if (value(Stat.StatSpellPiercing) > 0) equip('spell_piercing', { value: Math.round(value(Stat.StatSpellPiercing)) });
	for (const stat of OTHER_STATS) {
		if (value(stat) > 0) equip('other', { value: Math.round(value(stat)), stat: translateStat(stat) });
	}
	return { white, green };
};

// The binding and the unique count as tags, such as "BoP" and "Unique-Eq.", with the game's words as their titles.
const labels = (data: ItemTooltipData | undefined, unique: number | undefined): Array<ItemTooltipLabel> => {
	const out: Array<ItemTooltipLabel> = [];
	const bindingKey = data?.b ? BINDING_KEYS[data.b] : undefined;
	if (bindingKey) out.push({ text: t(`binding_short.${bindingKey}`), title: t(`binding.${bindingKey}`) });
	if (unique && unique < 0) out.push({ text: t('unique_equipped_short'), title: t('unique_equipped') });
	else if (unique) {
		const text = unique > 1 ? t('unique_count', { n: unique }) : t('unique');
		out.push({ text, title: text });
	}
	return out;
};

const joined = (parts: ReadonlyArray<string | undefined>) => parts.filter(Boolean).join(' · ') || undefined;

// "Item Level 63 · Requires Level 60", either part left out when the item has none.
const levelNote = (itemLevel: number | undefined, level: number) =>
	joined([itemLevel ? t('item_level', { ilvl: itemLevel }) : undefined, level > 1 ? t('requires_level', { level }) : undefined]);

// "Undead and Demon", in the language's own list.
const listOf = (names: ReadonlyArray<string>) => new Intl.ListFormat(i18n.language || 'en', { type: 'conjunction' }).format(names);

const offFor = (versus: ReadonlyArray<VersusChip> | undefined, kind: VersusChip['kind'], values: ReadonlyArray<number>) => {
	const chips = versus?.filter(chip => chip.kind === kind && values.includes(chip.value)) ?? [];
	return chips.length > 0 && chips.every(chip => chip.state === 'off');
};

// The bonus an item gives against a mob type or in an area, written as an Equip line, for an item whose game files give
// it no spell to say so. It greys out when no target matches.
const versusLines = (item: Item, versus: ReadonlyArray<VersusChip> | undefined): Array<GameTooltipLine> => {
	const scaling = item.scalingOptions[0];
	if (!scaling) return [];
	// Mob types that give the same stats share a line, "against Undead and Demon", as the game writes them.
	const byStats = new Map<string, { stats: string; mobTypes: Array<MobType> }>();
	for (const entry of scaling.mobTypeStats) {
		const stats = versusStatsText(entry.stats);
		const line = byStats.get(stats) ?? byStats.set(stats, { stats, mobTypes: [] }).get(stats)!;
		line.mobTypes.push(...entry.mobTypes);
	}
	return [
		...[...byStats.values()].map(({ stats, mobTypes }) => ({
			left: t('versus_equip', { stats, targets: listOf(mobTypes.map(value => chipName({ kind: 'mobType', value }))) }),
			tone: offFor(versus, 'mobType', mobTypes) ? ('grey' as const) : ('green' as const),
		})),
		...scaling.areaStats.map(entry => ({
			left: t('versus_equip_area', { stats: versusStatsText(entry.stats), area: chipName({ kind: 'area', value: entry.areaType }) }),
			tone: offFor(versus, 'area', [entry.areaType]) ? ('grey' as const) : ('green' as const),
		})),
	];
};

// An attack power bonus is melee and ranged both, so the ranged one is written only beyond it, as on the item's own stats.
const versusStatsText = (stats: { [key: number]: number }) => {
	const shown = { ...stats };
	if ((shown[Stat.StatRangedAttackPower] ?? 0) <= (shown[Stat.StatAttackPower] ?? 0)) delete shown[Stat.StatRangedAttackPower];
	return versusStatLines(shown).join(', ');
};

const escapeRegExp = (text: string) => text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

// A spell line's sentences, the one naming a mob type, family or area no target matches greyed out, such as Ironfoe's
// "Attacks against Orcs are 2 times as likely to activate this effect."; nothing when no sentence greys.
const versusSegments = (text: string, versus: ReadonlyArray<VersusChip> | undefined): Array<GameTooltipSegment> | undefined => {
	if (!versus?.length) return undefined;
	const names = (state: (chip: VersusChip) => boolean) => versus.filter(state).map(chip => new RegExp(`\\b${escapeRegExp(chipName(chip))}`, 'i'));
	const off = names(chip => chip.state === 'off');
	const live = names(chip => chip.state !== 'off');
	const sentences = text.split(/(?<=[.!?])\s+/);
	const segments = sentences.map((sentence, index) => ({
		text: index < sentences.length - 1 ? `${sentence} ` : sentence,
		muted: off.some(name => name.test(sentence)) && !live.some(name => name.test(sentence)),
	}));
	return segments.some(segment => segment.muted) ? segments : undefined;
};

// What the item asks of the player besides a level, which the header shows, in the game's order: the classes, each in
// its colour, a profession's skill, a standing.
const requirementLines = (classes: ReadonlyArray<Class>, data: ItemTooltipData | undefined, playerClass?: Class): Array<GameTooltipLine> => {
	const lines: Array<GameTooltipLine> = [];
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
	if (names.length) lines.push({ left: t('classes'), segments: names });
	if (data?.k) lines.push({ left: data.k.r ? t('requires_skill', { skill: data.k.n, rank: data.k.r }) : t('requires', { name: data.k.n }) });
	if (data?.g) {
		const standing = REP_LEVEL_NAMES[((data.g.r ?? 0) + 1) as RepLevel];
		lines.push({ left: t('requires_reputation', { faction: data.g.n, standing }) });
	}
	return lines;
};

const spellLines = (
	data: ItemTooltipData | undefined,
	spellText: (spellId: number) => string | undefined,
	versus?: ReadonlyArray<VersusChip>,
): Array<GameTooltipLine> =>
	(data?.e ?? []).flatMap(([trigger, spellId, cooldownMs, charges]) => {
		const text = spellText(spellId);
		if (!text) return [];
		const lines: Array<GameTooltipLine> = [];
		const cooldown = trigger === 0 && cooldownMs > 0 ? ` ${t('cooldown', { time: cooldownText(cooldownMs) })}` : '';
		const full = t(trigger === 0 ? 'use' : trigger === 2 ? 'chance_on_hit' : 'equip', { text }) + cooldown;
		const segments = versusSegments(full, versus);
		lines.push(segments ? { segments, tone: 'green' } : { left: full, tone: 'green' });
		if (charges) lines.push({ left: t('charges', { n: charges }) });
		return lines;
	});

// The slots an item fills alone. Some sets hold two or three variants of a piece for one of them, of which the player
// wears one, as Battlegear of Heroism's Legplates and Legguards.
const ONE_ITEM_SLOTS = new Set([
	ItemType.ItemTypeHead,
	ItemType.ItemTypeNeck,
	ItemType.ItemTypeShoulder,
	ItemType.ItemTypeBack,
	ItemType.ItemTypeChest,
	ItemType.ItemTypeWrist,
	ItemType.ItemTypeHands,
	ItemType.ItemTypeWaist,
	ItemType.ItemTypeLegs,
	ItemType.ItemTypeFeet,
]);

const pieceGroups = (pieces: ReadonlyArray<number>, itemType: (itemId: number) => ItemType | undefined) => {
	const groups: Array<Array<number>> = [];
	const bySlot = new Map<ItemType, Array<number>>();
	for (const id of pieces) {
		const type = itemType(id);
		if (type === undefined || !ONE_ITEM_SLOTS.has(type)) {
			groups.push([id]);
			continue;
		}
		const group = bySlot.get(type);
		if (group) group.push(id);
		else {
			bySlot.set(type, [id]);
			groups.push(bySlot.get(type)!);
		}
	}
	return groups;
};

// One piece's variants on one line, the words they share written once: "Legplates / Legguards of Heroism".
const variantSegments = (names: ReadonlyArray<string>, lit: ReadonlyArray<boolean>): Array<GameTooltipSegment> => {
	const words = names.map(name => name.split(' '));
	const shortest = Math.min(...words.map(name => name.length));
	const same = (at: (name: Array<string>) => string) => words.every(name => at(name) === at(words[0]));
	let prefix = 0;
	while (prefix < shortest - 1 && same(name => name[prefix])) prefix++;
	let suffix = 0;
	while (suffix < shortest - 1 - prefix && same(name => name[name.length - 1 - suffix])) suffix++;
	// The words the variants share are lit with the worn one, so the worn piece reads whole.
	const shared = lit.some(Boolean) ? ('yellow' as const) : undefined;
	const segments: Array<GameTooltipSegment> = [];
	if (prefix) segments.push({ text: `${words[0].slice(0, prefix).join(' ')} `, tone: shared });
	words.forEach((name, index) => {
		if (index > 0) segments.push({ text: ' / ' });
		segments.push({ text: name.slice(prefix, name.length - suffix).join(' '), tone: lit[index] ? 'yellow' : undefined });
	});
	if (suffix) segments.push({ text: ` ${words[0].slice(words[0].length - suffix).join(' ')}`, tone: shared });
	return segments;
};

// A set as the game lays it out: a blank line, its name with the count worn and each piece, lit when worn, then a
// blank line and the bonuses, green without their count once active and grey with it until then.
const setLines = ({ set, worn, itemName, itemType, spellText }: ItemTooltipInput): Array<GameTooltipLine> => {
	if (!set) return [];
	const groups = pieceGroups(set.p, itemType);
	const count = groups.filter(group => group.some(id => worn.has(id))).length;
	const lines: Array<GameTooltipLine> = [{ left: t('set', { name: set.n, worn: count, total: groups.length }), tone: 'gold', spaced: true }];
	for (const group of groups) {
		if (group.length === 1) lines.push({ left: itemName(group[0]), tone: worn.has(group[0]) ? 'yellow' : 'grey', indent: true });
		else
			lines.push({
				segments: variantSegments(
					group.map(itemName),
					group.map(id => worn.has(id)),
				),
				tone: 'grey',
				indent: true,
			});
	}
	const pieceLines = lines.length;
	for (const [pieces, spellId] of set.b) {
		const text = spellText(spellId);
		if (!text) continue;
		const active = count >= pieces;
		lines.push({
			left: active ? t('set_bonus_active', { text }) : t('set_bonus', { count: pieces, text }),
			tone: active ? 'green' : 'grey',
			spaced: lines.length === pieceLines,
		});
	}
	return lines;
};

const flavourLines = (data: ItemTooltipData | undefined): Array<GameTooltipLine> => (data?.f ? [{ left: `"${data.f}"`, tone: 'gold' }] : []);

// Each group of lines starts on its own, set apart by space from the one before.
const grouped = (...groups: Array<Array<GameTooltipLine>>): Array<GameTooltipLine> =>
	groups.flatMap(group => group.map((line, index) => (index === 0 ? { ...line, spaced: true } : line)));

// What an enchant adds, for one the tooltip files do not name: its stats, such as "+7 Agility", or for one without, its
// name without the recipe's "Enchant Weapon - " (Crusader).
export const enchantText = (enchant: Enchant) => {
	const stats = enchant.stats.flatMap((value, stat) => (value > 0 ? [t('stat', { value: Math.round(value), stat: translateStat(stat) })] : []));
	if (enchant.weaponDamage > 0) stats.push(t('stat', { value: Math.round(enchant.weaponDamage), stat: t('weapon_damage') }));
	return stats.length ? stats.join(', ') : enchant.name.replace(/^Enchant [^-]+ - /, '');
};

/**
 * An item's tooltip. The header holds what it is, its item level and the level it asks for; the lines hold, each
 * group set apart, its damage, stats, enchant and requirements, then its Equip and Use lines, then its set, then its
 * flavour text; the foot holds its price and its link.
 */
export const itemTooltip = (input: ItemTooltipInput): ItemTooltipParts => {
	const { equipped, data } = input;
	const item = equipped.item;
	const stats = statLines(equipped);
	const base = [...weaponLines(item), ...stats.white];
	if (equipped.enchant) {
		const name = input.enchantName ?? enchantText(equipped.enchant);
		base.push({ left: t('enchanted', { name }), tone: 'green', icon: input.enchantIcon });
	}
	base.push(...requirementLines(item.classAllowlist, data, input.playerClass));
	const effects = [...stats.green, ...spellLines(data, input.spellText, input.versus)];
	if (!data?.e?.length) effects.push(...versusLines(item, input.versus));
	const [slot, type] = slotParts(item);
	return {
		subline: slot,
		sublineRight: type,
		note: levelNote(equipped.ilvl, item.reqLvl),
		labels: labels(data, data ? data.u : Number(item.unique)),
		money: data?.s,
		lines: grouped(base, effects, setLines(input), flavourLines(data)),
	};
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
		subline: slot,
		sublineRight: type,
		// The game writes an item level only for what goes in a slot, which a potion does not.
		note: levelNote(data.o ? data.l : undefined, data.r ?? 0),
		labels: labels(data, data.u),
		money: data.s,
		lines: grouped(
			[...(data.d ? [{ left: t('ammo_dps', { dps: number(data.d) }) }] : []), ...requirementLines(data.a ?? [], data, playerClass)],
			spellLines(data, spellText),
			flavourLines(data),
		),
	};
};
