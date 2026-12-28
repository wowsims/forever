import { useSavedRotation } from '@features/apl/hooks/useSavedRotation';
import { useSavedGear } from '@features/gear/hooks/useSavedGear';
import { useCurrentSettings } from '@features/settings/hooks/useCurrentSettings';
import { useSavedGroup } from '@features/settings/hooks/useSavedSettings';
import { useSavedTalents } from '@features/talents/hooks/useSavedTalents';
import { APLRotation } from '@generated/proto/apl';
import type { BulkBuildBundle, BulkGearSetRef } from '@generated/proto/ui';
import { usePlayer, useSimHost, useSpecPresets } from '@sim/context/SimHostContext';
import { useAplRotation } from '@sim/hooks/useAplRotation';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { useSimReady } from '@sim/hooks/useSimReady';
import { useMemo } from 'react';

import type { BulkBundleParts, CurrentBundle } from '../model/builds/bundles';
import { bulkGearSetEntries, type BulkGearSetEntry, unavailableBulkGearSets } from '../model/builds/gear_sets';
import { bulkRotationEntries } from '../model/builds/rotations';
import { bulkSettingsEntries } from '../model/builds/settings_entries';
import { bulkTalentEntries } from '../model/builds/talents';
import { useBulkState } from './useBulkState';

const NO_GEAR_SETS: BulkGearSetEntry[] = [];
const NO_GEAR_REFS: BulkGearSetRef[] = [];

// The same sources the batch resolves when it starts. The gear sets are looked up in the database, so there are none
// until the sim is ready.
export const useBulkBundles = (): {
	ready: boolean;
	current: CurrentBundle;
	parts: BulkBundleParts;
	bundles: readonly BulkBuildBundle[];
	currentChecked: boolean;
} => {
	const host = useSimHost();
	const player = usePlayer();
	const ready = useSimReady();
	const presets = useSpecPresets();
	const { entries: savedGear } = useSavedGear();
	const { entries: savedTalents } = useSavedTalents();
	const { entries: savedRotations } = useSavedRotation();
	const { entries: savedCharacter } = useSavedGroup('character');
	const { entries: savedConsumables } = useSavedGroup('consumables');
	const { entries: savedBuffs } = useSavedGroup('buffs');
	const bundles = useBulkState(slice => slice.bundles);
	const currentChecked = useBulkState(slice => slice.currentBundleChecked);
	const gear = usePlayerStore('gear');
	const bonusStats = usePlayerStore('bonusStats');
	const talentsString = usePlayerStore('talentsString');
	const rotation = useAplRotation(live => APLRotation.clone(live));
	const settings = useCurrentSettings();

	const current = useMemo(
		(): CurrentBundle => ({ gear, bonusStats, talentsString, rotation, settings }),
		[gear, bonusStats, talentsString, rotation, settings],
	);
	const { gearSets, unavailableGearSets } = useMemo(
		() =>
			ready
				? { gearSets: bulkGearSetEntries(presets.gear, savedGear, player), unavailableGearSets: unavailableBulkGearSets(presets.gear, player) }
				: { gearSets: NO_GEAR_SETS, unavailableGearSets: NO_GEAR_REFS },
		[ready, presets, savedGear, player],
	);
	const talents = useMemo(() => bulkTalentEntries(presets.talents, savedTalents), [presets, savedTalents]);
	const rotations = useMemo(() => bulkRotationEntries(presets.rotations, savedRotations), [presets, savedRotations]);
	const character = useMemo(() => bulkSettingsEntries('character', presets, savedCharacter, host), [presets, savedCharacter, host]);
	const consumables = useMemo(() => bulkSettingsEntries('consumables', presets, savedConsumables, host), [presets, savedConsumables, host]);
	const buffs = useMemo(() => bulkSettingsEntries('buffs', presets, savedBuffs, host), [presets, savedBuffs, host]);
	const parts = useMemo(
		(): BulkBundleParts => ({ gearSets, unavailableGearSets, talents, rotations, character, consumables, buffs }),
		[gearSets, unavailableGearSets, talents, rotations, character, consumables, buffs],
	);

	return { ready, current, parts, bundles, currentChecked };
};
