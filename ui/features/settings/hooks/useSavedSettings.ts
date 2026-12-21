import { SavedSettings } from '@generated/proto/ui';
import { isJsonObject } from '@protobuf-ts/runtime';
import { useSimHost } from '@sim/context/SimHostContext';
import { fromJsonLenient } from '@sim/proto/lenient_json';
import { currentUnitStatsJson } from '@sim/proto/stats';
import type { SavedDataCodec } from '@ui-kit/hooks/useSavedData';
import { useSavedData } from '@ui-kit/hooks/useSavedData';

// Settings saved under an older proto version match the live ones once the swap's bonus stats are in the current form.
const savedSettingsCodec: SavedDataCodec<SavedSettings> = {
	toJson: settings => SavedSettings.toJson(settings),
	fromJson: json => fromJsonLenient(SavedSettings, json),
	migrate: json => {
		if (!isJsonObject(json) || !isJsonObject(json.itemSwap) || !json.itemSwap.prepullBonusStats) return json;
		return { ...json, itemSwap: { ...json.itemSwap, prepullBonusStats: currentUnitStatsJson(json.itemSwap.prepullBonusStats) } };
	},
};

export const useSavedSettings = () => useSavedData(useSimHost().getSavedSettingsStorageKey(), savedSettingsCodec);
