import { VersusTags } from '@features/gear/components/VersusTags';
import { getEmptySlotIconUrl } from '@features/gear/model/empty_slot_icons';
import { itemVersusChips, namesVersus } from '@features/gear/model/versus_state';
import { type AreaType, type Class, ItemQuality, ItemSpec, type Target } from '@generated/proto/common';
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
	tooltipPlayer,
	type TooltipSegment,
	tooltipsVersion,
} from '@sim/proto/tooltips';
import { WOWHEAD_BASE_URL, wowheadIconUrl } from '@sim/proto/wowhead';
import { GameTooltip, type GameTooltipLine, type GameTooltipProps } from '@ui-kit/GameTooltip';
import { Pill } from '@ui-kit/Pill';
import { type ReactNode, useEffect, useMemo, useState, useSyncExternalStore } from 'react';

import { enchantText, itemTooltip, type ItemTooltipLabel, otherItemTooltip } from '../../model/item_tooltip';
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

/** What a tooltip reads from around it: the player, the encounter and the control in its header. */
export interface TooltipSurroundings {
	reader: TooltipPlayer;
	/** The points in each talent of the player's class, by the talent's rank 1 spell, and the tree it sits in. */
	talents: ReadonlyMap<number, TooltipTalent>;
	/** The player's class, which greys out the other classes an item allows; none to grey out none. */
	playerClass?: Class;
	/** The items the player wears, which a set counts. */
	worn: ReadonlySet<number>;
	/** Without one, an item's versus chips show what it names, none of them on or off. */
	encounter?: TooltipEncounter;
	/** A control in the header of a spell's, talent's, item's or enchant's tooltip. */
	action?: ReactNode;
}

/** The game files' values alone: no player, no talents, no gear and no encounter. Kept for the planned embed widget. */
export const STATIC_SURROUNDINGS: TooltipSurroundings = {
	reader: tooltipPlayer(undefined, undefined, new Map()),
	talents: new Map(),
	worn: new Set(),
};

export type AnchorTarget =
	| { kind: 'source'; source: UIItemSource; itemId: number; pageUrl?: string }
	| { kind: 'item'; itemId: number; randomSuffix: number; enchant: number }
	| { kind: 'enchant'; effectId: number; spellId: number; itemId: number; pageUrl?: string }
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
	if (effectId) return { kind: 'enchant', effectId, spellId: attribute('data-enchant-spell'), itemId: attribute('data-enchant-item'), pageUrl: anchorPage };
	const spellId = attribute('data-spell-tooltip') || link.spellId;
	if (!spellId) return undefined;
	return { kind: 'spell', spellId, buff: flag('data-spell-buff'), talent: flag('data-spell-talent'), pageUrl: anchorPage ?? ActionId.makeSpellUrl(spellId) };
};

const iconOf = (data: SpellTooltipData) => (data.i ? wowheadIconUrl(data.i) : undefined);

const wowheadLink = (href: string) => ({ href, label: i18n.t('wowhead_link', { ns: 'tooltips' }) });

interface SpellTooltipProps {
	spellId: number;
	buff: boolean;
	talent: boolean;
	pageUrl: string;
	surroundings: TooltipSurroundings;
}

const SpellTooltip = ({ spellId, buff, talent, pageUrl, surroundings }: SpellTooltipProps) => {
	const { reader, talents, action } = surroundings;
	const data = loadedSpellTooltip(spellId);
	if (!data) return null;

	if (talent && data.m)
		return <TalentTooltip data={data} maxPoints={data.m} talent={talents.get(spellId)} reader={reader} action={action} pageUrl={pageUrl} />;

	const showsBuff = buff && !!data.a?.length;
	const own: Array<TooltipSegment> | undefined = showsBuff ? data.a : data.d;
	const text = own ? renderTooltipText(own, reader) : '';
	const lines: Array<GameTooltipLine> = [
		...(showsBuff ? [] : renderTooltipHeader(data.h ?? [], reader).map(([left, right]) => ({ left, right }))),
		...(text ? [{ left: text, tone: 'gold' as const }] : []),
	];
	return <GameTooltip name={data.n} rank={data.r} iconUrl={iconOf(data)} action={action} lines={lines} link={wowheadLink(pageUrl)} testId="spell-tooltip" />;
};

interface TalentTooltipProps {
	data: SpellTooltipData;
	maxPoints: number;
	/** The player's points in it and its tree; none for a talent of another class. */
	talent?: TooltipTalent;
	reader: TooltipPlayer;
	action: ReactNode;
	pageUrl: string;
}

