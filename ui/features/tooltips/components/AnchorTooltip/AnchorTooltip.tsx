import { VersusTags } from '@features/gear/components/VersusTags';
import { getEmptySlotIconUrl } from '@features/gear/model/empty_slot_icons';
import { itemVersusChips, namesVersus } from '@features/gear/model/versus_state';
import { type AreaType, type Class, type EnchantType, ItemQuality, ItemSpec, type ItemType, type Target } from '@generated/proto/common';
import type { UIEnchant, UIItem, UIItemSource } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { ActionId } from '@sim/proto/action_id';
import { Database } from '@sim/proto/database';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { getEligibleItemSlots } from '@sim/proto/items';
import {
	loadedEnchantName,
	loadedItemTooltip,
	loadedSetTooltip,
	loadedSpellTooltip,
	renderTooltipHeader,
	renderTooltipText,
	sourceFromAnchor,
	type SpellTooltipData,
	subscribeTooltips,
	tooltipFromLink,
	type TooltipPlayer,
	type TooltipSegment,
	tooltipsVersion,
} from '@sim/proto/tooltips';
import { WOWHEAD_BASE_URL, wowheadIconUrl } from '@sim/proto/wowhead';
import { GameTooltip, type GameTooltipLine, type GameTooltipProps } from '@ui-kit/GameTooltip';
import { Pill } from '@ui-kit/Pill';
import { useEffect, useMemo, useState, useSyncExternalStore } from 'react';

import { hasHover, newTabKey } from '../../../../shared/pointer';
import { enchantText, itemTooltip, otherItemTooltip } from '../../model/item_tooltip';
import { sourceTooltip } from '../../model/source_tooltip';

export interface TooltipTalent {
	points: number;
	tree: string;
}

/** The targets and areas an item's versus chips match against. */
export interface TooltipEncounter {
	targets: ReadonlyArray<Target>;
	areaTypes: ReadonlyArray<AreaType>;
}

/** What a tooltip reads from around it: the player and the encounter. */
export interface TooltipSurroundings {
	reader: TooltipPlayer;
	/** The points in each talent of the player's class, by the talent's rank 1 spell, and the tree it sits in. */
	talents: ReadonlyMap<number, TooltipTalent>;
	/** The player's class, which greys out the other classes an item allows; none to grey out none. */
	playerClass?: Class;
	/** The items the player wears, which a set counts. */
	worn: ReadonlySet<number>;
	encounter: TooltipEncounter;
}

export type AnchorTarget =
	| { kind: 'source'; source: UIItemSource; itemId: number; pageUrl?: string }
	| { kind: 'item'; itemId: number; randomSuffix: number; enchant: number }
	| { kind: 'enchant'; effectId: number; spellId: number; itemId: number; type?: ItemType; enchantType?: EnchantType; pageUrl?: string }
	| { kind: 'spell'; spellId: number; buff: boolean; talent: boolean; pageUrl: string };

/** Nothing for an anchor that names nothing, so the tooltip does not open. */
export const anchorTarget = (anchor: Element | null | undefined): AnchorTarget | undefined => {
	const attribute = (name: string) => Number(anchor?.getAttribute(name)) || 0;
	const flag = (name: string) => anchor?.getAttribute(name) === 'true';
	// A marked anchor says what it shows; any other is a link to a spell's or an item's page.
	const link = anchor?.hasAttribute('data-tooltip-id') ? {} : tooltipFromLink(anchor?.getAttribute('href') ?? '');
	// A spell's or an enchant's tooltip links where its anchor does, so the two open one page: a talent's at its rank.
	const href = anchor?.getAttribute('href') ?? '';
	const anchorPage = href.startsWith(`${WOWHEAD_BASE_URL}/`) ? href : undefined;
	// A source link's href is the boss's, zone's or quest's page, or the item's own for a world drop.
	const source = sourceFromAnchor(anchor);
	if (source) return { kind: 'source', ...source, pageUrl: anchorPage };
	const itemId = attribute('data-item-tooltip') || link.itemId;
	if (itemId) return { kind: 'item', itemId, randomSuffix: attribute('data-item-suffix') || link.randomSuffix || 0, enchant: attribute('data-item-enchant') };
	const effectId = attribute('data-enchant-tooltip');
	if (effectId) {
		const [spellId, itemId, type, enchantType] = ['data-enchant-spell', 'data-enchant-item', 'data-enchant-type', 'data-enchant-enchant-type'].map(
			attribute,
		);
		return { kind: 'enchant', effectId, spellId, itemId, type, enchantType, pageUrl: anchorPage };
	}
	const spellId = attribute('data-spell-tooltip') || link.spellId;
	if (!spellId) return undefined;
	return { kind: 'spell', spellId, buff: flag('data-spell-buff'), talent: flag('data-spell-talent'), pageUrl: anchorPage ?? ActionId.makeSpellUrl(spellId) };
};

