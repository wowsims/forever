import { IndividualSimSettings } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { Database } from '@sim/proto/database';
import { fromJsonStringLenient } from '@sim/proto/lenient_json';
import { individualSimSettingsCategories } from '@sim/state/serialization';
import { withViewerStatFilters } from '@sim/state/stat_filter_sharing';

import { IMPORT_EXPORT_ICONS } from '../icons';
import { loadBatchLeftovers, loadImportedSettings } from './load_imported_settings';
import { requireClass } from './require_class';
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
		const categories = individualSimSettingsCategories(proto);
		// A file from a page names its class. One written by hand may not.
		if (proto.player?.class) requireClass(host, proto.player.class, categories);
		if (proto.player?.equipment) {
			await Database.loadLeftoversIfNecessary(proto.player.equipment);
		}
		await loadBatchLeftovers(proto);
		loadImportedSettings(host, withViewerStatFilters(proto, host.sim), categories);
	},
};