/** As the game shows a talent: the rank taken and its text, then the next rank's; at no points, the first rank's as the next. */
const TalentTooltip = ({ data, maxPoints, talent, reader, action, pageUrl }: TalentTooltipProps) => {
	const points = talent?.points ?? 0;
	const atRank = (rank: number) => {
		const segments = data.x ? data.x[rank - 1] : data.d;
		return segments ? renderTooltipText(segments, reader) : '';
	};
	const lines: Array<GameTooltipLine> = [];
	if (points > 0) lines.push({ left: atRank(points), tone: 'gold' });
	if (points < maxPoints && (points === 0 || data.x)) {
		lines.push({ left: i18n.t('next_rank', { ns: 'tooltips' }), spaced: points > 0 }, { left: atRank(points + 1), tone: 'gold' });
	}
	return (
		<GameTooltip
			name={data.n}
			subline={talent ? i18n.t('talent_in', { ns: 'tooltips', tree: talent.tree }) : i18n.t('talent', { ns: 'tooltips' })}
			iconUrl={iconOf(data)}
			points={{ taken: points, max: maxPoints }}
			action={action}
			lines={lines}
			link={wowheadLink(pageUrl)}
			testId="talent-tooltip"
		/>
	);
};

interface ItemTooltipProps {
	itemId: number;
	randomSuffix: number;
	/** The enchant's effect id. */
	enchant: number;
	surroundings: TooltipSurroundings;
}

const ItemTooltip = ({ itemId, randomSuffix, enchant, surroundings }: ItemTooltipProps) => {
	const db = Database.getSync();
	// The suffix's stats join the item's own only in its dynamic stats.
	const equipped = useMemo(
		() => db.lookupItemSpec(ItemSpec.create({ id: itemId, randomSuffix, enchant }))?.withDynamicStats(),
		[db, itemId, randomSuffix, enchant],
	);
	// The page shows the item with its random suffix and enchant.
	const link = wowheadLink(ActionId.makeItemUrl(itemId, randomSuffix, enchant));
	if (!equipped) return <OtherItemTooltip itemId={itemId} surroundings={surroundings} link={link} />;
	return <EquippedItemTooltip equipped={equipped} surroundings={surroundings} link={link} />;
};

interface EquippedItemTooltipProps {
	equipped: EquippedItem;
	surroundings: TooltipSurroundings;
	link: GameTooltipProps['link'];
}

const EquippedItemTooltip = ({ equipped, surroundings, link }: EquippedItemTooltipProps) => {
	const { reader, playerClass, worn, encounter, action } = surroundings;
	const db = Database.getSync();
	const item = equipped.item;
	const fetchedIcon = useItemIconName(item.id);
	const named = namesVersus(item);
	const versus = encounter && named ? itemVersusChips(item, encounter.targets, encounter.areaTypes) : undefined;
	// With no encounter to match, the chips show what the item names, none of them on or off: only STATIC_SURROUNDINGS
	// has none, for the planned embed widget.
	const tags = versus ?? (named ? itemVersusChips(item, [], []).map(({ kind, value }) => ({ kind, value })) : undefined);
	const parts = itemTooltip({
		equipped,
		data: loadedItemTooltip(item.id),
		set: item.setId ? loadedSetTooltip(item.setId) : undefined,
		worn,
		playerClass,
		// The text greys out what no target matches only with the player's values; the chips show it either way.
		versus: playerClass !== undefined ? versus : undefined,
		enchantName: equipped.enchant ? loadedEnchantName(equipped.enchant.effectId) : undefined,
		enchantIcon: equipped.enchant ? enchantIconOf(equipped.enchant) : undefined,
		itemName: id => db.getItemById(id)?.name ?? '',
		itemType: id => db.getItemById(id)?.type,
		spellText: spellId => spellTextOf(spellId, reader),
	});
	const name = equipped.randomSuffix ? `${item.name} ${equipped.randomSuffix.name}` : item.name;
	const { labels, ...shown } = parts;
	return (
		<GameTooltip
			{...shown}
			name={name}
			quality={item.quality}
			iconUrl={itemIconOf(item, fetchedIcon)}
			action={action}
			tags={headerTags(labels, tags ? <VersusTags tags={tags} /> : null)}
			link={link}
			testId="item-tooltip"
		/>
	);
};

const SourceTooltip = ({ source, itemId, pageUrl }: { source: UIItemSource; itemId: number; pageUrl?: string }) => {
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
			link={pageUrl ? wowheadLink(pageUrl) : undefined}
			testId="source-tooltip"
		/>
	);
};