const iconOf = (data: { i?: string }) => (data.i ? wowheadIconUrl(data.i) : undefined);

/** The Wowhead page of what an anchor shows, which a Ctrl or ⌘ click on it opens: none for a source without a page. */
export const anchorPageUrl = (target: AnchorTarget): string | undefined => {
	switch (target.kind) {
		case 'item':
			// The page shows the item with its random suffix and enchant.
			return ActionId.makeItemUrl(target.itemId, target.randomSuffix, target.enchant);
		case 'enchant':
			// Without a link of its own, the page of the spell or item that applies the enchant.
			if (target.pageUrl) return target.pageUrl;
			return target.spellId ? ActionId.makeSpellUrl(target.spellId) : target.itemId ? ActionId.makeItemUrl(target.itemId) : undefined;
		default:
			return target.pageUrl;
	}
};

type TooltipFoot = Pick<GameTooltipProps, 'link' | 'hint'>;

// The pointer cannot reach a tooltip it hovers open, so there the foot names the click that opens the page instead.
const footOf = (pageUrl: string | undefined): TooltipFoot => {
	if (!pageUrl) return {};
	if (hasHover()) return { hint: i18n.t('wowhead_hint', { ns: 'tooltips', key: newTabKey() }) };
	return { link: { href: pageUrl, label: i18n.t('wowhead_link', { ns: 'tooltips' }) } };
};

interface SpellTooltipProps {
	spellId: number;
	buff: boolean;
	talent: boolean;
	foot: TooltipFoot;
	surroundings: TooltipSurroundings;
}

const SpellTooltip = ({ spellId, buff, talent, foot, surroundings }: SpellTooltipProps) => {
	const { reader, talents } = surroundings;
	const data = loadedSpellTooltip(spellId);
	if (!data) return null;

	if (talent && data.m) return <TalentTooltip data={data} maxPoints={data.m} talent={talents.get(spellId)} reader={reader} foot={foot} />;

	const showsBuff = buff && !!data.a?.length;
	const own: Array<TooltipSegment> | undefined = showsBuff ? data.a : data.d;
	const text = own ? renderTooltipText(own, reader) : '';
	const lines: Array<GameTooltipLine> = [
		...(showsBuff ? [] : renderTooltipHeader(data.h ?? [], reader).map(([left, right]) => ({ left, right }))),
		...(text ? [{ left: text, tone: 'gold' as const, spaced: 'gap' as const }] : []),
	];
	return <GameTooltip name={data.n} rank={data.r} iconUrl={iconOf(data)} lines={lines} {...foot} testId="spell-tooltip" />;
};

interface TalentTooltipProps {
	data: SpellTooltipData;
	maxPoints: number;
	/** The player's points in it and its tree; none for a talent of another class. */
	talent?: TooltipTalent;
	reader: TooltipPlayer;
	foot: TooltipFoot;
}

/** As the game shows a talent: the rank taken and its text, then the next rank's; at no points, the first rank's as the next. */
const TalentTooltip = ({ data, maxPoints, talent, reader, foot }: TalentTooltipProps) => {
	const points = talent?.points ?? 0;
	const atRank = (rank: number) => {
		const segments = data.x ? data.x[rank - 1] : data.d;
		return segments ? renderTooltipText(segments, reader) : '';
	};
	const lines: Array<GameTooltipLine> = [];
	if (points > 0) lines.push({ left: atRank(points), tone: 'gold', spaced: 'gap' });
	if (points < maxPoints && (points === 0 || data.x)) {
		lines.push({ left: i18n.t('next_rank', { ns: 'tooltips' }), spaced: 'gap' }, { left: atRank(points + 1), tone: 'gold' });
	}
	return (
		<GameTooltip
			name={data.n}
			subline={talent ? i18n.t('talent_in', { ns: 'tooltips', tree: talent.tree }) : i18n.t('talent', { ns: 'tooltips' })}
			iconUrl={iconOf(data)}
			points={{ taken: points, max: maxPoints }}
			lines={lines}
			{...foot}
			testId="talent-tooltip"
		/>
	);
};

interface ItemTooltipProps {
	itemId: number;
	randomSuffix: number;
	/** The enchant's effect id. */
	enchant: number;
	foot: TooltipFoot;
	surroundings: TooltipSurroundings;
}

