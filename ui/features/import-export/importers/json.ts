import { applyBulkSelection } from '@features/bulk/model/selection';
import { EquipmentSpec } from '@generated/proto/common';
import { IndividualSimSettings } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { SimSettingCategories } from '@sim/constants/sim_settings';
import { Database } from '@sim/proto/database';
import { fromJsonStringLenient } from '@sim/proto/lenient_json';
import { individualSimSettingsCategories } from '@sim/state/serialization';
import { withViewerStatFilters } from '@sim/state/stat_filter_sharing';

import { IMPORT_EXPORT_ICONS } from '../icons';
import type { ImporterDefinition } from './types';

export const JSON_IMPORTER: ImporterDefinition = {
	title: i18n.t('import.json.title'),
	icon: IMPORT_EXPORT_ICONS.json,
	allowFileUpload: true,
	onImport: async (host, data) => {
		let proto: ReturnType<typeof IndividualSimSettings.fromJson>;
		try {
			proto = fromJsonStringLenient(IndividualSimSettings, data);
		} catch {
			throw new Error(i18n.t('import.json.error_invalid_json'));
		}
		if (proto.player?.equipment) {
			await Database.loadLeftoversIfNecessary(proto.player.equipment);
		}
		const batchItems = proto.batch?.combinations?.items;
		if (batchItems?.length) {
			await Database.loadLeftoversIfNecessary(EquipmentSpec.create({ items: batchItems }));
		}
		// An empty list loads every category, so a file that holds only the batch skips the load.
		const categories = individualSimSettingsCategories(proto).filter(category => category !== SimSettingCategories.Batch);
		if (categories.length || !proto.batch) {
			host.fromProto(withViewerStatFilters(proto, host.sim), categories);
		}
		if (proto.batch) {
			applyBulkSelection(host.player, proto.batch);
		}
	},
};
