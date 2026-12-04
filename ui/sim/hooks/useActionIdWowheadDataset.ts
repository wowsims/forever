import type { ActionId } from '@sim/proto/action_id';
import { actionIdTooltipProps } from '@sim/proto/action_id/tooltip_data';
import { useMemo } from 'react';

export const useActionIdWowheadDataset = (actionId: ActionId | null | undefined, useBuffAura?: boolean) =>
	useMemo(() => (actionId ? actionIdTooltipProps(actionId, { useBuffAura }) : {}), [actionId, useBuffAura]);
