import { Class, EquipmentSpec, ItemSlot, ItemSpec, Race } from '@generated/proto/common';
import i18n from '@i18n/config';
import { nameToClass, nameToRace } from '@sim/proto/names';
import { WOWHEAD_DOMAIN, WOWHEAD_EXPANSION_ENV, WOWHEAD_GEAR_PLANNER_URL } from '@sim/proto/wowhead';

import { IMPORT_EXPORT_ICONS } from '../icons';
import { finishIndividualImport } from './finish_individual_import';
import type { ImporterDefinition } from './types';
import { readWowheadHash } from './wowhead_hash';

function parseWowheadGearLink(link: string) {
	const match = /\/gear-planner\/([a-z-]+)\/([a-z-]+)\/([a-zA-Z0-9_-]+)/.exec(link);
	if (!match) {
		throw new Error(i18n.t('import.wowhead.error_invalid_link', { url: link, example: `${WOWHEAD_GEAR_PLANNER_URL}/CLASS/RACE/XXXX` }));
	}
	const hash = readWowheadHash(match[3]);
	if (!hash) {
		throw new Error(i18n.t('import.wowhead.error_unknown_version', { url: link }));
	}
	return { classSlug: match[1], raceSlug: match[2], ...hash };
}

export const WOWHEAD_SLOT_IDS: Record<ItemSlot, number> = {
	[ItemSlot.ItemSlotHead]: 1,
	[ItemSlot.ItemSlotNeck]: 2,
	[ItemSlot.ItemSlotShoulder]: 3,
	[ItemSlot.ItemSlotBack]: 15,
	[ItemSlot.ItemSlotChest]: 5,
	[ItemSlot.ItemSlotWrist]: 9,
	[ItemSlot.ItemSlotHands]: 10,
	[ItemSlot.ItemSlotWaist]: 6,
	[ItemSlot.ItemSlotLegs]: 7,
	[ItemSlot.ItemSlotFeet]: 8,
	[ItemSlot.ItemSlotFinger1]: 11,
	[ItemSlot.ItemSlotFinger2]: 12,
	[ItemSlot.ItemSlotTrinket1]: 13,
	[ItemSlot.ItemSlotTrinket2]: 14,
	[ItemSlot.ItemSlotMainHand]: 16,
	[ItemSlot.ItemSlotOffHand]: 17,
	[ItemSlot.ItemSlotRanged]: 18,
};

export const WOWHEAD_GEAR_PLANNER_IMPORTER: ImporterDefinition = {
	title: i18n.t('import.wowhead.title'),
	icon: IMPORT_EXPORT_ICONS.wowhead,
	singleLine: true,
	placeholder: i18n.t('import.wowhead.placeholder'),
	allowFileUpload: true,
	onImport: async (host, url) => {
		if (!new RegExp(`www\\.wowhead\\.com/${WOWHEAD_DOMAIN}/gear-planner/[a-z-]+/[a-z-]+/[a-zA-Z0-9_-]+`).test(url)) {
			throw new Error(i18n.t('import.wowhead.error_invalid_url', { url }));
		}
		const missingItems: number[] = [];
		const missingEnchants: number[] = [];

		const parsed = parseWowheadGearLink(url);
		const charClass = nameToClass(parsed.classSlug.replaceAll('-', ''));
		if (charClass == Class.ClassUnknown) {
			throw new Error(i18n.t('import.wowhead.error_cannot_parse_class', { classId: parsed.classSlug }));
		}

		const race = nameToRace(parsed.raceSlug.replaceAll('-', ''));
		if (race == Race.RaceUnknown) {
			throw new Error(i18n.t('import.wowhead.error_cannot_parse_race', { raceId: parsed.raceSlug }));
		}

		const wowheadSlotIds = new Set(Object.values(WOWHEAD_SLOT_IDS));
		const equipmentSpec = EquipmentSpec.create();
		parsed.items.forEach(item => {
			if (!wowheadSlotIds.has(item.slotId)) return;
			if (!host.sim.db.getItemById(item.itemId)) {
				missingItems.push(item.itemId);
				return;
			}
			const itemSpec = ItemSpec.create({ id: item.itemId });
			if (item.randomEnchantId) {
				itemSpec.randomSuffix = item.randomEnchantId;
			}
			const enchantId = item.enchantIds[0];
			if (enchantId) {
				const enchant = host.sim.db.enchantSpellIdToEnchant(enchantId);
				if (enchant) {
					itemSpec.enchant = enchant.effectId;
				} else {
					missingEnchants.push(enchantId);
				}
			}
			equipmentSpec.items.push(itemSpec);
		});

		await finishIndividualImport(host, {
			charClass,
			race,
			equipmentSpec,
			talentsStr: parsed.talents,
			// A link from the Forever gear planner was built on Forever's talent trees.
			talentsMatchTrees: parsed.dataEnv === WOWHEAD_EXPANSION_ENV,
			level: parsed.level,
			missingEnchants,
			missingItems,
		});
	},
};
