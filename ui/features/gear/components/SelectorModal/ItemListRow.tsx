import { addBulkItem, hasBulkItem, removeBulkItem } from '@features/bulk/model/gear/items';
import { type Faction, type ItemQuality, ItemSpec } from '@generated/proto/common';
import type { UIEnchant as Enchant, UIItem as Item } from '@generated/proto/ui';
import { useSimHost } from '@sim/context/SimHostContext';
import { useActionId } from '@sim/hooks/useActionId';
import { isIndividualSimHost } from '@sim/sim_host';
import { FakeLink } from '@ui-kit/FakeLink';
import { GameAnchor } from '@ui-kit/GameAnchor';
import { itemQualityClassName } from '@ui-kit/utils/css';
import clsx from 'clsx';
import { type ReactNode, useMemo } from 'react';
import { useStore } from 'zustand';

import { trackEvent } from '../../../../tracking/utils';
import { BEST_RANDOM_SUFFIX_INFO } from '../../item_notices';
import { discoveredLabel, isNewlyDiscovered } from '../../model/item_first_seen';
import { tabHasLevel } from '../../model/item_sort';
import type { ItemData, ItemListType } from '../../types';
import { SelectorModalTabs } from '../../types';
import { ItemNoticeIcon } from '../GearPicker/ItemNoticeIcon';
import { NameDescriptionLabel } from '../ItemCell';
import { VersusChips } from '../VersusChips';
import { DiscoveredDot } from './DiscoveredDot';
import { EpCell, type EpCellProps } from './EpCell';
import { ItemSource } from './ItemSource';
import { RowActions, type RowActionsProps } from './RowActions';

export interface ItemListRowViewProps extends RowActionsProps {
	name: ReactNode;
	quality: ItemQuality;
	nameDescription: string;
	iconUrl: string;
	href: string;
	/** The level column, the items tab's alone. A 0 leaves the cell empty. */
	ilvl?: number;
	active: boolean;
	onEquip: () => void;
	/** The day an item discovered within the last week was discovered. When set, it puts a dot on the icon. */
	discovered?: string;
	notice?: ReactNode;
	/** The chips for the kinds of target and area the item's effects name. */
	versus?: ReactNode;
	/** The source column. The items and enchants tabs have one. */
	source?: ReactNode;
	/** Omitted for a slot the list computes no EP for. */
	ep?: EpCellProps;
}

export const ItemListRowView = ({
	name,
	quality,
	nameDescription,
	iconUrl,
	href,
	ilvl,
	active,
	onEquip,
	discovered,
	notice,
	versus,
	source,
	ep,
	...actions
}: ItemListRowViewProps) => (
	<>
		{ilvl !== undefined && (
			// A narrow list shows the level on the icon instead.
			<div className="w-12 text-center max-md:hidden" data-testid="selector-modal-list-item-ilvl-container">
				{ilvl || null}
			</div>
		)}
		<div className="ui-selector-modal-list-label-cell" data-testid="selector-modal-list-label-cell" data-active={active ? '' : undefined}>
			<GameAnchor className="ui-selector-modal-list-item-link" testId="selector-modal-list-item-link" href={href || undefined} onActivate={onEquip}>
				<img className="ui-selector-modal-list-item-icon" data-testid="selector-modal-list-item-icon" src={iconUrl || undefined} alt="" />
				{!!ilvl && <span className="ui-selector-modal-list-item-ilvl-badge ui-item-picker-ilvl">{ilvl}</span>}
				<span
					className={clsx('ui-selector-modal-list-item-name', itemQualityClassName(quality))}
					data-testid="selector-modal-list-item-name"
					data-quality={quality}>
					{name}
					{!!nameDescription && <NameDescriptionLabel className="ml-1" nameDescription={nameDescription} />}
				</span>
			</GameAnchor>
			<div className="ui-selector-modal-list-item-notice">{notice}</div>
			<div className="ui-selector-modal-list-item-versus *:flex-nowrap">{versus}</div>
			{/* The source column has no room on a narrow list, which shows the source under the name instead. */}
			{source !== undefined && (
				<div className="ui-selector-modal-list-item-source-inline" data-testid="selector-modal-list-item-source-inline">
					{source}
				</div>
			)}
			{discovered && (
				// The icon's box, outside the link, so hovering the dot opens its own tooltip and not the item's.
				<div className="pointer-events-none absolute top-1/2 left-0 z-1 size-12 -translate-y-1/2">
					<DiscoveredDot label={discovered} />
				</div>
			)}
		</div>
		{source !== undefined && (
			<div className="w-64 max-md:hidden" data-testid="selector-modal-list-item-source-container">
				{source}
			</div>
		)}
		{ep && <EpCell {...ep} />}
		<RowActions {...actions} />
		<FakeLink onActivate={onEquip} testId="selector-modal-list-item-row-link" />
	</>
);

