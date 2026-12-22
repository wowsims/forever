import type { SpecPresets } from '@features/hooks/useSavedPanel';
import { applySavedSettings, readSavedSettings } from '@features/settings/model/saved_settings';
import { groupOf, holdsSwapImbue, mergeSettings, type SettingsGroup } from '@features/settings/model/settings_groups';
import { Player } from '@generated/proto/api';
import { SavedSettings } from '@generated/proto/ui';
import type { PresetSettings } from '@sim/presets/types';
import { withLiveSpecOptions, withSpec } from '@sim/proto/spec_functions';
import type { IndividualSimHost } from '@sim/sim_host';
import type { SavedDataPanelEntry } from '@ui-kit/SavedDataPanel';

export const serializeSettings = (data: SavedSettings): string => JSON.stringify(SavedSettings.toJson(data));

const settingsPresets = (presets: SpecPresets, host: IndividualSimHost<any>): Array<SavedDataPanelEntry<SavedSettings>> => {
	const settingsEntries = (presets.settings ?? []).map(settings => {
		const data = SavedSettings.create({
			race: settings.race,
			raidBuffs: settings.raidBuffs,
			partyBuffs: settings.partyBuffs,
			playerBuffs: settings.buffs,
			debuffs: settings.debuffs,
			consumables: settings.consumables,
			professions:
				settings.playerOptions?.profession1 && settings.playerOptions?.profession2
					? [settings.playerOptions.profession1, settings.playerOptions.profession2]
					: undefined,
			distanceFromTarget: settings.playerOptions?.distanceFromTarget,
			reactionTimeMs: settings.playerOptions?.reactionTimeMs,
			reactionTimeMaxMs: settings.playerOptions?.reactionTimeMaxMs,
			channelClipDelayMs: settings.playerOptions?.channelClipDelayMs,
			channelClipDelayMaxMs: settings.playerOptions?.channelClipDelayMaxMs,
			inFrontOfTarget: settings.playerOptions?.inFrontOfTarget,
			enableItemSwap: settings.playerOptions?.enableItemSwap,
			itemSwap: settings.playerOptions?.itemSwap,
			spec: settings.specOptions
				? withSpec(host.player.getSpec(), Player.create(), { ...host.player.specTypeFunctions.optionsCreate(), ...settings.specOptions }).spec
				: undefined,
		});
		return { name: settings.name, data, json: serializeSettings(data), tooltip: settings.tooltip, isPreset: true };
	});
	const itemSwapEntries = (presets.itemSwaps ?? []).map(presetItemSwap => {
		// Without spec options, so loading one keeps the live ones.
		const data = SavedSettings.create({
			...readSavedSettings(host),
			enableItemSwap: true,
			itemSwap: presetItemSwap.itemSwap,
			spec: { oneofKind: undefined },
		});
		return { name: presetItemSwap.name, data, json: serializeSettings(data), tooltip: presetItemSwap.tooltip, isPreset: true };
	});
	return [...settingsEntries, ...itemSwapEntries];
};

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

type GroupPresets = (presets: SpecPresets, host: IndividualSimHost<any>) => Array<SavedDataPanelEntry<SavedSettings>>;

const buildGroupPresets =
	(group: SettingsGroup): GroupPresets =>
	(presets, host) =>
		settingsPresets(
			{
				...presets,
				settings: presets.settings?.filter(preset => presetStatesGroup(preset, group)),
				itemSwaps: group === 'character' ? presets.itemSwaps : undefined,
			},
			host,
		).map(entry => {
			const data = groupOf(entry.data, group);
			return { ...entry, data, json: serializeSettings(data) };
		});

const GROUP_PRESETS: Record<SettingsGroup, GroupPresets> = {
	character: buildGroupPresets('character'),
	consumables: buildGroupPresets('consumables'),
	buffs: buildGroupPresets('buffs'),
};

export const groupPresets = (group: SettingsGroup): GroupPresets => GROUP_PRESETS[group];

/**
 * Whether an entry equals the group's current part. A Character entry without spec options for the live spec matches on
 * everything else, as loading it keeps the live ones.
 */
export const isActiveSettings = (group: SettingsGroup, current: SavedSettings | null) => {
	const currentJson = current && serializeSettings(current);
	return ({ data, json }: Pick<SavedDataPanelEntry<SavedSettings>, 'data' | 'json'>): boolean =>
		(group === 'character' ? serializeSettings(withLiveSpecOptions(data, current)) : json) === currentJson;
};

type LoadGroup = (entry: SavedDataPanelEntry<SavedSettings>, host: IndividualSimHost<any>) => void;

const buildLoadGroup =
	(group: SettingsGroup): LoadGroup =>
	({ data }, host) =>
		applySavedSettings(host, mergeSettings(readSavedSettings(host), { [group]: data }));

const LOAD_GROUP: Record<SettingsGroup, LoadGroup> = {
	character: buildLoadGroup('character'),
	consumables: buildLoadGroup('consumables'),
	buffs: buildLoadGroup('buffs'),
};

export const loadGroup = (group: SettingsGroup): LoadGroup => LOAD_GROUP[group];
