import { Faction } from '@generated/proto/common';
import { type DropSource, DungeonDifficulty, UIItem as Item, UIItem_FactionRestriction, UIItemSource as ItemSourceEntry } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { ActionId } from '@sim/proto/action_id';
import { difficultyNames, professionNames, REP_LEVEL_NAMES } from '@sim/proto/names';
import { sourceTooltipAnchor } from '@sim/proto/tooltips';
import type { Sim } from '@sim/sim';
import { Button } from '@ui-kit/Button';
import { GameAnchor } from '@ui-kit/GameAnchor';
import { Popover } from '@ui-kit/Popover';
import { type ReactNode, useEffect, useState } from 'react';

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
const KIND_ORDER = ['crafted', 'drop', 'quest', 'rep', 'pvp', 'soldBy', 'trainer', 'learned'] as const;

const FactionIcon = ({ restriction }: { restriction?: UIItem_FactionRestriction }) => {
	if (restriction === UIItem_FactionRestriction.ALLIANCE_ONLY)
		return <img src="/forever/assets/img/alliance.png" className="ml-1" width="15" height="15" alt="" />;
	if (restriction === UIItem_FactionRestriction.HORDE_ONLY) return <img src="/forever/assets/img/horde.png" className="ml-1" width="15" height="15" alt="" />;
	return null;
};

// A world drop has a name and no zone.
const isWorldDrop = ({ zoneId, otherName }: DropSource): boolean => !zoneId && !!otherName;

// A source opens its own tooltip. PvP, a learned spell and a list of trainers carry none: PvP links the item's page, the
// others the spell's.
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
			<br />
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
		case 'soldBy':
			return <NpcSourceLink heading={i18n.t('common.sources.sold_by')} npc={source.soldBy} tooltip={tooltip} />;
		case 'trainer':
			if (trainers > 1)
				return <SourceLink href={`${ActionId.makeSpellUrl(source.trainer.spellId)}#taught-by-npc`}>{i18n.t('common.sources.trainers')}</SourceLink>;
			return <NpcSourceLink heading={i18n.t('common.sources.trainer')} npc={source.trainer} tooltip={tooltip} />;
		case 'learned':
			return (
				<SourceLink href={`${ActionId.makeSpellUrl(source.learned.spellId)}#recipes`}>
					<span>
						{i18n.t('common.sources.learned_with')}
						<br />
						{professionNames.get(source.learned.profession) ?? i18n.t('common.sources.unknown')}
					</span>
				</SourceLink>
			);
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

// A popover, because a react-tooltip in hover mode opens on touchstart and closes on the click that follows, so a tap
// shows nothing. The list is its child, built only when shown: a row with over a hundred vendors re-renders without it.
// The button sits above the row's click layer, as the link beside it does, so a press equips nothing.
const MoreSources = ({ entries, ...props }: SourceContext & { entries: ItemSourceEntry[] }) => {
	const [open, setOpen] = useState(false);
	// When focus is elsewhere in the picker and the list is open under the pointer, the picker takes Escape first.
	useEffect(() => {
		if (!open) return;
		const closeList = (event: KeyboardEvent) => {
			if (event.key !== 'Escape') return;
			event.stopPropagation();
			setOpen(false);
		};
		window.addEventListener('keydown', closeList, true);
		return () => window.removeEventListener('keydown', closeList, true);
	}, [open]);
	return (
		<Popover
			open={open}
			onOpenChange={setOpen}
			align="start"
			trigger={`+${entries.length}`}
			triggerRender={<Button variant="outline-secondary" size="none" className="relative z-1 shrink-0 px-1 text-xs" />}
			triggerTestId="item-source-more"
			triggerProps={{
				'aria-label': i18n.t('gear_tab.gear_picker.more_sources', { count: entries.length }),
				openOnHover: true,
				delay: 0,
				// Tab's release lands here when Tab brought the focus. A focus handler would also fire on a tap, whose click then
				// closes what it opened, and when Escape hands the focus back from a link in the list.
				onKeyUp: event => {
					if (event.key === 'Tab') setOpen(true);
				},
				// The pointer already holds the list open. Base UI would close it under the pointer, or within 500 ms of the
				// hover keep it open after the pointer leaves.
				onClick: event => {
					if (open && (event.nativeEvent as PointerEvent).pointerType === 'mouse') event.preventBaseUIHandler();
				},
			}}>
			<OtherSources entries={entries} {...props} />
		</Popover>
	);
};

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
