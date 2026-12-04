import { equippedItemTooltipProps } from '@sim/proto/action_id/tooltip_data';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { useMemo } from 'react';

export const useEquippedItemWowheadDataset = (item: EquippedItem | null | undefined) => useMemo(() => (item ? equippedItemTooltipProps(item) : {}), [item]);
