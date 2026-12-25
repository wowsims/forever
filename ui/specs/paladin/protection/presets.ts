import * as PresetUtils from '@app/preset_utils';
import { Spec } from '@generated/proto/common';
import { ONYXIA_HEALING_MODEL } from '@sim/proto/sim_tables_auto_gen';
import { onyxiaEncounterProto } from '@sim/raid/onyxia';
import { umbrinothPresetEncounter } from '@sim/raid/umbrinoth';

import DefaultApl from './apls/default.apl.siml';
import DefaultsJson from './defaults.siml';
import BalancedBisGear from './gear_sets/balanced_bis.gear.siml';
import DefaultGear from './gear_sets/default.gear.siml';
import OffensiveBisGear from './gear_sets/offensive_bis.gear.siml';

// The spec's defaults, from defaults.siml.
export const Defaults = PresetUtils.specDefaultsFromSettings(Spec.SpecProtectionPaladin, DefaultsJson);

export const APL_PRESET = PresetUtils.makePresetAPLRotation('Default', DefaultApl);

export const GEAR_DEFAULT = PresetUtils.makePresetGear('Default', DefaultGear, {
	devOnly: true,
	tooltip: 'Level 60 blues from dungeons, quests, reputations and crafting. A placeholder until the Phase 1 gear is known.',
});

export const GEAR_BALANCED_BIS = PresetUtils.makePresetGear('BiS', BalancedBisGear, {
	group: 'Balanced',
	tooltip: 'Below the defense cap, sturdy, with high damage and threat.',
});

export const GEAR_OFFENSIVE_BIS = PresetUtils.makePresetGear('BiS', OffensiveBisGear, {
	group: 'Offensive',
	tooltip: 'Built for damage and threat at the cost of more damage taken.',
});

export const UmbrinothEncounter = umbrinothPresetEncounter();
export const OnyxiaEncounter = PresetUtils.makePresetEncounter('Onyxia - P1', onyxiaEncounterProto(), ONYXIA_HEALING_MODEL);

// Restore Defaults and a fresh session load the Umbrinoth encounter and its healing model.
export const UmbrinothDefaultBuild = PresetUtils.makePresetBuild('Umbrinoth', { encounter: UmbrinothEncounter });

export const DefaultTalents = PresetUtils.makePresetTalents('Default', Defaults.talents);

export const BalancedBisBuild = PresetUtils.makePresetBuild('BiS', {
	group: 'Balanced',
	gear: GEAR_BALANCED_BIS,
	talents: DefaultTalents,
	rotation: APL_PRESET,
});

export const OffensiveBisBuild = PresetUtils.makePresetBuild('BiS', {
	group: 'Offensive',
	gear: GEAR_OFFENSIVE_BIS,
	talents: DefaultTalents,
	rotation: APL_PRESET,
});
