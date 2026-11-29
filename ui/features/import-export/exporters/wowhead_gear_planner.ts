import i18n from '@i18n/config';
import { CHARACTER_LEVEL } from '@sim/constants/mechanics';
import { raceNames } from '@sim/proto/names';
import { WOWHEAD_EXPANSION_ENV, WOWHEAD_GEAR_PLANNER_URL } from '@sim/proto/wowhead';

import { IMPORT_EXPORT_ICONS } from '../icons';
import { WOWHEAD_SLOT_IDS } from '../importers';
import { type WowheadHashItem, writeWowheadHash } from '../importers/wowhead_hash';
import type { ExporterDefinition } from './types';

export const WOWHEAD_GEAR_PLANNER_EXPORTER: ExporterDefinition = {
	title: i18n.t('export.wowhead.title'),
	icon: IMPORT_EXPORT_ICONS.wowhead,
	singleLine: true,
	description: { keys: ['export.wowhead.description', 'export.wowhead.instructions'], link: WOWHEAD_GEAR_PLANNER_URL },
	allowDownload: true,
	getData: host => {
		const player = host.player;

		const classStr = player.getPlayerClass().friendlyName.replaceAll(/\s/g, '-').toLowerCase();
		const raceStr = raceNames.get(player.getRace())!.replaceAll(/\s/g, '-').toLowerCase();
		const url = `${WOWHEAD_GEAR_PLANNER_URL}/${classStr}/${raceStr}/`;

		const gear = player.getGear();
		const items: WowheadHashItem[] = gear.getItemSlots().flatMap(itemSlot => {
			const item = gear.getEquippedItem(itemSlot);
			if (!item) return [];
			// Wowhead names an enchant by a spell that puts it on an item.
			const enchantSpellId = item._enchant ? item._enchant.applySpellIds[0] || item._enchant.spellId : 0;
			return [
				{
					slotId: WOWHEAD_SLOT_IDS[itemSlot],
					itemId: item.id,
					enchantIds: enchantSpellId ? [enchantSpellId] : [],
					randomEnchantId: item._randomSuffix?.id || undefined,
				},
			];
		});

		return url + writeWowheadHash({ dataEnv: WOWHEAD_EXPANSION_ENV, level: CHARACTER_LEVEL, talents: player.getTalentsString(), items });
	},
};
