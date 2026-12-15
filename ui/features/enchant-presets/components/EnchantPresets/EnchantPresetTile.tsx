import { useEnchantDescription } from '@features/gear/hooks/useEnchantDescription';
import { enchantActionId } from '@features/gear/model/item_data';
import type { ItemSlot } from '@generated/proto/common';
import type { UIEnchant as Enchant } from '@generated/proto/ui';
import { useActionId } from '@sim/hooks/useActionId';
import type { TooltipAttributes } from '@sim/proto/tooltips';
import { enchantTooltipAnchor } from '@sim/proto/tooltips';
import { BooleanPickerBox } from '@ui-kit/BooleanPicker';
import { GameAnchor } from '@ui-kit/GameAnchor';
import { GameIcon } from '@ui-kit/GameIcon';
import { memo, useCallback, useMemo } from 'react';

export interface EnchantPresetTileViewProps {
	name: string;
	effect?: string;
	iconUrl?: string;
	href?: string;
	tooltip?: TooltipAttributes;
	checked: boolean;
	onToggle: () => void;
}

// The whole tile is the checkbox and the enchant's link, whose tooltip it shows, so it draws the kit box itself rather than
// holding a `CheckTile`, whose box is a checkbox of its own.
export const EnchantPresetTileView = ({ name, effect, iconUrl, href, tooltip, checked, onToggle }: EnchantPresetTileViewProps) => (
	<GameAnchor
		className="flex min-w-0 items-center gap-2 border border-border p-2 text-foreground hover:bg-surface-hover hover:text-foreground aria-checked:border-primary"
		testId="bulk-enchant-tile"
		href={href || undefined}
		role="checkbox"
		aria-checked={checked}
		onActivate={onToggle}
		{...tooltip}>
		<BooleanPickerBox checked={checked} size="xs" />
		<GameIcon as="div" className="size-8 shrink-0" iconUrl={iconUrl || undefined} />
		<span className="flex min-w-0 flex-col">
			<span className="truncate">{name}</span>
			{effect && <span className="truncate text-xs text-gray-400">{effect}</span>}
		</span>
	</GameAnchor>
);

export interface EnchantPresetTileProps {
	slot: ItemSlot;
	enchant: Enchant;
	checked: boolean;
	onToggle: (slot: ItemSlot, effectId: number) => void;
}

export const EnchantPresetTile = memo(({ slot, enchant, checked, onToggle }: EnchantPresetTileProps) => {
	const actionId = useMemo(() => enchantActionId(enchant), [enchant]);
	const { iconUrl, href } = useActionId(actionId);
	const tooltip = useMemo(() => enchantTooltipAnchor(enchant), [enchant]);
	const description = useEnchantDescription(enchant);
	const toggle = useCallback(() => onToggle(slot, enchant.effectId), [onToggle, slot, enchant]);

	return (
		<EnchantPresetTileView
			name={enchant.name}
			effect={description === enchant.name ? undefined : description}
			iconUrl={iconUrl}
			href={href}
			tooltip={tooltip}
			checked={checked}
			onToggle={toggle}
		/>
	);
});
