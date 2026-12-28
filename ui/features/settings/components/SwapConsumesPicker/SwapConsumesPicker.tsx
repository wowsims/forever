import i18n from '@i18n/config';
import { usePlayer } from '@sim/context/SimHostContext';
import { useStoreField } from '@sim/hooks/useStoreField';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import type { Player } from '@sim/player/player';
import { Database } from '@sim/proto/database';
import { subscribeTooltips, tooltipsVersion } from '@sim/proto/tooltips';
import { CONSUMABLE_ORDER_FIELDS, consumableOrderOf } from '@sim/settings/consumables';
import { useMemo, useSyncExternalStore } from 'react';

import { type ConsumeConfig, consumeConfigs } from '../ConsumesPicker/utils';
import { ChoiceRow } from '../OptionRows/ChoiceRow';
import { OptionGrid, statDetail } from '../OptionRows/OptionRow';

/**
 * The swap weapons' stones, oils and weapon imbues, each a field labelled with its hand and its kind, as both hands can
 * offer the same picks.
 */
export const SwapConsumesPicker = () => {
	const player = usePlayer() as Player<any>;
	const configs = useMemo(() => consumeConfigs(player, Database.getSync()), [player]);
	// The spell tooltips name what some stones and oils give, and they load after the database.
	useSyncExternalStore(subscribeTooltips, tooltipsVersion);
	const where = useStoreSubscribe(useStoreField(CONSUMABLE_ORDER_FIELDS)!, () => consumableOrderOf(player));
	const row = (config: ConsumeConfig, hand: 'main_hand' | 'off_hand', kind: 'imbue' | 'weaponImbue') => (
		<ChoiceRow
			player={player}
			config={config}
			label={`${i18n.t(`settings_tab.consumables.slots.${hand}`)}: ${i18n.t(`settings_tab.consumables.${kind}.title`)}`}
			labelled
			detail={value => statDetail(value, where)}
		/>
	);

	return (
		<OptionGrid>
			{row(configs.swapMhImbue, 'main_hand', 'imbue')}
			{row(configs.swapOhImbue, 'off_hand', 'imbue')}
			{row(configs.swapMhWeaponImbue, 'main_hand', 'weaponImbue')}
			{row(configs.swapOhWeaponImbue, 'off_hand', 'weaponImbue')}
		</OptionGrid>
	);
};
