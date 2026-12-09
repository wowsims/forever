import { getEmptySlotIconUrl } from '@features/gear/model/empty_slot_icons';
import i18n from '@i18n/config';
import { translateBulkSlotName } from '@i18n/localization';
import type { BulkSimItemSlot } from '@sim/bulk/utils';
import { Button } from '@ui-kit/Button';
import { Meter } from '@ui-kit/Meter';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import { useId } from 'react';

import { type DropsItemList, dropsItemsBySlot, dropsTickCount } from '../../model/drops/items';
import { tickState } from '../../model/drops/sources';
import { bulkGroupItemSlots } from '../../model/gear/gear_data';

export interface DropsItemsCardViewProps {
	list: DropsItemList;
	/** The ticked, non-worn items the dialog's filters hide. They still run. */
	hidden: number;
	/** Opens the items dialog, on the slot's group when a slot tile was pressed. */
	onChoose: (slot?: BulkSimItemSlot) => void;
	/** Unticks every listed item. */
	onClear: () => void;
}

const t = (key: string) => i18n.t(`bulk_tab.drops.setup.${key}`);

// One tile per slot the list reaches: its empty-slot icon over a strip with its ticked count, edged in the
// accent when every item is ticked and dimmed when none are.
export const DropsItemsCardView = ({ list, hidden, onChoose, onClear }: DropsItemsCardViewProps) => {
	const tooltipId = useId();
	const { ticked, total } = dropsTickCount(list.items);
	const slots = dropsItemsBySlot(list)
		.map(({ slot, items }) => ({ slot, ...dropsTickCount(items) }))
		.filter(slot => slot.total > 0);

	return (
		<div className="grid content-start gap-2" data-testid="drops-items">
			<div className="flex flex-wrap items-center gap-2">
				<h5 className="mr-auto mb-0">{t('items_title')}</h5>
				<Button size="sm" disabled={list.items.length === 0} onClick={() => onChoose()}>
					{t('choose_items')}
				</Button>
				<Button variant="link" size="sm" aria-label={t('clear_items')} data-testid="drops-items-clear" disabled={ticked === 0} onClick={onClear}>
					{i18n.t('common.clear')}
				</Button>
			</div>
			{list.items.length === 0 ? (
				<p className="mb-0 text-sm text-gray-400">{t('empty')}</p>
			) : (
				<>
					<p className="mb-0 text-sm" data-testid="drops-items-ticked">
						{i18n.t('bulk_tab.drops.setup.items_ticked', { ticked, total })}
					</p>
					<Meter value={ticked} max={total} track="gray" />
					{hidden > 0 && (
						<p className="mb-0 text-sm text-gray-400" data-testid="drops-items-hidden">
							{i18n.t('bulk_tab.drops.setup.hidden_ticked', { count: hidden })}
						</p>
					)}
					<ul className="mb-0 flex list-none flex-wrap gap-2 p-0">
						{slots.map(slot => {
							const label = `${translateBulkSlotName(slot.slot)} ${slot.ticked}/${slot.total}`;
							return (
								<li key={slot.slot}>
									<Button
										variant="unstyled"
										aria-label={label}
										data-state={tickState(slot.ticked, slot.total)}
										data-testid="drops-items-slot"
										className="relative block size-12 cursor-pointer border border-border bg-cover p-0 hover:border-primary-hover focus-visible:focus-ring data-[state=checked]:border-primary data-[state=unchecked]:opacity-40"
										style={{ backgroundImage: `url(${getEmptySlotIconUrl(bulkGroupItemSlots(slot.slot)[0])})` }}
										onClick={() => onChoose(slot.slot)}
										{...tooltipAnchorProps(tooltipId, label)}>
										<span className="absolute inset-x-0 bottom-0 bg-black py-px text-center text-2xs leading-none tabular-nums" aria-hidden>
											{slot.ticked}
										</span>
									</Button>
								</li>
							);
						})}
					</ul>
					<Tooltip id={tooltipId} />
				</>
			)}
		</div>
	);
};
