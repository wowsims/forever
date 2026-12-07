import { SelectorModal } from '@features/gear/components/SelectorModal';
import { useSelectorModalState } from '@features/gear/hooks/useSelectorModal';
import { getEmptySlotIconUrl } from '@features/gear/model/empty_slot_icons';
import { ALL_ITEM_SLOTS, createGearData } from '@features/gear/model/gear_data';
import { SelectorModalTabs } from '@features/gear/types';
import type { ItemSlot } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateSlotName } from '@i18n/localization';
import { useSimHost } from '@sim/context/SimHostContext';
import { useActionId } from '@sim/hooks/useActionId';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { useSimReady } from '@sim/hooks/useSimReady';
import { useWowheadDataset } from '@sim/hooks/useWowheadDataset';
import { equippedItemWowheadTooltipData } from '@sim/proto/action_id/tooltip_data';
import type { Gear } from '@sim/proto/gear';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import { WowheadAnchor } from '@ui-kit/WowheadAnchor';
import clsx from 'clsx';
import { useId, useMemo } from 'react';

interface StripIconProps {
	slot: ItemSlot;
	gear: Gear;
	tooltipId: string;
	onOpen: () => void;
}

// A worn item shows its own tooltip, enchant included. An empty slot has none, so it shows its slot's name.
const StripIcon = ({ slot, gear, tooltipId, onOpen }: StripIconProps) => {
	const item = gear.getEquippedItem(slot);
	const actionId = useMemo(() => item?.asActionId(), [item]);
	const { iconUrl, href } = useActionId(actionId);
	// The tooltip marks the set pieces worn in every slot, so it follows the whole gear.
	const resolveTooltip = useMemo(() => (item ? () => equippedItemWowheadTooltipData(gear, item) : null), [gear, item]);
	const wowheadProps = useWowheadDataset(resolveTooltip);
	const slotName = translateSlotName(slot) ?? '';

	return (
		<div className={clsx('aspect-square border border-surface-border', !item && 'border-dashed opacity-50')}>
			<WowheadAnchor
				className="ui-item-picker-icon focus-visible:focus-ring"
				testId="bulk-gear-strip-icon"
				href={href || undefined}
				onActivate={onOpen}
				aria-label={item ? `${slotName}: ${item.item.name}` : slotName}
				style={{ backgroundImage: `url('${(item && iconUrl) || getEmptySlotIconUrl(slot)}')` }}
				{...tooltipAnchorProps(item ? undefined : tooltipId, slotName)}
				{...wowheadProps}
			/>
		</div>
	);
};

export interface BulkGearStripViewProps {
	gear: Gear;
	onOpen: (slot: ItemSlot) => void;
}

export const BulkGearStripView = ({ gear, onOpen }: BulkGearStripViewProps) => {
	const titleId = useId();
	const tooltipId = useId();

	return (
		<div className="@container grid gap-2" role="group" aria-labelledby={titleId}>
			<span id={titleId}>{i18n.t('bulk_tab.gear_strip.title')}</span>
			{/* The phone dock's sheet is as wide as the screen, so the rows stop at 26rem to keep a tablet's icons small. */}
			<div className="grid max-w-104 grid-cols-6 gap-1 @xs:grid-cols-9">
				{ALL_ITEM_SLOTS.map(slot => (
					<StripIcon key={slot} slot={slot} gear={gear} tooltipId={tooltipId} onOpen={() => onOpen(slot)} />
				))}
			</div>
			<Tooltip id={tooltipId} place="bottom" />
		</div>
	);
};

// Its own selector: the batch tab's one edits the batch's picks and has no slot rail.
export const BulkGearStrip = () => {
	const host = useSimHost();
	const ready = useSimReady();
	const gear = usePlayerStore('gear');
	const selector = useSelectorModalState();

	return (
		<>
			<BulkGearStripView gear={gear} onOpen={slot => ready && selector.openTab(slot, SelectorModalTabs.Items, createGearData(host.player, slot))} />
			<SelectorModal state={selector} id="bulk-gear-selector-modal" />
		</>
	);
};
