import { Faction } from '@generated/proto/common';
import { type DropSource, DungeonDifficulty, UIItem as Item, UIItem_FactionRestriction, UIItemSource as ItemSourceEntry } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { ActionId } from '@sim/proto/action_id';
import { difficultyNames, professionNames, REP_LEVEL_NAMES } from '@sim/proto/names';
import { sourceTooltipAnchor } from '@sim/proto/tooltips';
import type { Sim } from '@sim/sim';
import { GameAnchor } from '@ui-kit/GameAnchor';
import type { ReactNode } from 'react';

import { MoreSourcesPopover } from '../MoreSourcesPopover';

export interface ItemSourceProps {
	/** An enchant passes its own item's id and its sources, and has no faction restriction. */
	item: Pick<Item, 'id' | 'sources'> & Partial<Pick<Item, 'factionRestriction'>>;
	sim: Sim;
	/** The character's side, whose quests and vendors show. Omit it to show both sides'. */
	faction?: Faction;
}

// What the source helpers read: the character's faction only picks which sources show.
type SourceContext = Pick<ItemSourceProps, 'item' | 'sim'>;

// The cell shows the first source by kind, whatever order the sources come in, and the list behind `+N` the rest in this order.
const KIND_ORDER = ['crafted', 'drop', 'quest', 'rep', 'pvp', 'soldBy'] as const;

const FactionIcon = ({ restriction }: { restriction?: UIItem_FactionRestriction }) => {
	if (restriction === UIItem_FactionRestriction.ALLIANCE_ONLY)
		return <img src="/forever/assets/img/alliance.png" className="ml-1" width="15" height="15" alt="" />;
	if (restriction === UIItem_FactionRestriction.HORDE_ONLY) return <img src="/forever/assets/img/horde.png" className="ml-1" width="15" height="15" alt="" />;
	return null;
};

// A world drop has a name and no zone.
const isWorldDrop = ({ zoneId, otherName }: DropSource): boolean => !zoneId && !!otherName;

// Every source but PvP opens the source's own tooltip; PvP's link is the item's page, and its tooltip the item's.
const SourceLink = ({ href, tooltip, children }: { href: string; tooltip?: Record<string, string>; children: ReactNode }) => (
	<GameAnchor href={href} target="_blank" className="relative z-1" {...tooltip}>
		<small>{children}</small>
	</GameAnchor>
);

// False for a source it cannot name: a quest with no name, or a drop in a zone the database lacks.
const canShowSource = ({ source }: ItemSourceEntry, { item, sim }: SourceContext): boolean => {
	if (source.oneofKind === 'quest') return !!source.quest.name;
	if (source.oneofKind !== 'drop' || isWorldDrop(source.drop) || sim.db.getZone(source.drop.zoneId)) return true;
	console.error('No zone found for item:', item);
	return false;
};