/** The binding and unique tags, then any versus chips; nothing when there are none. */
const headerTags = (labels: ReadonlyArray<ItemTooltipLabel>, versus: ReactNode) =>
	labels.length || versus ? (
		<>
			{labels.map(label => (
				<Pill key={label.text} size="xs" rounded="xs" title={label.title} testId="item-tooltip-label">
					{label.text}
				</Pill>
			))}
			{versus}
		</>
	) : undefined;

// The icon the game files give a spell without one of its own, as a scope's enchant spell.
const PLACEHOLDER_ICON = 'temp';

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
	const icon = [loadedItemTooltip(item.id)?.i, item.icon, fetched].find(name => name && name !== PLACEHOLDER_ICON);
	if (icon) return wowheadIconUrl(icon);
	const [slot] = getEligibleItemSlots(item);
	return slot === undefined ? undefined : getEmptySlotIconUrl(slot);
};

/** An enchant's icon: that of the spell or item that applies it, else the database's own. */
const enchantIconOf = (enchant: UIEnchant) => {
	const icons = [loadedSpellTooltip(enchant.spellId)?.i, enchant.itemId ? loadedItemTooltip(enchant.itemId)?.i : undefined, enchant.icon];
	const icon = icons.find(name => name && name !== PLACEHOLDER_ICON);
	return icon ? wowheadIconUrl(icon) : undefined;
};

const spellTextOf = (spellId: number, reader: TooltipPlayer) => {
	const segments = loadedSpellTooltip(spellId)?.d;
	return segments?.length ? renderTooltipText(segments, reader) : undefined;
};

/** An item the item database does not hold, a consumable or an enchant's item, from the tooltips alone. */
interface OtherItemTooltipProps {
	itemId: number;
	surroundings: TooltipSurroundings;
	link: GameTooltipProps['link'];
}

const OtherItemTooltip = ({ itemId, surroundings, link }: OtherItemTooltipProps) => {
	const { reader, playerClass, action } = surroundings;
	const data = loadedItemTooltip(itemId);
	if (!data?.n) return null;
	const { labels, ...shown } = otherItemTooltip(data, spellId => spellTextOf(spellId, reader), playerClass);
	return (
		<GameTooltip
			name={data.n}
			quality={data.q ?? ItemQuality.ItemQualityJunk}
			iconUrl={data.i ? wowheadIconUrl(data.i) : undefined}
			{...shown}
			tags={headerTags(labels, null)}
			action={action}
			link={link}
			testId="item-tooltip"
		/>
	);
};

interface EnchantTooltipProps {
	effectId: number;
	spellId: number;
	itemId: number;
	/** The anchor's link; without one, the page of the spell or item that applies the enchant. */
	pageUrl?: string;
	surroundings: TooltipSurroundings;
}

/** An enchant: its name, what it adds, and the text of the spell or item that applies it. */
const EnchantTooltip = ({ effectId, spellId, itemId, pageUrl, surroundings }: EnchantTooltipProps) => {
	const { reader, action } = surroundings;
	const rows = Database.getSync().getEnchantsByEffectId(effectId);
	const enchant = rows.find(row => row.spellId === spellId && row.itemId === itemId) ?? rows[0];
	if (!enchant) return null;
	const itemText = enchant.itemId ? loadedItemTooltip(enchant.itemId)?.e?.find(([trigger]) => trigger === 0) : undefined;
	const text = spellTextOf(enchant.spellId, reader) ?? (itemText && spellTextOf(itemText[1], reader));
	return (
		<GameTooltip
			name={enchant.name}
			quality={enchant.quality}
			iconUrl={enchantIconOf(enchant)}
			action={action}
			lines={[
				{ left: loadedEnchantName(enchant.effectId) ?? enchantText(enchant), tone: 'green' },
				...(text ? [{ left: text, tone: 'gold' as const }] : []),
			]}
			link={wowheadLink(pageUrl ?? (enchant.spellId ? ActionId.makeSpellUrl(enchant.spellId) : ActionId.makeItemUrl(enchant.itemId)))}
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
	switch (target.kind) {
		case 'source':
			return <SourceTooltip source={target.source} itemId={target.itemId} pageUrl={target.pageUrl} />;
		case 'item':
			return <ItemTooltip itemId={target.itemId} randomSuffix={target.randomSuffix} enchant={target.enchant} surroundings={surroundings} />;
		case 'enchant':
			return (
				<EnchantTooltip
					effectId={target.effectId}
					spellId={target.spellId}
					itemId={target.itemId}
					pageUrl={target.pageUrl}
					surroundings={surroundings}
				/>
			);
		case 'spell':
			return <SpellTooltip spellId={target.spellId} buff={target.buff} talent={target.talent} pageUrl={target.pageUrl} surroundings={surroundings} />;
	}
};
