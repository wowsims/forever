import { ItemDetailCell } from '@features/gear/components/ItemCell';
import { useOpenSelectorModal } from '@features/gear/hooks/useSelectorModal';
import type { SelectorModalTabs } from '@features/gear/types';
import type { ItemSlot } from '@generated/proto/common';
import i18n from '@i18n/config';
import { BulkSimItemSlot } from '@sim/bulk/utils';
import { usePlayer } from '@sim/context/SimHostContext';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { getEligibleItemSlots } from '@sim/proto/items';
import type { BoxBorder } from '@ui-kit/Box';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import { useId } from 'react';

import { createBulkGearData } from '../../model/gear/gear_data';
import { removeBulkItemByIndex } from '../../model/gear/items';
import { canStackTwoCopies } from '../../model/gear/picker_groups';

export type BulkItemPickerState = 'equipped' | 'editable';

export interface BulkItemPickerViewProps {
	slot: ItemSlot;
	item: EquippedItem;
	state: BulkItemPickerState;
	onOpen: (tab: SelectorModalTabs) => void;
	/** Omitted for an item that cannot be removed from the batch. */
	onRemove?: () => void;
}

const FRAME: Record<BulkItemPickerState, BoxBorder> = {
	equipped: 'brand',
	editable: 'border',
};

const ROOT_ATTRIBUTES: Record<BulkItemPickerState, Record<string, string>> = {
	equipped: { 'data-equipped': '' },
	editable: {},
};

export const BulkItemPickerView = ({ slot, item, state, onOpen, onRemove }: BulkItemPickerViewProps) => {
	const tooltipId = useId();
	return (
		<ItemDetailCell
			slot={slot}
			item={item}
			testId="bulk-item-picker"
			rootDataAttributes={ROOT_ATTRIBUTES[state]}
			border={FRAME[state]}
			padding="sm"
			className="ui-bulk-item-cell mb-0"
			onOpen={onOpen}
			action={
				<div className="ml-2 grid shrink-0 grid-flow-col [align-items:start] gap-1">
					{onRemove && (
						<>
							<Button
								iconOnly
								aria-label={i18n.t('bulk_tab.picker.remove_tooltip')}
								variant="link-danger"
								className="leading-none"
								data-testid="item-picker-actions-btn"
								onClick={onRemove}
								{...tooltipAnchorProps(tooltipId)}>
								<Icon name="xmark" />
							</Button>
							<Tooltip id={tooltipId} content={i18n.t('bulk_tab.picker.remove_tooltip')} />
						</>
					)}
				</div>
			}
		/>
	);
};

export interface BulkItemPickerProps {
	bulkSlot: BulkSimItemSlot;
	/** Where the pick sits in the batch's items. */
	index: number;
	item: EquippedItem;
}

export const BulkItemPicker = ({ bulkSlot, index, item }: BulkItemPickerProps) => {
	const openSelectorModal = useOpenSelectorModal();
	const player = usePlayer();

	const gear = usePlayerStore('gear');
	// A pick of a worn item stays editable where both of the slot's places can hold a copy of it.
	const isEditable =
		bulkSlot === BulkSimItemSlot.ItemSlotHandWeapon ||
		canStackTwoCopies(bulkSlot, item) ||
		!gear.getEquippedItems().some(equipped => equipped?.id === item.id);

	const slot = getEligibleItemSlots(item.item)[0];

	return (
		<BulkItemPickerView
			slot={slot}
			item={item}
			state={isEditable ? 'editable' : 'equipped'}
			onOpen={(tab: SelectorModalTabs) => {
				if (!isEditable) return;
				openSelectorModal(slot, tab, createBulkGearData(player, bulkSlot, index));
			}}
			onRemove={isEditable ? () => removeBulkItemByIndex(player, index) : undefined}
		/>
	);
};