const ItemTooltip = ({ itemId, randomSuffix, enchant, foot, surroundings }: ItemTooltipProps) => {
	const db = Database.getSync();
	// The suffix's stats join the item's own only in its dynamic stats.
	const equipped = useMemo(
		() => db.lookupItemSpec(ItemSpec.create({ id: itemId, randomSuffix, enchant }))?.withDynamicStats(),
		[db, itemId, randomSuffix, enchant],
	);
	if (!equipped) return <OtherItemTooltip itemId={itemId} surroundings={surroundings} foot={foot} />;
	return <EquippedItemTooltip equipped={equipped} surroundings={surroundings} foot={foot} />;
};

interface EquippedItemTooltipProps {
	equipped: EquippedItem;
	surroundings: TooltipSurroundings;
	foot: TooltipFoot;
}

const EquippedItemTooltip = ({ equipped, surroundings, foot }: EquippedItemTooltipProps) => {
	const { reader, playerClass, worn, encounter } = surroundings;
	const db = Database.getSync();
	const item = equipped.item;
	const fetchedIcon = useItemIconName(item.id);
	const versus = namesVersus(item) ? itemVersusChips(item, encounter.targets, encounter.areaTypes) : undefined;
	const { lines, price } = itemTooltip({
		equipped,
		data: loadedItemTooltip(item.id),
		set: item.setId ? loadedSetTooltip(item.setId) : undefined,
		setRates: item.setId ? db.getSetBonusProcRates().filter(rate => rate.setId === item.setId) : undefined,
		worn,
		playerClass,
		// The text greys out what no target matches only with the player's values; the chips show it either way.
		versus: playerClass !== undefined ? versus : undefined,
		enchantName: equipped.enchant ? loadedEnchantName(equipped.enchant.effectId) : undefined,
		enchantIcon: equipped.enchant ? enchantIconOf(equipped.enchant) : undefined,
		itemName: id => db.getItemById(id)?.name ?? loadedItemTooltip(id)?.n ?? '',
		spellText: spellId => spellTextOf(spellId, reader),
	});
	const name = equipped.randomSuffix ? `${item.name} ${equipped.randomSuffix.name}` : item.name;
	return (
		<GameTooltip
			name={name}
			quality={item.quality}
			iconUrl={itemIconOf(item, fetchedIcon)}
			lines={lines}
			price={price}
			footTags={versus ? <VersusTags tags={versus} /> : undefined}
			{...foot}
			testId="item-tooltip"
		/>
	);
};

const SourceTooltip = ({ source, itemId, foot }: { source: UIItemSource; itemId: number; foot: TooltipFoot }) => {
	const parts = sourceTooltip({ source, itemId, db: Database.getSync(), recipeSkill: spellId => loadedSpellTooltip(spellId)?.k });
	if (!parts) return null;
	return (
		<GameTooltip
			name={parts.name}
			subline={parts.subline}
			tags={
				parts.tags.length ? (
					<>
						{parts.tags.map(tag => (
							<Pill key={tag} size="xs" rounded="xs" testId="source-tooltip-tag">
								{tag}
							</Pill>
						))}
					</>
				) : undefined
			}
			lines={parts.lines}
			{...foot}
			testId="source-tooltip"
		/>
	);
};

// The icon the game files give a spell without one of its own, as a scope's enchant spell.
const PLACEHOLDER_ICON = 'temp';

const firstIconUrl = (names: ReadonlyArray<string | undefined>) => {
	const icon = names.find(name => name && name !== PLACEHOLDER_ICON);
	return icon ? wowheadIconUrl(icon) : undefined;
};

// The icon name the database fetches for an item the tooltip files and the database lack, as the gear list shows it.
const fetchedIconNames = new Map<number, string>();

const useItemIconName = (itemId: number) => {
	const [, setFetched] = useState(0);
	useEffect(() => {
		if (fetchedIconNames.has(itemId)) return;
		let current = true;
		Database.getItemIconData(itemId)
			.then(data => {
				fetchedIconNames.set(itemId, data.icon);
				if (current) setFetched(count => count + 1);
			})
			.catch(console.error);
		return () => {
			current = false;
		};
	}, [itemId]);
	return fetchedIconNames.get(itemId);
};

/** An item's icon from the tooltip files, else the database's own or fetched one, else the picture of the empty slot it goes in. */
const itemIconOf = (item: UIItem, fetched?: string) => {
	const icon = firstIconUrl([loadedItemTooltip(item.id)?.i, item.icon, fetched]);
	if (icon) return icon;
	const [slot] = getEligibleItemSlots(item);
	return slot === undefined ? undefined : getEmptySlotIconUrl(slot);
};

