import { GearChangeIcon } from '@features/gear/components/GearChangeIcon';
import { ItemDetailCell } from '@features/gear/components/ItemCell';
import { translateSlotName } from '@i18n/localization';
import { useSimHost } from '@sim/context/SimHostContext';
import type { Gear } from '@sim/proto/gear';
import { Fragment, type ReactNode } from 'react';

import { itemSlotUnchanged } from '../../model/gear/swappable_slots';

export interface BulkResultSlotsProps {
	gear: Gear;
	currentGear: Gear;
	/** Drawn after the slots, such as the name of the item a Drops row adds. */
	label?: ReactNode;
	/** The slot's name under each cell; off where the label already names the slot. */
	slotNames?: boolean;
}

/** A result row's gear: one cell per slot whose item differs from the current gear, with the slot's name under it. */
export const BulkResultSlots = ({ gear, currentGear, label, slotNames = true }: BulkResultSlotsProps) => {
	const host = useSimHost();
	const resultAsSpec = gear.asSpec();
	const originalEquipmentSpec = currentGear.asSpec();

	const cells = resultAsSpec.items.map((spec, idx) => {
		if (itemSlotUnchanged(resultAsSpec.items, originalEquipmentSpec.items, idx)) return null;

		// The same item with a different enchant shows the compact change icon (enchant marker); a new
		// item appearing at all already says the slot changed.
		const sameItem = spec.id !== 0 && spec.id === originalEquipmentSpec.items[idx]?.id;
		const cell = sameItem ? (
			<div className="ui-bulk-result-item ui-bulk-item-cell" data-testid="bulk-result-item">
				<GearChangeIcon
					slot={idx}
					item={host.sim.db.lookupItemSpec(spec) ?? undefined}
					previousItem={currentGear.getEquippedItem(idx) ?? undefined}
					showEnchant
				/>
			</div>
		) : (
			<ItemDetailCell
				testId="bulk-result-item"
				className="ui-bulk-result-item ui-bulk-item-cell mb-0 p-0 [&_.ui-item-picker-labels-container]:hidden"
				slot={idx}
				item={spec.id !== 0 ? host.sim.db.lookupItemSpec(spec) : null}
			/>
		);
		if (!slotNames) return <Fragment key={idx}>{cell}</Fragment>;
		return (
			<div key={idx} className="flex w-16 flex-col items-center gap-1">
				{cell}
				<span className="max-w-full truncate text-xs text-muted">{translateSlotName(idx)}</span>
			</div>
		);
	});
	if (!label) return cells;
	return (
		<>
			{cells}
			<div className="flex min-w-0 flex-1 items-center pl-1">{label}</div>
		</>
	);
};
