import { Debuffs, IndividualBuffs, PartyBuffs, RaidBuffs } from '@generated/proto/buffs';
import { ConsumesSpec } from '@generated/proto/common';
import { SavedSettings } from '@generated/proto/ui';
import type { PresetSettings } from '@sim/presets/types';
import type { IndividualSimHost } from '@sim/sim_host';
import { SAVED_BUFFS_STORAGE_KEY, SAVED_CHARACTER_STORAGE_KEY, SAVED_CONSUMABLES_STORAGE_KEY } from '@sim/state/storage_keys';

export type SettingsGroup = 'character' | 'consumables' | 'buffs';

export const SETTINGS_GROUPS: readonly SettingsGroup[] = ['character', 'consumables', 'buffs'];

export const groupRecord = <T>(value: (group: SettingsGroup) => T): Record<SettingsGroup, T> => ({
	character: value('character'),
	consumables: value('consumables'),
	buffs: value('buffs'),
});

// Every saved-settings field but the healing model belongs to exactly one group. Only the swap imbues inside `consumables`
// go to another one (`SWAP_IMBUES`).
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

// The swap set's imbues are picked with the item swap, so Character holds them, though the proto keeps them on the consumables.
const SWAP_IMBUES = ['swapMhImbueId', 'swapOhImbueId', 'swapMhWeaponImbueId', 'swapOhWeaponImbueId'] as const satisfies ReadonlyArray<keyof ConsumesSpec>;

const holdsSwapImbue = (consumables: ConsumesSpec | undefined): boolean => !!consumables && SWAP_IMBUES.some(field => consumables[field]);

export const presetStatesGroup = (preset: PresetSettings, group: SettingsGroup): boolean => {
	switch (group) {
		case 'character':
			return preset.race !== undefined || preset.specOptions !== undefined || preset.playerOptions !== undefined || holdsSwapImbue(preset.consumables);
		case 'consumables':
			return preset.consumables !== undefined;
		case 'buffs':
			return preset.raidBuffs !== undefined || preset.partyBuffs !== undefined || preset.buffs !== undefined || preset.debuffs !== undefined;
	}
};

// The consumables with the swap imbues of `from`. Without either they stay unset, so an entry that holds none stores none.
const withSwapImbues = (consumables: ConsumesSpec | undefined, from: ConsumesSpec | undefined): ConsumesSpec | undefined => {
	if (!consumables && !holdsSwapImbue(from)) return undefined;
	const merged = ConsumesSpec.clone(consumables ?? ConsumesSpec.create());
	for (const field of SWAP_IMBUES) merged[field] = from?.[field] ?? 0;
	return merged;
};

const copyFields = (target: SavedSettings, source: SavedSettings, group: SettingsGroup) => {
	const { consumables } = target;
	const from = SavedSettings.clone(source) as unknown as Record<string, unknown>;
	const to = target as unknown as Record<string, unknown>;
	for (const field of GROUP_FIELDS[group]) to[field] = from[field];
	if (group === 'character') target.consumables = withSwapImbues(consumables, source.consumables);
	if (group === 'consumables') target.consumables = withSwapImbues(target.consumables, consumables);
};

/** The fields of `whole` that belong to `group`, on an otherwise empty entry. */
export const groupOf = (whole: SavedSettings, group: SettingsGroup): SavedSettings => {
	const part = SavedSettings.create();
	copyFields(part, whole, group);
	return part;
};

/** `settings` with empty buffs, debuffs and consumables where it leaves them unset, as loading it clears those. */
export const withCleared = (settings: SavedSettings) => ({
	...settings,
	raidBuffs: settings.raidBuffs ?? RaidBuffs.create(),
	partyBuffs: settings.partyBuffs ?? PartyBuffs.create(),
	playerBuffs: settings.playerBuffs ?? IndividualBuffs.create(),
	debuffs: settings.debuffs ?? Debuffs.create(),
	consumables: settings.consumables ?? ConsumesSpec.create(),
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
