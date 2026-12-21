import { SavedSettings } from '@generated/proto/ui';
import type { IndividualSimHost } from '@sim/sim_host';
import { SAVED_BUFFS_STORAGE_KEY, SAVED_CHARACTER_STORAGE_KEY, SAVED_CONSUMABLES_STORAGE_KEY } from '@sim/state/storage_keys';

export type SettingsGroup = 'character' | 'consumables' | 'buffs';

export const SETTINGS_GROUPS: readonly SettingsGroup[] = ['character', 'consumables', 'buffs'];

// Every saved-settings field but the healing model belongs to exactly one group.
const GROUP_FIELDS = {
	character: [
		'race',
		'professions',
		'spec',
		'enableItemSwap',
		'itemSwap',
		'reactionTimeMs',
		'reactionTimeMaxMs',
		'channelClipDelayMs',
		'channelClipDelayMaxMs',
		'inFrontOfTarget',
		'distanceFromTarget',
		'darkIntentUptime',
		'challengeMode',
	],
	consumables: ['consumables'],
	buffs: ['raidBuffs', 'partyBuffs', 'playerBuffs', 'debuffs'],
} as const satisfies Record<SettingsGroup, ReadonlyArray<keyof SavedSettings>>;

// A field added to the proto fails the type-check until it has a group.
type UngroupedFields = Exclude<keyof SavedSettings, (typeof GROUP_FIELDS)[SettingsGroup][number] | 'healingModel'>;
type AssertEveryFieldHasAGroup = UngroupedFields extends never ? true : UngroupedFields;
const everyFieldHasAGroup: AssertEveryFieldHasAGroup = true;
void everyFieldHasAGroup;

const copyFields = (target: SavedSettings, source: SavedSettings, group: SettingsGroup) => {
	const from = SavedSettings.clone(source) as unknown as Record<string, unknown>;
	const to = target as unknown as Record<string, unknown>;
	for (const field of GROUP_FIELDS[group]) to[field] = from[field];
};

/** The fields of `whole` that belong to `group`, on an otherwise empty entry. */
export const groupOf = (whole: SavedSettings, group: SettingsGroup): SavedSettings => {
	const part = SavedSettings.create();
	copyFields(part, whole, group);
	return part;
};

export const splitSettings = (whole: SavedSettings): Record<SettingsGroup, SavedSettings> => ({
	character: groupOf(whole, 'character'),
	consumables: groupOf(whole, 'consumables'),
	buffs: groupOf(whole, 'buffs'),
});

/** `live` with each given part's group laid over it; the groups not given, and the healing model, keep the live values. */
export const mergeSettings = (live: SavedSettings, parts: Partial<Record<SettingsGroup, SavedSettings>>): SavedSettings => {
	const merged = SavedSettings.clone(live);
	for (const group of SETTINGS_GROUPS) {
		const part = parts[group];
		if (part) copyFields(merged, part, group);
	}
	return merged;
};

const GROUP_STORAGE_KEYS: Record<SettingsGroup, string> = {
	character: SAVED_CHARACTER_STORAGE_KEY,
	consumables: SAVED_CONSUMABLES_STORAGE_KEY,
	buffs: SAVED_BUFFS_STORAGE_KEY,
};

export const savedGroupStorageKey = (host: IndividualSimHost<any>, group: SettingsGroup): string => host.getStorageKey(GROUP_STORAGE_KEYS[group]);