const renderSource = (entry: ItemSourceEntry, { item, sim }: SourceContext): ReactNode => {
	const { source } = entry;
	const tooltip = sourceTooltipAnchor(entry, item.id);
	switch (source.oneofKind) {
		case 'crafted': {
			const src = source.crafted;
			const href = src.spellId ? ActionId.makeSpellUrl(src.spellId) : ActionId.makeItemUrl(item.id);
			return (
				<SourceLink tooltip={tooltip} href={href}>
					{professionNames.get(src.profession) ?? i18n.t('common.sources.unknown')}
				</SourceLink>
			);
		}
		case 'drop': {
			const src = source.drop;
			if (isWorldDrop(src))
				return (
					<SourceLink tooltip={tooltip} href={ActionId.makeItemUrl(item.id)}>
						{src.otherName}
					</SourceLink>
				);

			const zone = sim.db.getZone(src.zoneId)!;
			const npc = sim.db.getNpc(src.npcId);
			const zoneText = (
				<>
					{zone.name}
					{src.difficulty !== DungeonDifficulty.DifficultyUnknown && ` (${difficultyNames.get(src.difficulty) ?? i18n.t('common.sources.unknown')})`}
				</>
			);

			const category = src.category ? ` - ${src.category}` : '';
			if (npc) {
				return (
					<SourceLink tooltip={tooltip} href={ActionId.makeNpcUrl(npc.id)}>
						<span>
							{zoneText}
							<br />
							{npc.name + category}
						</span>
					</SourceLink>
				);
			}
			if (src.otherName) {
				return (
					<SourceLink tooltip={tooltip} href={ActionId.makeZoneUrl(zone.id)}>
						<span>
							{zoneText}
							<br />
							{src.otherName}
						</span>
					</SourceLink>
				);
			}
			return (
				<SourceLink tooltip={tooltip} href={ActionId.makeZoneUrl(zone.id)}>
					{zone.name}
				</SourceLink>
			);
		}
		case 'quest': {
			const src = source.quest;
			return (
				<SourceLink tooltip={tooltip} href={ActionId.makeQuestUrl(src.id)}>
					<span>
						{i18n.t('common.sources.quest')}
						<FactionIcon restriction={item.factionRestriction} />
						<br />
						{src.name}
					</span>
				</SourceLink>
			);
		}
		case 'rep': {
			const src = source.rep;
			return (
				<SourceLink tooltip={tooltip} href={ActionId.makeFactionUrl(src.repFactionId)}>
					<span>
						{sim.db.getRepFaction(src.repFactionId)?.name || i18n.t('common.sources.unknown')} - {REP_LEVEL_NAMES[src.repLevel]}
						<FactionIcon restriction={item.factionRestriction} />
					</span>
				</SourceLink>
			);
		}
		case 'pvp':
			return <SourceLink href={ActionId.makeItemUrl(item.id)}>{i18n.t('common.sources.pvp')}</SourceLink>;
		case 'soldBy': {
			const src = source.soldBy;
			return (
				<SourceLink tooltip={tooltip} href={ActionId.makeNpcUrl(src.npcId)}>
					<span>
						{i18n.t('common.sources.sold_by')}
						<br />
						{src.npcName}
					</span>
				</SourceLink>
			);
		}
		default:
			return null;
	}
};

const OtherSources = ({ entries, ...props }: SourceContext & { entries: ItemSourceEntry[] }) => (
	<ul className="m-0 flex list-none flex-col gap-2 p-0">
		{entries.map((entry, index) => (
			<li key={index}>{renderSource(entry, props)}</li>
		))}
	</ul>
);

// The list is the popover's child, built only when shown: a row with over a hundred vendors re-renders without it. The
// button sits above the row's click layer, as the link beside it does, so a press equips nothing.
const MoreSources = ({ entries, ...props }: SourceContext & { entries: ItemSourceEntry[] }) => (
	<MoreSourcesPopover count={entries.length} className="relative z-1" triggerTestId="item-source-more">
		<OtherSources entries={entries} {...props} />
	</MoreSourcesPopover>
);

const isForOtherFaction = ({ source }: ItemSourceEntry, faction: Faction): boolean => {
	const sourceFaction = source.oneofKind === 'quest' ? source.quest.faction : source.oneofKind === 'soldBy' ? source.soldBy.faction : Faction.Unknown;
	return faction !== Faction.Unknown && sourceFaction !== Faction.Unknown && sourceFaction !== faction;
};

// The entries that pass keep, or all of them when none does: an empty cell would say the item comes from nowhere.
const preferring = (entries: ItemSourceEntry[], keep: (entry: ItemSourceEntry) => boolean): ItemSourceEntry[] => {
	const kept = entries.filter(keep);
	return kept.length ? kept : entries;
};

export const ItemSource = ({ item, sim, faction = Faction.Unknown }: ItemSourceProps): ReactNode => {
	const context = { item, sim };
	const named = KIND_ORDER.flatMap(kind => item.sources.filter(entry => entry.source.oneofKind === kind)).filter(entry => canShowSource(entry, context));
	// PvP is for the filter, so it shows only when the item has nothing else. Then the other side's quests and vendors
	// stay out, unless they are all that is left. PvP goes first, so a PvP source for the other side cannot be the one left.
	const [first, ...others] = preferring(
		preferring(named, entry => entry.source.oneofKind !== 'pvp'),
		entry => !isForOtherFaction(entry, faction),
	);
	if (!first) return null;
	if (!others.length) return renderSource(first, context);

	return (
		<div className="flex items-start gap-2">
			{renderSource(first, context)}
			<MoreSources entries={others} {...context} />
		</div>
	);
};
