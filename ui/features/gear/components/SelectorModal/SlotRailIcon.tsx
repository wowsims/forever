import type { ItemSlot } from '@generated/proto/common';
import { translateSlotName } from '@i18n/localization';
import { useActionId } from '@sim/hooks/useActionId';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { GameAnchor } from '@ui-kit/GameAnchor';
import { useMemo } from 'react';

import { useEquippedItemTooltip } from '../../hooks/useEquippedItemTooltip';
import { getEmptySlotIconUrl } from '../../model/empty_slot_icons';

export interface SlotRailIconProps {
	slot: ItemSlot;
	item: EquippedItem | null;
	active: boolean;
	tooltipId: string;
	onOpen: () => void;
}

export const SlotRailIcon = ({ slot, item, active, tooltipId, onOpen }: SlotRailIconProps) => {
	const actionId = useMemo(() => item?.asActionId(), [item]);
	const { iconUrl, href } = useActionId(actionId);

	const tooltip = useEquippedItemTooltip(item);

	return (
		<div className="ui-slot-rail-icon-wrapper" data-testid="item-picker-icon-wrapper" data-active={active ? '' : undefined} data-slot={slot}>
			<GameAnchor
				className="ui-item-picker-icon"
				testId="item-picker-icon"
				href={href || undefined}
				onActivate={onOpen}
				data-tooltip-id={tooltipId}
				data-slot-label={translateSlotName(slot) ?? ''}
				style={{ backgroundImage: `url('${(item && iconUrl) || getEmptySlotIconUrl(slot)}')` }}
				{...tooltip}
			/>
		</div>
	);
};
