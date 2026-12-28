import type { EquippedItem } from '../equipped_item';
import { itemTooltipAnchor, spellTooltipAnchor } from '../tooltips';
import type { ActionId } from './index';

/** The tooltip props for an action's anchor: the item's or spell's own tooltip, or none for an action with neither. */
export function actionIdTooltipProps(actionId: ActionId | null | undefined, options: { useBuffAura?: boolean } = {}): Record<string, string> {
	if (actionId?.itemId) return itemTooltipAnchor(actionId.itemId, { randomSuffix: actionId.randomSuffixId });
	const spellId = actionId?.spellIdTooltipOverride || actionId?.spellId;
	return spellId ? spellTooltipAnchor(spellId, { buff: options.useBuffAura }) : {};
}

/** The tooltip props for an equipped item's anchor, with the suffix and enchant it carries. */
export function equippedItemTooltipProps(equippedItem: EquippedItem): Record<string, string> {
	return itemTooltipAnchor(equippedItem.id, { randomSuffix: equippedItem.randomSuffix?.id, enchant: equippedItem.enchant?.effectId });
}
