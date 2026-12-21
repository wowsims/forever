import { SavedSettings } from '@generated/proto/ui';
import { isJsonObject } from '@protobuf-ts/runtime';
import { fromJsonLenient } from '@sim/proto/lenient_json';
import { currentUnitStatsJson } from '@sim/proto/stats';
import type { SavedDataCodec } from '@ui-kit/hooks/useSavedData';

// Settings saved in an older form match the live ones once the swap's bonus stats are in the current form.
export const savedSettingsCodec: SavedDataCodec<SavedSettings> = {
	toJson: settings => SavedSettings.toJson(settings),
	fromJson: json => fromJsonLenient(SavedSettings, json),
	migrate: json => {
		if (!isJsonObject(json) || !isJsonObject(json.itemSwap) || !json.itemSwap.prepullBonusStats) return json;
		return { ...json, itemSwap: { ...json.itemSwap, prepullBonusStats: currentUnitStatsJson(json.itemSwap.prepullBonusStats) } };
	},
};
