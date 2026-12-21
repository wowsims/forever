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
	/** An enchant passes its own item's id, else its first recipe's, and its sources, and has no faction restriction. */
	item: Pick<Item, 'id' | 'sources'> & Partial<Pick<Item, 'factionRestriction'>>;
	sim: Sim;
	/** The character's side, whose quests, vendors and trainers show. Omit it to show both sides'. */
	faction?: Faction;
}

// What the source helpers read: the character's faction only picks which sources show. trainers counts the trainers that
// show, which read as one "Trainers" source when there are several.
type SourceContext = Pick<ItemSourceProps, 'item' | 'sim'> & { trainers: number };

// The cell shows the first source by kind, whatever order the sources come in, and the list behind `+N` the rest in this order.
const KIND_ORDER = ['crafted', 'drop', 'quest', 'rep', 'pvp', 'soldBy', 'trainer'] as const;

const FactionIcon = ({ restriction }: { restriction?: UIItem_FactionRestriction }) => {
	if (restriction === UIItem_FactionRestriction.ALLIANCE_ONLY)
		return <img src="/forever/assets/img/alliance.png" className="ml-1" width="15" height="15" alt="" />;
	if (restriction === UIItem_FactionRestriction.HORDE_ONLY) return <img src="/forever/assets/img/horde.png" className="ml-1" width="15" height="15" alt="" />;
	return null;
};

// A world drop has a name and no zone.
const isWorldDrop = ({ zoneId, otherName }: DropSource): boolean => !zoneId && !!otherName;

// Where a source's second line starts, such as a drop's boss under its zone or a vendor's name under "Sold by". Under the
// item's name, where a narrow list shows the source, the two read as one line: a heading's with a colon, and a drop's
// boss first, then its zone.
const SourceBreak = ({ heading = false }: { heading?: boolean }) => <span className="ui-item-source-break" data-heading={heading ? '' : undefined} />;

// A source opens its own tooltip. PvP and a list of trainers carry none: PvP links the item's page, a list of trainers
// the spell's.
const SourceLink = ({ href, tooltip, children }: { href: string; tooltip?: Record<string, string>; children: ReactNode }) => (
	<GameAnchor href={href} target="_blank" className="relative z-1" {...tooltip}>
		<small>{children}</small>
	</GameAnchor>
);

// A vendor or a trainer, under what it does.
const NpcSourceLink = ({ heading, npc, tooltip }: { heading: string; npc: { npcId: number; npcName: string }; tooltip: Record<string, string> }) => (
	<SourceLink tooltip={tooltip} href={ActionId.makeNpcUrl(npc.npcId)}>
		<span>
			{heading}
			<SourceBreak heading />
			{npc.npcName}
		</span>
	</SourceLink>
);

// False for a source it cannot name: a quest with no name, or a drop in a zone the database lacks.
const canShowSource = ({ source }: ItemSourceEntry, { item, sim }: Pick<SourceContext, 'item' | 'sim'>): boolean => {
	if (source.oneofKind === 'quest') return !!source.quest.name;
	if (source.oneofKind !== 'drop' || isWorldDrop(source.drop) || sim.db.getZone(source.drop.zoneId)) return true;
	console.error('No zone found for item:', item);
	return false;
};

const renderSource = (entry: ItemSourceEntry, { item, sim, trainers }: SourceContext): ReactNode => {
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
					{src.difficulty !== DungeonDifficulty.DifficultyUnknown && (
						// The zone names its kind well enough where the source shares a line with the boss.
						<span className="ui-item-source-difficulty"> ({difficultyNames.get(src.difficulty) ?? i18n.t('common.sources.unknown')})</span>
					)}
				</>
			);

			const category = src.category ? ` - ${src.category}` : '';
			if (npc) {
				return (
					<SourceLink tooltip={tooltip} href={ActionId.makeNpcUrl(npc.id)}>
						<span className="ui-item-source-drop">
							{zoneText}
							<SourceBreak />
							{npc.name + category}
						</span>
					</SourceLink>
				);
			}
			if (src.otherName) {
				return (
					<SourceLink tooltip={tooltip} href={ActionId.makeZoneUrl(zone.id)}>
						<span className="ui-item-source-drop">
							{zoneText}
							<SourceBreak />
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
						<SourceBreak heading />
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
		case 'soldBy':
			return <NpcSourceLink heading={i18n.t('common.sources.sold_by')} npc={source.soldBy} tooltip={tooltip} />;
		case 'trainer':
			if (trainers > 1)
				return <SourceLink href={`${ActionId.makeSpellUrl(source.trainer.spellId)}#taught-by-npc`}>{i18n.t('common.sources.trainers')}</SourceLink>;
			return <NpcSourceLink heading={i18n.t('common.sources.trainer')} npc={source.trainer} tooltip={tooltip} />;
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

const sourceFactionOf = ({ source }: ItemSourceEntry): Faction => {
	switch (source.oneofKind) {
		case 'quest':
			return source.quest.faction;
		case 'soldBy':
			return source.soldBy.faction;
		case 'trainer':
			return source.trainer.faction;
		default:
			return Faction.Unknown;
	}
};

const isForOtherFaction = (entry: ItemSourceEntry, faction: Faction): boolean => {
	const sourceFaction = sourceFactionOf(entry);
	return faction !== Faction.Unknown && sourceFaction !== Faction.Unknown && sourceFaction !== faction;
};

// The entries that pass keep, or all of them when none does: an empty cell would say the item comes from nowhere.
const preferring = (entries: ItemSourceEntry[], keep: (entry: ItemSourceEntry) => boolean): ItemSourceEntry[] => {
	const kept = entries.filter(keep);
	return kept.length ? kept : entries;
};

const isTrainer = (entry: ItemSourceEntry): boolean => entry.source.oneofKind === 'trainer';

export const ItemSource = ({ item, sim, faction = Faction.Unknown }: ItemSourceProps): ReactNode => {
	const named = KIND_ORDER.flatMap(kind => item.sources.filter(entry => entry.source.oneofKind === kind)).filter(entry =>
		canShowSource(entry, { item, sim }),
	);
	// PvP is for the filter, so it shows only when the item has nothing else. Then the other side's quests, vendors and
	// trainers stay out, unless they are all that is left. PvP goes first, so a PvP source for the other side cannot be the
	// one left.
	const shown = preferring(
		preferring(named, entry => entry.source.oneofKind !== 'pvp'),
		entry => !isForOtherFaction(entry, faction),
	);
	// One trainer reads as its name, and several as one "Trainers" source in the first one's place.
	const trainers = shown.filter(isTrainer);
	const context = { item, sim, trainers: trainers.length };
	const [first, ...others] = shown.filter(entry => !isTrainer(entry) || entry === trainers[0]);
	if (!first) return null;
	if (!others.length) return renderSource(first, context);

	return (
		<div className="flex items-start gap-2">
			{renderSource(first, context)}
			<MoreSources entries={others} {...context} />
		</div>
	);
};
