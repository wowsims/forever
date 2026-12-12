import { SelectorModal } from '@features/gear/components/SelectorModal';
import { useSelectorModalState } from '@features/gear/hooks/useSelectorModal';
import { getEmptySlotIconUrl } from '@features/gear/model/empty_slot_icons';
import { ALL_ITEM_SLOTS, createGearData } from '@features/gear/model/gear_data';
import { SelectorModalTabs } from '@features/gear/types';
import type { ItemSlot } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateSlotName } from '@i18n/localization';
import { BULK_SIM_ITEM_SLOT_TO_ITEM_SLOT_PAIRS } from '@sim/bulk/utils';
import { useSimHost } from '@sim/context/SimHostContext';
import { useActionId } from '@sim/hooks/useActionId';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { useSimReady } from '@sim/hooks/useSimReady';
import { useWowheadDataset } from '@sim/hooks/useWowheadDataset';
import { equippedItemWowheadTooltipData } from '@sim/proto/action_id/tooltip_data';
import type { Gear } from '@sim/proto/gear';
import { Icon } from '@ui-kit/Icon';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import { WowheadAnchor } from '@ui-kit/WowheadAnchor';
import clsx from 'clsx';
import { type ReactNode, useId, useMemo } from 'react';

import { useBulkMode } from '../../hooks/useBulkMode';
import { useBulkState } from '../../hooks/useBulkState';
import { frozenItemSlot } from '../../model/gear/picker_groups';
import { BulkGearSetMenu } from '../BulkGearSetMenu';

interface StripIconProps {
	slot: ItemSlot;
	gear: Gear;
	tooltipId: string;
	/** The id of the text that says a slot is frozen, or undefined on a slot that is not. */
	frozenId: string | undefined;
	onOpen: () => void;
}

// A worn item shows its own tooltip, enchant included. An empty slot has none, so it shows its slot's name.
const StripIcon = ({ slot, gear, tooltipId, frozenId, onOpen }: StripIconProps) => {
	const item = gear.getEquippedItem(slot);
	const actionId = useMemo(() => item?.asActionId(), [item]);
	const { iconUrl, href } = useActionId(actionId);
	// The tooltip marks the set pieces worn in every slot, so it follows the whole gear.
	const resolveTooltip = useMemo(() => (item ? () => equippedItemWowheadTooltipData(gear, item) : null), [gear, item]);
	const wowheadProps = useWowheadDataset(resolveTooltip);
	const slotName = translateSlotName(slot) ?? '';

	return (
		<div className={clsx('relative aspect-square border', frozenId ? 'border-frozen' : 'border-surface-border', !item && 'border-dashed opacity-50')}>
			<WowheadAnchor
				className="ui-item-picker-icon block focus-visible:focus-ring"
				testId="bulk-gear-strip-icon"
				href={href || undefined}
				onActivate={onOpen}
				aria-label={item ? `${slotName}: ${item.item.name}` : slotName}
				aria-describedby={frozenId}
				style={{ backgroundImage: `url('${(item && iconUrl) || getEmptySlotIconUrl(slot)}')` }}
				{...tooltipAnchorProps(item ? undefined : tooltipId, slotName)}
				{...wowheadProps}
			/>
			{frozenId && (
				<span className="pointer-events-none absolute right-0 bottom-0 bg-black/75 px-px text-[10px] leading-tight text-frozen">
					<Icon name="lock" testId="bulk-gear-strip-frozen" />
				</span>
			)}
		</div>
	);
};

export interface BulkGearStripViewProps {
	gear: Gear;
	/** The slots the batch keeps as worn. Each one's icon carries a lock. */
	frozenSlots: readonly ItemSlot[];
	onOpen: (slot: ItemSlot) => void;
	/** The gear set menu beside the title. */
	gearSets: ReactNode;
}

export const BulkGearStripView = ({ gear, frozenSlots, onOpen, gearSets }: BulkGearStripViewProps) => {
	const titleId = useId();
	const tooltipId = useId();
	const frozenId = useId();

	return (
		<div className="@container grid gap-2" role="group" aria-labelledby={titleId}>
			<div className="flex max-w-104 items-center justify-between gap-2">
				<span id={titleId}>{i18n.t('bulk_tab.gear_strip.title')}</span>
				{gearSets}
			</div>
			{/* The phone dock's sheet is as wide as the screen, so the rows stop at 26rem to keep a tablet's icons small. */}
			<div className="grid max-w-104 grid-cols-6 gap-1 @xs:grid-cols-9">
				{ALL_ITEM_SLOTS.map(slot => (
					<StripIcon
						key={slot}
						slot={slot}
						gear={gear}
						tooltipId={tooltipId}
						frozenId={frozenSlots.includes(slot) ? frozenId : undefined}
						onOpen={() => onOpen(slot)}
					/>
				))}
			</div>
			<Tooltip id={tooltipId} place="bottom" />
			{frozenSlots.length > 0 && (
				<span id={frozenId} className="sr-only">
					{i18n.t('bulk_tab.gear_strip.frozen')}
				</span>
			)}
		</div>
	);
};

// Its own selector: the batch tab's one edits the batch's picks and has no slot rail.
export const BulkGearStrip = () => {
	const host = useSimHost();
	const ready = useSimReady();
	const gear = usePlayerStore('gear');
	const selector = useSelectorModalState();
	const { drops } = useBulkMode();
	const frozenItems = useBulkState(slice => slice.frozenItems);
	const frozenWeaponSlot = useBulkState(slice => slice.frozenWeaponSlot);
	// A Drops run sends none of the frozen slots.
	const frozenSlots = drops
		? []
		: [
				...Array.from(frozenItems, ([bulkSlot, item]) => frozenItemSlot(gear, BULK_SIM_ITEM_SLOT_TO_ITEM_SLOT_PAIRS.get(bulkSlot), item)),
				frozenWeaponSlot,
			].filter(slot => slot !== null && slot !== undefined);

	return (
		<>
			<BulkGearStripView
				gear={gear}
				frozenSlots={frozenSlots}
				onOpen={slot => ready && selector.openTab(slot, SelectorModalTabs.Items, createGearData(host.player, slot))}
				gearSets={<BulkGearSetMenu />}
			/>
			<SelectorModal state={selector} id="bulk-gear-selector-modal" />
		</>
	);
};