/** An enchant's icon: that of the spell or item that applies it, else the database's own. */
const enchantIconOf = (enchant: UIEnchant) =>
	firstIconUrl([loadedSpellTooltip(enchant.spellId)?.i, enchant.itemId ? loadedItemTooltip(enchant.itemId)?.i : undefined, enchant.icon]);

const spellTextOf = (spellId: number, reader: TooltipPlayer) => {
	const segments = loadedSpellTooltip(spellId)?.d;
	return segments?.length ? renderTooltipText(segments, reader) : undefined;
};

/** An item the item database does not hold, a consumable or an enchant's item, from the tooltips alone. */
interface OtherItemTooltipProps {
	itemId: number;
	surroundings: TooltipSurroundings;
	foot: TooltipFoot;
}

const OtherItemTooltip = ({ itemId, surroundings, foot }: OtherItemTooltipProps) => {
	const { reader, playerClass } = surroundings;
	const data = loadedItemTooltip(itemId);
	if (!data?.n) return null;
	const { lines, price } = otherItemTooltip(data, spellId => spellTextOf(spellId, reader), playerClass);
	return (
		<GameTooltip
			name={data.n}
			quality={data.q ?? ItemQuality.ItemQualityJunk}
			iconUrl={iconOf(data)}
			lines={lines}
			price={price}
			{...foot}
			testId="item-tooltip"
		/>
	);
};

interface EnchantTooltipProps {
	effectId: number;
	spellId: number;
	itemId: number;
	/** The slot type of the row to show, where rows share the effect, spell and item, as a chest and a bracer enchant can. */
	type?: ItemType;
	/** With type, where rows share it too, as a shield and a two-handed weapon enchant can. */
	enchantType?: EnchantType;
	foot: TooltipFoot;
	surroundings: TooltipSurroundings;
}

/** An enchant: its name, what it adds, and the text of the spell or item that applies it. */
const EnchantTooltip = ({ effectId, spellId, itemId, type, enchantType, foot, surroundings }: EnchantTooltipProps) => {
	const { reader } = surroundings;
	const rows = Database.getSync().getEnchantsByEffectId(effectId);
	const appliedBy = (row: UIEnchant) => row.spellId === spellId && row.itemId === itemId;
	const enchant =
		rows.find(row => appliedBy(row) && row.type === type && row.enchantType === (enchantType ?? 0)) ??
		rows.find(row => appliedBy(row) && row.type === type) ??
		rows.find(appliedBy) ??
		rows[0];
	if (!enchant) return null;
	const itemText = enchant.itemId ? loadedItemTooltip(enchant.itemId)?.e?.find(([trigger]) => trigger === 0) : undefined;
	// Where the enchant's own spell has no text, the craft that puts it on has, as Fiery Weapon's does.
	const text =
		spellTextOf(enchant.spellId, reader) ??
		(itemText && spellTextOf(itemText[1], reader)) ??
		enchant.applySpellIds.map(id => spellTextOf(id, reader)).find(Boolean);
	return (
		<GameTooltip
			name={enchant.name}
			quality={enchant.quality}
			iconUrl={enchantIconOf(enchant)}
			lines={[
				{ left: loadedEnchantName(enchant.effectId) ?? enchantText(enchant), tone: 'green' },
				...(text ? [{ left: text, tone: 'gold' as const, spaced: 'gap' as const }] : []),
			]}
			{...foot}
			testId="enchant-tooltip"
		/>
	);
};

export interface AnchorTooltipProps {
	target: AnchorTarget;
	surroundings: TooltipSurroundings;
}

/**
 * The game tooltip of a spell, talent, item, enchant or item source, from the loaded tooltip files and the database. It
 * renders again when a tooltip file arrives, since an id the first file lacks waits for the second.
 */
export const AnchorTooltip = ({ target, surroundings }: AnchorTooltipProps) => {
	useSyncExternalStore(subscribeTooltips, tooltipsVersion);
	const foot = footOf(anchorPageUrl(target));
	switch (target.kind) {
		case 'source':
			return <SourceTooltip source={target.source} itemId={target.itemId} foot={foot} />;
		case 'item':
			return <ItemTooltip itemId={target.itemId} randomSuffix={target.randomSuffix} enchant={target.enchant} foot={foot} surroundings={surroundings} />;
		case 'enchant':
			return (
				<EnchantTooltip
					effectId={target.effectId}
					spellId={target.spellId}
					itemId={target.itemId}
					type={target.type}
					enchantType={target.enchantType}
					foot={foot}
					surroundings={surroundings}
				/>
			);
		case 'spell':
			return <SpellTooltip spellId={target.spellId} buff={target.buff} talent={target.talent} foot={foot} surroundings={surroundings} />;
	}
};