export interface ItemListRowProps {
	itemData: ItemData<ItemListType, ReactNode>;
	label: SelectorModalTabs;
	active: boolean;
	ep?: EpCellProps;
	favourited: boolean;
	favouriteTooltipId: string;
	compareTooltipId: string;
	/** The character's side, whose quests and vendors the source column shows. */
	faction?: Faction;
	/** The unix second the sim's database first held the item. It is unset when unknown. */
	firstSeen?: number;
	onEquip: () => void;
	onToggleFavourite: () => void;
}

export const ItemListRow = ({
	itemData,
	label,
	active,
	ep,
	favourited,
	favouriteTooltipId,
	compareTooltipId,
	faction,
	firstSeen,
	onEquip,
	onToggleFavourite,
}: ItemListRowProps) => {
	const host = useSimHost();
	const { iconUrl, href } = useActionId(itemData.actionId);
	const isItemsTab = label === SelectorModalTabs.Items;
	const isEnchantsTab = label === SelectorModalTabs.Enchants;
	const item = isItemsTab ? (itemData.item as unknown as Item) : undefined;
	const level = tabHasLevel(label) ? itemData.ilvl || (item?.ilvl ?? 0) : undefined;
	const enchant = itemData.item as unknown as Enchant;
	// An enchant with no item of its own lends its first recipe's id to the links and tooltips that name an item.
	const sourceItem = item ?? (isEnchantsTab ? { id: enchant.itemId || (enchant.recipeItemIds[0] ?? 0), sources: enchant.sources } : undefined);
	const hasRandomSuffix = !!item?.randomSuffixOptions?.length;
	const discovered = isItemsTab && firstSeen !== undefined && isNewlyDiscovered(firstSeen) ? discoveredLabel(firstSeen) : undefined;

	const batchPlayer = isIndividualSimHost(host) ? host.player : null;
	const batchSpec = useMemo(() => ItemSpec.create({ id: itemData.id }), [itemData.id]);
	// Read through zustand rather than `useStoreSubscribe`: the answer is keyed by a prop, and that
	// hook re-reads on a notification only, so a recycled row would keep the previous item's flag.
	const inBatch = useStore(host.sim.store, () => !!batchPlayer && hasBulkItem(batchPlayer, batchSpec));

	const toggleCompare = () => {
		const present = !!batchPlayer && hasBulkItem(batchPlayer, batchSpec);
		if (batchPlayer) (present ? removeBulkItem : addBulkItem)(batchPlayer, batchSpec);
		trackEvent({ action: 'click', category: 'batch', label: present ? 'remove-item' : 'add-item' });
	};

	return (
		<ItemListRowView
			name={itemData.name}
			quality={itemData.quality}
			nameDescription={itemData.nameDescription}
			iconUrl={iconUrl}
			href={href}
			ilvl={level}
			active={active}
			onEquip={onEquip}
			discovered={discovered}
			notice={
				<ItemNoticeIcon
					itemId={isItemsTab ? itemData.id : undefined}
					enchantId={isEnchantsTab ? itemData.id : undefined}
					additionalInfo={hasRandomSuffix ? BEST_RANDOM_SUFFIX_INFO : undefined}
				/>
			}
			versus={item && <VersusChips item={item} />}
			source={sourceItem && <ItemSource item={sourceItem} sim={host.sim} faction={faction} />}
			ep={ep}
			favourited={favourited}
			favouriteTooltipId={favouriteTooltipId}
			onToggleFavourite={onToggleFavourite}
			compare={isItemsTab ? { inBatch, tooltipId: compareTooltipId, onToggle: toggleCompare } : undefined}
		/>
	);
};
